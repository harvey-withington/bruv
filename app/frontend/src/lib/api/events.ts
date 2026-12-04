// An event feed: what changed, from the server, as it happens. A vault has
// one (RepoEvents) and so has the server itself (ServerEvents); both speak
// the same protocol, so this is one reader over a path and an event map.
//
// The server numbers its events and keeps the recent ones, so after a
// dropped connection the client sends the last id it saw and is caught
// up. When the server cannot do that it says "reset", and the listener
// reloads what it shows. Either way nothing is missed silently.
//
// EventSource can't send an Authorization header, so this reads the
// stream with fetch.
import type { Connection } from './client'
import type { RepoEvents } from './contract.gen'

export type FeedState = 'connecting' | 'live' | 'retrying'

export interface FeedListener<E = RepoEvents> {
  /** One event; `topic` narrows `payload`. */
  onEvent: <K extends keyof E>(topic: K, payload: E[K]) => void
  /** The feed could not be resumed: reload everything it informs. */
  onReset: () => void
  onState?: (state: FeedState) => void
}

/** Opens a feed for a listener; the result stops it. */
export type Subscribe<E = RepoEvents> = (listener: FeedListener<E>) => () => void

export interface FeedOptions {
  fetch?: typeof fetch
  /** Milliseconds to wait before reconnecting, by attempt (the last repeats). */
  retryMs?: readonly number[]
  /** A connection that says nothing for this long is taken for dead and reopened. */
  silenceMs?: number
  /** A `wake` event on this ends the wait before a reconnect: try again now. */
  wake?: EventTarget
}

interface Message {
  id: string
  event: string
  data: string
}

const RETRY_MS = [500, 1000, 2000, 5000, 10_000] as const
/** The server says something every 25 s, if only a heartbeat; two missed is a dead line. */
const SILENCE_MS = 60_000

/** The feed's path for one vault. */
export const repoFeedPath = (repoId: string): string => `/repos/${encodeURIComponent(repoId)}/events`
/** The path of the server's own feed: devices and pairing. */
export const SERVER_FEED_PATH = '/server/events'

/** Parses server-sent events out of text chunks; returns what is left over. */
export function parseMessages(buffer: string, emit: (message: Message) => void): string {
  let rest = buffer.replace(/\r\n/g, '\n')
  for (let end = rest.indexOf('\n\n'); end >= 0; end = rest.indexOf('\n\n')) {
    const block = rest.slice(0, end)
    rest = rest.slice(end + 2)
    const message: Message = { id: '', event: '', data: '' }
    for (const line of block.split('\n')) {
      if (line.startsWith('id: ')) message.id = line.slice(4)
      else if (line.startsWith('event: ')) message.event = line.slice(7)
      else if (line.startsWith('data: ')) message.data += line.slice(6)
    }
    if (message.event) emit(message) // a block with no event is a heartbeat comment
  }
  return rest
}

/** Waits, unless stopped or woken first. */
function pause(ms: number, stop: AbortSignal, wake?: EventTarget): Promise<void> {
  return new Promise((resolve) => {
    const done = (): void => {
      clearTimeout(timer)
      wake?.removeEventListener('wake', done)
      stop.removeEventListener('abort', done)
      resolve()
    }
    const timer = setTimeout(done, ms)
    wake?.addEventListener('wake', done)
    stop.addEventListener('abort', done)
  })
}

/** The event feed at a path of a connection. */
export function eventFeed<E = RepoEvents>(connection: Connection, path: string, options: FeedOptions = {}): Subscribe<E> {
  const send = options.fetch ?? fetch
  const retryMs = options.retryMs ?? RETRY_MS
  const silenceMs = options.silenceMs ?? SILENCE_MS

  return (listener) => {
    const abort = new AbortController()
    let cursor = ''
    let everLive = false

    async function listen(): Promise<void> {
      // One connection: ended by stopping the feed, or by its own silence.
      const line = new AbortController()
      let quiet: ReturnType<typeof setTimeout> | undefined
      const end = (): void => {
        clearTimeout(quiet)
        line.abort()
      }
      const heard = (): void => {
        clearTimeout(quiet)
        quiet = setTimeout(end, silenceMs)
      }
      abort.signal.addEventListener('abort', end)
      heard()
      try {
        const headers: Record<string, string> = { Authorization: `Bearer ${connection.token}` }
        if (cursor) headers['Last-Event-ID'] = cursor
        const response = await send(connection.url + path, { headers, signal: line.signal })
        if (response.status === 401 && connection.onUnauthorized) {
          // The device is no longer paired: asking again changes nothing.
          abort.abort()
          connection.onUnauthorized()
          return
        }
        if (!response.ok || !response.body) throw new Error(`event feed: HTTP ${response.status}`)

        const reader = response.body.pipeThrough(new TextDecoderStream()).getReader()
        let buffer = ''
        for (;;) {
          const { value, done } = await reader.read()
          if (done) return
          heard()
          buffer = parseMessages(buffer + value, (message) => {
            if (message.id) cursor = message.id
            if (message.event === 'ready') {
              listener.onState?.('live')
              everLive = true
            } else if (message.event === 'reset') {
              listener.onReset()
            } else {
              listener.onEvent(message.event as keyof E, JSON.parse(message.data) as E[keyof E])
            }
          })
        }
      } finally {
        clearTimeout(quiet)
        abort.signal.removeEventListener('abort', end)
      }
    }

    async function run(): Promise<void> {
      for (let attempt = 0, first = true; !abort.signal.aborted; attempt++, first = false) {
        listener.onState?.(first ? 'connecting' : 'retrying')
        const wasLive = everLive
        try {
          await listen()
          attempt = -1 // it connected and then ended: reconnect at once
        } catch {
          // Unreachable, refused or gone quiet; wait and try again.
        }
        if (abort.signal.aborted) return
        // A feed that reconnects without a cursor has no way to know
        // what it missed: that is a reset too.
        if (wasLive && !cursor) listener.onReset()
        await pause(retryMs[Math.min(Math.max(attempt, 0), retryMs.length - 1)] ?? 0, abort.signal, options.wake)
      }
    }

    void run()
    return () => abort.abort()
  }
}
