// A vault's event feed: what changed, from the server, as it happens.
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

export interface FeedListener {
  /** One event; `topic` narrows `payload`. */
  onEvent: <K extends keyof RepoEvents>(topic: K, payload: RepoEvents[K]) => void
  /** The feed could not be resumed: reload everything it informs. */
  onReset: () => void
  onState?: (state: FeedState) => void
}

/** Opens a feed for a listener; the result stops it. */
export type Subscribe = (listener: FeedListener) => () => void

export interface FeedOptions {
  fetch?: typeof fetch
  /** Milliseconds to wait before reconnecting, by attempt (the last repeats). */
  retryMs?: readonly number[]
}

interface Message {
  id: string
  event: string
  data: string
}

const RETRY_MS = [500, 1000, 2000, 5000, 10_000] as const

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

/** The event feed of one vault at a connection. */
export function eventFeed(connection: Connection, repoId: string, options: FeedOptions = {}): Subscribe {
  const send = options.fetch ?? fetch
  const retryMs = options.retryMs ?? RETRY_MS

  return (listener) => {
    const abort = new AbortController()
    let cursor = ''
    let everLive = false

    async function listen(): Promise<void> {
      const headers: Record<string, string> = { Authorization: `Bearer ${connection.token}` }
      if (cursor) headers['Last-Event-ID'] = cursor
      const response = await send(`${connection.url}/repos/${encodeURIComponent(repoId)}/events`, { headers, signal: abort.signal })
      if (!response.ok || !response.body) throw new Error(`event feed: HTTP ${response.status}`)

      const reader = response.body.pipeThrough(new TextDecoderStream()).getReader()
      let buffer = ''
      for (;;) {
        const { value, done } = await reader.read()
        if (done) return
        buffer = parseMessages(buffer + value, (message) => {
          if (message.id) cursor = message.id
          if (message.event === 'ready') {
            // A feed that reconnects without a cursor has no way to
            // know what it missed: that is a reset too.
            listener.onState?.('live')
            everLive = true
          } else if (message.event === 'reset') {
            listener.onReset()
          } else {
            listener.onEvent(message.event as keyof RepoEvents, JSON.parse(message.data) as RepoEvents[keyof RepoEvents])
          }
        })
      }
    }

    async function run(): Promise<void> {
      for (let attempt = 0; !abort.signal.aborted; attempt++) {
        listener.onState?.(everLive ? 'retrying' : 'connecting')
        const wasLive = everLive
        try {
          await listen()
          attempt = -1 // it connected and then ended: reconnect at once
        } catch {
          // Unreachable or refused; wait and try again.
        }
        if (abort.signal.aborted) return
        if (wasLive && !cursor) listener.onReset()
        const wait = retryMs[Math.min(Math.max(attempt, 0), retryMs.length - 1)] ?? 0
        await new Promise((resolve) => setTimeout(resolve, wait))
      }
    }

    void run()
    return () => abort.abort()
  }
}
