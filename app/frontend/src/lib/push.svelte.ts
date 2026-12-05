// Notifications on this device with BRUV closed, by Web Push. The server
// keeps the keys and who is subscribed (internal/push); this is the
// browser's half: asking permission, subscribing with the server's key,
// and telling the server what the browser was given.
//
// It is for a browser. The desktop app shows notifications through its
// own computer, and a page that is not on HTTPS (or on the server's own
// computer) is not allowed a service worker at all.
import type { ServerApi } from './api/contract.gen'
import { t } from './i18n'
import { errorMessage, showToast } from './toast.svelte'

/** Where this device stands: why it can't be subscribed, or whether it is. */
export type PushState = 'desktop' | 'insecure' | 'unsupported' | 'denied' | 'on' | 'off'

/** A browser's subscription with its push service. */
export interface PushHandle {
  endpoint: string
  getKey(name: 'p256dh' | 'auth'): ArrayBuffer | null
  unsubscribe(): Promise<boolean>
}

/** The part of a service worker's registration that subscribes. */
export interface PushRegistration {
  pushManager: {
    getSubscription(): Promise<PushHandle | null>
    subscribe(options: { userVisibleOnly: boolean; applicationServerKey: BufferSource }): Promise<PushHandle>
  }
}

/** What push needs of the browser; tests pass their own. */
export interface PushBrowser {
  /** The page may have a service worker: HTTPS, or the server's own computer. */
  secure: boolean
  /** The browser has service workers, push and notifications. */
  supported: boolean
  permission(): NotificationPermission
  requestPermission(): Promise<NotificationPermission>
  /** The service worker's registration if there is one; it registers nothing. */
  existing(): Promise<PushRegistration | null>
  /** Registers the service worker and waits until it can take a push. */
  register(): Promise<PushRegistration>
}

type PushServer = Pick<ServerApi, 'getPushStatus' | 'createPushSubscription' | 'deletePushSubscription'>

/** Where the service worker is served: it shows what is pushed, and keeps the app itself for when the server is out of reach. */
export const WORKER = '/sw.js'

function hasPush(): boolean {
  return typeof navigator !== 'undefined' && 'serviceWorker' in navigator && 'PushManager' in window && 'Notification' in window
}

/** The browser this page is in. */
export function thisBrowser(): PushBrowser {
  return {
    secure: typeof window !== 'undefined' && window.isSecureContext,
    supported: hasPush(),
    permission: () => Notification.permission,
    requestPermission: () => Notification.requestPermission(),
    existing: async () => (await navigator.serviceWorker.getRegistration(WORKER)) ?? null,
    register: async () => {
      await navigator.serviceWorker.register(WORKER)
      return navigator.serviceWorker.ready
    },
  }
}

/** The server's key as the bytes PushManager wants: it is given in URL-safe base64. */
export function keyBytes(key: string): Uint8Array<ArrayBuffer> {
  const padded = key.replace(/-/g, '+').replace(/_/g, '/') + '='.repeat((4 - (key.length % 4)) % 4)
  const raw = atob(padded)
  const bytes = new Uint8Array(raw.length)
  for (let i = 0; i < raw.length; i++) bytes[i] = raw.charCodeAt(i)
  return bytes
}

/** A key of the browser's as the server stores it: URL-safe base64, no padding. */
export function keyText(key: ArrayBuffer | null): string {
  if (!key) return ''
  let raw = ''
  for (const byte of new Uint8Array(key)) raw += String.fromCharCode(byte)
  return btoa(raw).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '')
}

export class DevicePush {
  state = $state<PushState>('off')
  /** Subscribing or unsubscribing is under way. */
  busy = $state(false)

  readonly #server: PushServer
  readonly #desktop: boolean
  readonly #browser: PushBrowser

  constructor(server: PushServer, desktop: boolean, browser: PushBrowser = thisBrowser()) {
    this.#server = server
    this.#desktop = desktop
    this.#browser = browser
    this.state = this.#fixed() ?? 'off'
  }

