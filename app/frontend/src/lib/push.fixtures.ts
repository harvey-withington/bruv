// For tests of push: a browser that can be subscribed, and a server that
// keeps who is.
import { vi } from 'vitest'
import type { PushStatus, PushSubscriptionDraft } from './api/contract.gen'
import type { PushBrowser, PushHandle, PushRegistration } from './push.svelte'

/** The server's key, as it gives it: URL-safe base64 of the bytes 251, 255, 190. */
export const SERVER_KEY = '-_--'

const bytes = (...values: number[]): ArrayBuffer => new Uint8Array(values).buffer

export interface FakeBrowser extends PushBrowser {
  /** The subscription the browser holds, if it holds one. */
  held: PushHandle | null
  /** What the page asked to be subscribed with. */
  subscribedWith: BufferSource | null
  registered: boolean
}

/** A browser that allows push; `answer` is what the person says when asked. */
export function fakeBrowser(over: Partial<PushBrowser> = {}, answer: NotificationPermission = 'granted', subscribed = false): FakeBrowser {
  const handle = (): PushHandle => ({
    endpoint: 'https://push.example/phone',
    getKey: (name) => (name === 'p256dh' ? bytes(251, 255) : bytes(1, 2, 3)),
    unsubscribe: async () => {
      browser.held = null
      return true
    },
  })
  const registration: PushRegistration = {
    pushManager: {
      getSubscription: async () => browser.held,
      subscribe: async (options) => {
        browser.subscribedWith = options.applicationServerKey
        browser.held = handle()
        return browser.held
      },
    },
  }
  let permission: NotificationPermission = 'default'
  const browser: FakeBrowser = {
    held: subscribed ? handle() : null,
    subscribedWith: null,
    registered: subscribed,
    secure: true,
    supported: true,
    permission: () => permission,
    requestPermission: async () => (permission = answer),
    existing: async () => (browser.registered ? registration : null),
    register: async () => {
      browser.registered = true
      return registration
    },
    ...over,
  }
  return browser
}

/** A server keeping one device's subscription. */
export function fakePushServer(subscribed = false) {
  const state = { subscribed }
  return {
    state,
    getPushStatus: vi.fn(async (): Promise<PushStatus> => ({ public_key: SERVER_KEY, subscribed: state.subscribed })),
    createPushSubscription: vi.fn(async (_draft: PushSubscriptionDraft): Promise<void> => {
      state.subscribed = true
    }),
    deletePushSubscription: vi.fn(async (): Promise<void> => {
      state.subscribed = false
    }),
  }
}
