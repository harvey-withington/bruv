// A stand-in for the browser's `chrome` object, for tests: storage kept in
// memory, the extension's own English strings, and a badge that remembers
// what it was set to. Only what the extension's library code touches.

import { vi } from 'vitest'
import messages from '../../_locales/en/messages.json'

type Stored = Record<string, unknown>

export type FakeChrome = {
  /** What chrome.storage.local holds. */
  stored: Stored
  badge: { text: string; color: string }
}

const strings: Record<string, { message: string }> = messages

/** Puts a fresh `chrome` in place and returns what it keeps, to look at. */
export function installChrome(): FakeChrome {
  const fake: FakeChrome = { stored: {}, badge: { text: '', color: '' } }
  const local = {
    get: async (keys: string | string[]): Promise<Stored> => {
      const out: Stored = {}
      for (const key of [keys].flat()) if (key in fake.stored) out[key] = structuredClone(fake.stored[key])
      return out
    },
    set: async (items: Stored): Promise<void> => {
      Object.assign(fake.stored, structuredClone(items))
    },
    remove: async (keys: string | string[]): Promise<void> => {
      for (const key of [keys].flat()) delete fake.stored[key]
    },
  }
  vi.stubGlobal('chrome', {
    storage: { local },
    i18n: { getMessage: (key: string): string => strings[key]?.message ?? '' },
    action: {
      setBadgeText: async ({ text }: { text: string }): Promise<void> => {
        fake.badge.text = text
      },
      setBadgeBackgroundColor: async ({ color }: { color: string }): Promise<void> => {
        fake.badge.color = color
      },
    },
  })
  return fake
}

export type Call = { url: string; method: string; headers: Record<string, string>; body: unknown }

type Answer = { status?: number; body?: unknown } | Error

/**
 * Puts a `fetch` in place that answers each request from `answer` and
 * remembers what was asked. An Error is thrown, as fetch does when the
 * server can't be reached.
 */
export function installFetch(answer: (call: Call) => Answer): Call[] {
  const calls: Call[] = []
  vi.stubGlobal('fetch', async (url: string, init: RequestInit = {}): Promise<Response> => {
    const call: Call = {
      url,
      method: init.method ?? 'GET',
      headers: Object.fromEntries(new Headers(init.headers).entries()),
      body: typeof init.body === 'string' ? (JSON.parse(init.body) as unknown) : undefined,
    }
    calls.push(call)
    const reply = answer(call)
    if (reply instanceof Error) throw reply
    return new Response(JSON.stringify(reply.body ?? null), { status: reply.status ?? 200, headers: { 'Content-Type': 'application/json' } })
  })
  return calls
}

/** An answer to a JSON-RPC call. */
export const result = (value: unknown): Answer => ({ body: { jsonrpc: '2.0', id: 1, result: value } })