  /** True where the switch can be used. */
  get available(): boolean {
    return this.state === 'on' || this.state === 'off'
  }

  /** Why this device can't be subscribed, where nothing done here would change that. */
  #fixed(): PushState | null {
    if (this.#desktop) return 'desktop'
    if (!this.#browser.secure) return 'insecure'
    if (!this.#browser.supported) return 'unsupported'
    if (this.#browser.permission() === 'denied') return 'denied'
    return null
  }

  /** Finds out whether this device is subscribed: the browser and the server both have to say so. */
  async load(): Promise<void> {
    const fixed = this.#fixed()
    if (fixed) {
      this.state = fixed
      return
    }
    try {
      const registration = await this.#browser.existing()
      const mine = (await registration?.pushManager.getSubscription()) ?? null
      const status = mine ? await this.#server.getPushStatus() : null
      this.state = status?.subscribed ? 'on' : 'off'
    } catch (error) {
      this.state = 'off'
      showToast(t('push.error.status', { error: errorMessage(error) }), 'error')
    }
  }

  /** Subscribes this device, asking the browser's permission first. */
  async enable(): Promise<void> {
    if (this.busy || !this.available) return
    this.busy = true
    try {
      const permission = await this.#browser.requestPermission()
      if (permission !== 'granted') {
        // Refused outright it stays refused until the browser's own settings say otherwise.
        this.state = permission === 'denied' ? 'denied' : 'off'
        showToast(t('push.error.permission'), 'error')
        return
      }
      const { public_key: key } = await this.#server.getPushStatus()
      const registration = await this.#browser.register()
      // A subscription made against another key (the server's were made anew) is dead: start clean.
      await (await registration.pushManager.getSubscription())?.unsubscribe().catch(() => false)
      const mine = await registration.pushManager.subscribe({ userVisibleOnly: true, applicationServerKey: keyBytes(key) })
      await this.#server.createPushSubscription({ endpoint: mine.endpoint, p256dh: keyText(mine.getKey('p256dh')), auth: keyText(mine.getKey('auth')) })
      this.state = 'on'
    } catch (error) {
      showToast(t('push.error.enable', { error: errorMessage(error) }), 'error')
    } finally {
      this.busy = false
    }
  }

  /** Unsubscribes this device, here and on the server. */
  async disable(): Promise<void> {
    if (this.busy || !this.available) return
    this.busy = true
    try {
      const registration = await this.#browser.existing()
      // The server is told even if the browser would not let go: it is the server that sends.
      await (await registration?.pushManager.getSubscription())?.unsubscribe().catch(() => false)
      await this.#server.deletePushSubscription()
      this.state = 'off'
    } catch (error) {
      showToast(t('push.error.disable', { error: errorMessage(error) }), 'error')
    } finally {
      this.busy = false
    }
  }
}

/**
 * A tapped notification asks the open page to go where it points (sw.js),
 * which keeps what the page has open. The page goes there by its hash and
 * answers, so the worker knows not to load the page afresh.
 */
/**
 * Registers the service worker, so the app opens with the server out of
 * reach. A browser that will not have one (plain HTTP, an old browser)
 * goes without: the app works as it did, online.
 */
export function registerWorker(): void {
  if (typeof navigator === 'undefined' || !('serviceWorker' in navigator) || !window.isSecureContext) return
  void navigator.serviceWorker.register(WORKER).catch(() => {})
}

export function followNotificationTaps(): () => void {
  if (!hasPush()) return () => {}
  const onMessage = (event: MessageEvent): void => {
    const data = event.data as { type?: string; url?: string } | null
    if (data?.type !== 'bruv:navigate' || typeof data.url !== 'string') return
    const target = new URL(data.url, location.origin)
    if (target.origin !== location.origin) return
    location.hash = target.hash || '#/'
    event.ports[0]?.postMessage('ok')
  }
  navigator.serviceWorker.addEventListener('message', onMessage)
  return () => navigator.serviceWorker.removeEventListener('message', onMessage)
}
