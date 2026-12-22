// Who may use this server, and whether it can be heard: the paired
// devices, the devices waiting to be allowed, the pairing code this
// device has open, and the state of the server's own event feed. Kept
// current by that feed (`devices.changed`, `pairing.changed`); the session
// attaches it to the backend it connects to, and is handed what else the
// feed says (notifications, settings).
import { ApiError, type Backend } from './api/client'
import { isLoopback } from './api/connection'
import type { Device, DeviceAddress, Pairing, PairingRequest, ServerApi, ServerEvents } from './api/contract.gen'
import type { FeedState } from './api/events'
import { PROTOCOL, type ServerVersion } from './api/pairing'
import { savedAddress } from './deviceAddresses'
import { t } from './i18n'
import { errorMessage, showToast } from './toast.svelte'

/** A feed that is down for less than this is not worth a notice. */
export const LOST_AFTER_MS = 2000

export type ListState = 'idle' | 'loading' | 'ready' | 'failed'
/** The server speaks an older or a newer protocol than this page was built for. */
export type Skew = 'older' | 'newer'

/** The topics of the server's feed that are not about who may use it. */
export type MachineTopic = 'notification.created' | 'notifications.changed' | 'settings.changed' | 'update.status'
export type MachineEvent = { [K in MachineTopic]: { topic: K; payload: ServerEvents[K] } }[MachineTopic]
/** Who is told what the server's feed says beyond devices and pairing, and when some of it was missed. */
export interface MachineListener {
  onEvent(event: MachineEvent): void
  onMissed(): void
}

/** Which build of the server a version names: a release's version, or when a dev build was made. */
const buildOf = (version: ServerVersion): string => `${version.version}|${version.build_date ?? ''}`

// The build of the server this page was first loaded from. Kept across
// reconnects (and the session starting again) for as long as the page
// lives: a page served by an older build is out of date once the server
// comes back on a newer one.
let pageBuild: string | null = null

class Access {
  #backend: Backend | null = null
  #stop: () => void = () => {}
  #lostTimer: ReturnType<typeof setTimeout> | undefined

  feed = $state<FeedState>('connecting')
  /** The feed has been down long enough to say so. */
  lost = $state(false)
  /** Devices that gave the pairing code and wait to be allowed, soonest to expire first. */
  requests = $state<PairingRequest[]>([])
  devices = $state<Device[]>([])
  devicesState = $state<ListState>('idle')
  devicesError = $state('')
  /** The pairing code this device opened, while it can still be used. */
  pairing = $state<Pairing | null>(null)
  /** The addresses a new device might open (the "Address devices use" setting first), as last asked for. */
  addresses = $state<DeviceAddress[]>([])
  /** `unsupported`: the server is older than this page and can't list them. */
  addressesState = $state<ListState | 'unsupported'>('idle')
  /** Pair a device is asking which address the new device opens, before showing a code. */
  choosingAddress = $state(false)
  serverProtocol = $state<number | null>(null)
  /** The build of the server now, as last heard. */
  serverBuild = $state<string | null>(null)

  /**
   * The server came back on another build than the one this page was
   * loaded from (it was updated): reloading brings the page in line. Not in
   * the desktop app, whose page is its own and is updated with it.
   */
  get upgraded(): boolean {
    return this.#backend?.shell == null && pageBuild !== null && this.serverBuild !== null && this.serverBuild !== pageBuild
  }

  get skew(): Skew | null {
    if (this.serverProtocol === null || this.serverProtocol === PROTOCOL) return null
    return this.serverProtocol < PROTOCOL ? 'older' : 'newer'
  }

  /** The server's address as another device could use it; '' when it is only this machine's. */
  get address(): string {
    const url = this.#backend?.url ?? ''
    return /^https?:/.test(url) && !isLoopback(url) ? url : ''
  }

