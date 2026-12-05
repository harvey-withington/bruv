// Who may use this server, and whether it can be heard: the paired
// devices, the devices waiting to be allowed, the pairing code this
// device has open, and the state of the server's own event feed. Kept
// current by that feed (`devices.changed`, `pairing.changed`); the session
// attaches it to the backend it connects to, and is handed what else the
// feed says (notifications, settings).
import type { Backend } from './api/client'
import { isLoopback } from './api/connection'
import type { Device, Pairing, PairingRequest, ServerApi, ServerEvents } from './api/contract.gen'
import type { FeedState } from './api/events'
import { PROTOCOL } from './api/pairing'
import { t } from './i18n'
import { errorMessage, showToast } from './toast.svelte'

/** A feed that is down for less than this is not worth a notice. */
export const LOST_AFTER_MS = 2000

export type ListState = 'idle' | 'loading' | 'ready' | 'failed'
/** The server speaks an older or a newer protocol than this page was built for. */
export type Skew = 'older' | 'newer'

/** The topics of the server's feed that are not about who may use it. */
export type MachineTopic = 'notification.created' | 'notifications.changed' | 'settings.changed'
export type MachineEvent = { [K in MachineTopic]: { topic: K; payload: ServerEvents[K] } }[MachineTopic]
/** Who is told what the server's feed says beyond devices and pairing, and when some of it was missed. */
export interface MachineListener {
  onEvent(event: MachineEvent): void
  onMissed(): void
}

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
  serverProtocol = $state<number | null>(null)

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
    // A server that cannot say what it is gets no notice; nothing depends on it.
    backend.version().then(
      (version) => {
        if (this.#backend === backend) this.serverProtocol = version.protocol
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
    this.serverProtocol = null
  }

  #heard(state: FeedState): void {
    this.feed = state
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

  /** Opens a pairing code, replacing any that was open. */
  async startPairing(): Promise<void> {
    const done = await this.attempt('devices.error.pair', (api) => api.createPairing({ address: this.address }))
    if (done.ok) this.pairing = done.value
  }

  /** Closes the open code. Out of time, it is only forgotten here: the server has dropped it already. */
  async endPairing(expired = false): Promise<void> {
    this.pairing = null
    if (!expired) await this.attempt('devices.error.cancel', (api) => api.deletePairing())
  }

  async allow(id: string): Promise<void> {
    const done = await this.attempt('devices.error.allow', (api) => api.applyPairingRequest(id))
    if (!done.ok) return
    this.requests = this.requests.filter((request) => request.id !== id)
    showToast(t('devices.allowed', { name: done.value.name }), 'success')
  }

  async deny(id: string): Promise<void> {
    const done = await this.attempt('devices.error.deny', (api) => api.deletePairingRequest(id))
    if (done.ok) this.requests = this.requests.filter((request) => request.id !== id)
  }
}

export const access = new Access()