  attach(backend: Backend, machine?: MachineListener): void {
    this.detach()
    this.#backend = backend
    this.#stop = backend.subscribe({
      onEvent: (topic, payload) => {
        if (topic === 'pairing.changed') void this.loadRequests()
        else if (topic !== 'devices.changed') machine?.onEvent({ topic, payload } as MachineEvent)
        else if (this.devicesState !== 'idle') void this.loadDevices()
      },
      onReset: () => {
        void this.loadRequests()
        if (this.devicesState !== 'idle') void this.loadDevices()
        machine?.onMissed()
      },
      onState: (state) => this.#heard(state),
    })
    void this.loadRequests()
    this.#askVersion(backend)
  }

  // A server that cannot say what it is gets no notice; nothing depends on it.
  #askVersion(backend: Backend): void {
    backend.version().then(
      (version) => {
        if (this.#backend !== backend) return
        this.serverProtocol = version.protocol
        this.serverBuild = buildOf(version)
        if (backend.shell == null) pageBuild ??= this.serverBuild
      },
      () => {},
    )
  }

  detach(): void {
    this.#stop()
    this.#stop = () => {}
    clearTimeout(this.#lostTimer)
    this.#lostTimer = undefined
    this.#backend = null
    this.feed = 'connecting'
    this.lost = false
    this.requests = []
    this.devices = []
    this.devicesState = 'idle'
    this.devicesError = ''
    this.pairing = null
    this.addresses = []
    this.addressesState = 'idle'
    this.choosingAddress = false
    this.serverProtocol = null
    this.serverBuild = null
  }

  #heard(state: FeedState): void {
    const back = state === 'live' && this.feed === 'retrying'
    this.feed = state
    // Back after a drop: the server may have been updated meanwhile.
    if (back && this.#backend) this.#askVersion(this.#backend)
    if (state === 'live') {
      clearTimeout(this.#lostTimer)
      this.#lostTimer = undefined
      this.lost = false
    } else if (state === 'retrying' && !this.lost && this.#lostTimer === undefined) {
      this.#lostTimer = setTimeout(() => (this.lost = true), LOST_AFTER_MS)
    }
  }

  /** Reconnects now instead of waiting out the delay. */
  retry(): void {
    this.#backend?.reconnect()
  }

  /**
   * Who is waiting to be allowed. A code is spent by the first device to
   * give it, so a new request means the code on show is no longer one.
   * Quiet on failure: the next event asks again.
   */
  async loadRequests(): Promise<void> {
    const backend = this.#backend
    if (!backend) return
    try {
      const requests = await backend.server.listPairingRequests()
      if (this.#backend !== backend) return
      const known = new Set(this.requests.map((request) => request.id))
      if (requests.some((request) => !known.has(request.id))) this.pairing = null
      this.requests = requests
    } catch {
      // Nothing is on show that this would correct.
    }
  }

  async loadDevices(): Promise<void> {
    const backend = this.#backend
    if (!backend) return
    if (this.devicesState !== 'ready') this.devicesState = 'loading'
    try {
      const devices = await backend.server.listDevices()
      if (this.#backend !== backend) return
      this.devices = devices
      this.devicesState = 'ready'
    } catch (error) {
      if (this.#backend !== backend) return
      this.devicesError = errorMessage(error)
      this.devicesState = 'failed'
    }
  }

  /** Runs a change; a failure is shown as a toast and what is on show is reloaded. */
  async attempt<T>(failKey: string, action: (api: ServerApi) => Promise<T>): Promise<{ ok: true; value: T } | { ok: false }> {
    const backend = this.#backend
    try {
      if (!backend) throw new Error('no backend')
      return { ok: true, value: await action(backend.server) }
    } catch (error) {
      showToast(t(failKey, { error: errorMessage(error) }), 'error')
      void this.loadRequests()
      if (this.devicesState !== 'idle') void this.loadDevices()
      return { ok: false }
    }
  }

  async rename(id: string, name: string): Promise<void> {
    const done = await this.attempt('devices.error.rename', (api) => api.updateDevice(id, { name }))
    if (done.ok) this.devices = this.devices.map((device) => (device.id === id ? done.value : device))
  }

  /** Unpairs a device; true when it is gone. */
  async revoke(id: string): Promise<boolean> {
    const done = await this.attempt('devices.error.revoke', (api) => api.deleteDevice(id))
    if (done.ok) this.devices = this.devices.filter((device) => device.id !== id)
    return done.ok
  }

  /**
   * Asks again which addresses a new device might open. A failure is a
   * toast and leaves none; a server too old to list them says so where
   * they would be shown instead, as nothing went wrong.
   */
  async loadAddresses(): Promise<void> {
    const backend = this.#backend
    this.addressesState = 'loading'
    try {
      if (!backend) throw new Error('no backend')
      const addresses = await backend.server.listDeviceAddresses()
      if (this.#backend !== backend) return
      this.addresses = addresses
      this.addressesState = 'ready'
    } catch (error) {
      if (this.#backend !== backend) return
      this.addresses = []
      const unsupported = error instanceof ApiError && error.code === 'unsupported'
      this.addressesState = unsupported ? 'unsupported' : 'failed'
      if (!unsupported) showToast(t('devices.error.addresses', { error: errorMessage(error) }), 'error')
    }
  }

  /** Keeps an address as the "Address devices use" setting; true when it was saved. */
  async rememberAddress(address: string): Promise<boolean> {
    const done = await this.attempt('devices.error.remember', (api) => api.updatePreferences({ device_address: address }))
    if (done.ok) this.addresses = [{ url: address, kind: 'saved' }, ...this.addresses.filter((each) => each.kind !== 'saved' && each.url !== address)]
    return done.ok
  }

  /**
   * Pair a device: opens a code for the page's own address, or, on the
   * server's own computer (where that is no use to another device), for
   * the "Address devices use" setting; with none set there, asks for an
   * address first (`choosingAddress`).
   */
  async beginPairing(): Promise<void> {
    if (this.address === '') {
      await this.loadAddresses()
      const unset = this.addressesState === 'ready' && !savedAddress(this.addresses)
      if (unset || this.addressesState === 'unsupported') {
        this.choosingAddress = true
        return
      }
    }
    await this.startPairing()
  }

  /** Asks again which address the new device opens (Change on an open code). */
  async changeAddress(): Promise<void> {
    await this.loadAddresses()
    this.choosingAddress = true
  }

  /** Opens a code for the address chosen, keeping it as the setting first when `remember`. */
  async chooseAddress(address: string, remember: boolean): Promise<void> {
    if (remember && address !== savedAddress(this.addresses)) await this.rememberAddress(address)
    await this.startPairing(address)
    this.choosingAddress = false
  }

  /**
   * Opens a pairing code, replacing any that was open. Its link is built
   * on `address`: by default the page's own, or, on the server's own
   * computer (where the page's is no use to another device), the
   * "Address devices use" setting.
   */
  async startPairing(address = this.address): Promise<void> {
    const done = await this.attempt('devices.error.pair', (api) => api.createPairing({ address }))
    if (done.ok) this.pairing = done.value
  }

  /** Closes the open code. Out of time, it is only forgotten here: the server has dropped it already. */
  async endPairing(expired = false): Promise<void> {
    this.pairing = null
    if (!expired) await this.attempt('devices.error.cancel', (api) => api.deletePairing())
  }

  async allow(id: string): Promise<void> {
    const asked = this.requests.find((request) => request.id === id)?.for
    const done = await this.attempt('devices.error.allow', (api) => api.applyPairingRequest(id))
    if (!done.ok) return
    this.requests = this.requests.filter((request) => request.id !== id)
    const name = done.value.name
    showToast(asked ? t('devices.allowed_tools', { name, vault: asked.vault_name }) : t('devices.allowed', { name }), 'success')
  }

  async deny(id: string): Promise<void> {
    const done = await this.attempt('devices.error.deny', (api) => api.deletePairingRequest(id))
    if (done.ok) this.requests = this.requests.filter((request) => request.id !== id)
  }
}

export const access = new Access()
