import { describe, expect, it, vi } from 'vitest'
import type { ServerEvents } from './contract.gen'
import { eventFeed, parseMessages, repoFeedPath, SERVER_FEED_PATH, type FeedState } from './events'

describe('parseMessages', () => {
  it('emits each complete message and keeps the unfinished tail', () => {
    const got: string[] = []
    const rest = parseMessages('id: a:1\nevent: x\ndata: {"n":1}\n\n: still here\n\nid: a:2\nevent: y\nda', (m) => got.push(`${m.id} ${m.event} ${m.data}`))
    expect(got).toEqual(['a:1 x {"n":1}'])
    expect(rest).toBe('id: a:2\nevent: y\nda')
  })

  it('reads CRLF line endings', () => {
    const got: string[] = []
    parseMessages('event: x\r\ndata: 1\r\n\r\n', (m) => got.push(m.event + m.data))
    expect(got).toEqual(['x1'])
  })
})

// A fake server: each connection is a list of chunks, then the stream ends.
function serving(connections: string[][]) {
  const requests: (string | null)[] = []
  const send = vi.fn(async (_url: RequestInfo | URL, init?: RequestInit) => {
    requests.push(new Headers(init?.headers).get('Last-Event-ID'))
    const chunks = connections.shift()
    if (!chunks) return new Promise<Response>(() => {}) // nothing more: hang like an idle stream
    const body = new ReadableStream<Uint8Array>({
      start(controller) {
        for (const chunk of chunks) controller.enqueue(new TextEncoder().encode(chunk))
        controller.close()
      },
    })
    return new Response(body, { status: 200 })
  })
  return { send: send as unknown as typeof fetch, requests }
}

const connection = { url: 'http://bruv.test', token: 'secret' }

describe('eventFeed', () => {
  it('delivers events and resumes from the last id after the stream ends', async () => {
    const server = serving([
      ['id: h:0\nevent: ready\ndata: {}\n\n', 'id: h:1\nevent: project.changed\ndata: {"project_id":"p1"}\n\n'],
      ['id: h:1\nevent: ready\ndata: {}\n\nid: h:2\nevent: card.deleted\ndata: {"card_id":"c1"}\n\n'],
    ])
    const events: string[] = []
    const states: FeedState[] = []
    const stop = eventFeed(connection, repoFeedPath('r1'), { fetch: server.send, retryMs: [0] })({
      onEvent: (topic, payload) => events.push(`${String(topic)} ${JSON.stringify(payload)}`),
      onReset: () => events.push('reset'),
      onState: (state) => states.push(state),
    })

    await vi.waitFor(() => expect(events).toHaveLength(2))
    stop()
    expect(events).toEqual(['project.changed {"project_id":"p1"}', 'card.deleted {"card_id":"c1"}'])
    expect(server.requests.slice(0, 2)).toEqual([null, 'h:1'])
    expect(states.slice(0, 4)).toEqual(['connecting', 'live', 'retrying', 'live'])
  })

  it('tells the listener to reload when the server says reset', async () => {
    const server = serving([['id: h:9\nevent: reset\ndata: {}\n\nid: h:9\nevent: ready\ndata: {}\n\n']])
    const onReset = vi.fn()
    const stop = eventFeed(connection, repoFeedPath('r1'), { fetch: server.send, retryMs: [0] })({ onEvent: vi.fn(), onReset })
    await vi.waitFor(() => expect(onReset).toHaveBeenCalledTimes(1))
    stop()
  })

  it('keeps trying while the server is unreachable', async () => {
    const send = vi
      .fn<typeof fetch>()
      .mockRejectedValueOnce(new Error('offline'))
      .mockResolvedValueOnce(new Response(null, { status: 503 }))
      .mockImplementation(() => new Promise<Response>(() => {}))
    const stop = eventFeed(connection, repoFeedPath('r1'), { fetch: send, retryMs: [0] })({ onEvent: vi.fn(), onReset: vi.fn() })
    await vi.waitFor(() => expect(send).toHaveBeenCalledTimes(3))
    stop()
  })

  it('sends the token and asks for the right vault', async () => {
    const send = vi.fn<typeof fetch>().mockImplementation(() => new Promise<Response>(() => {}))
    const stop = eventFeed(connection, repoFeedPath('my vault'), { fetch: send })({ onEvent: vi.fn(), onReset: vi.fn() })
    await vi.waitFor(() => expect(send).toHaveBeenCalled())
    const [url, init] = send.mock.calls[0]!
    expect(url).toBe('http://bruv.test/repos/my%20vault/events')
    expect(new Headers(init?.headers).get('Authorization')).toBe('Bearer secret')
    stop()
  })
})

describe('eventFeed, beyond one vault', () => {
  const never = (): Promise<Response> => new Promise<Response>(() => {})

  it("reads the server's own feed with the same protocol", async () => {
    const server = serving([['id: s:0\nevent: ready\ndata: {}\n\nid: s:1\nevent: pairing.changed\ndata: {}\n\n']])
    const topics: string[] = []
    const stop = eventFeed<ServerEvents>(connection, SERVER_FEED_PATH, { fetch: server.send, retryMs: [0] })({ onEvent: (topic) => topics.push(topic), onReset: vi.fn() })
    await vi.waitFor(() => expect(topics).toEqual(['pairing.changed']))
    expect(vi.mocked(server.send).mock.calls[0]![0]).toBe('http://bruv.test/server/events')
    stop()
  })

  it('stops asking, and says so, when the server no longer knows the token', async () => {
    const send = vi.fn<typeof fetch>().mockResolvedValue(new Response(null, { status: 401 }))
    const onUnauthorized = vi.fn()
    eventFeed({ ...connection, onUnauthorized }, repoFeedPath('r1'), { fetch: send, retryMs: [0] })({ onEvent: vi.fn(), onReset: vi.fn() })
    await vi.waitFor(() => expect(onUnauthorized).toHaveBeenCalledTimes(1))
    await new Promise((resolve) => setTimeout(resolve, 20))
    expect(send).toHaveBeenCalledTimes(1)
  })

  it('reconnects at once when woken, instead of waiting out the delay', async () => {
    const send = vi.fn<typeof fetch>().mockRejectedValueOnce(new Error('offline')).mockImplementation(never)
    const wake = new EventTarget()
    const states: FeedState[] = []
    const stop = eventFeed(connection, repoFeedPath('r1'), { fetch: send, retryMs: [60_000], wake })({ onEvent: vi.fn(), onReset: vi.fn(), onState: (state) => states.push(state) })
    await vi.waitFor(() => expect(states).toEqual(['connecting']))
    await new Promise((resolve) => setTimeout(resolve, 10))
    expect(send).toHaveBeenCalledTimes(1)
    wake.dispatchEvent(new Event('wake'))
    await vi.waitFor(() => expect(send).toHaveBeenCalledTimes(2))
    expect(states).toEqual(['connecting', 'retrying'])
    stop()
  })

  it('takes a connection that has gone quiet for dead and opens another', async () => {
    // A stream that opens, says it is ready, then never says another word
    // until its request is aborted, as a dead line behaves.
    const send = vi.fn<typeof fetch>(async (_url, init) => {
      const body = new ReadableStream<Uint8Array>({
        start(controller) {
          controller.enqueue(new TextEncoder().encode('id: h:1\nevent: ready\ndata: {}\n\n'))
          init?.signal?.addEventListener('abort', () => controller.error(new Error('aborted')))
        },
      })
      return new Response(body, { status: 200 })
    })
    const stop = eventFeed(connection, repoFeedPath('r1'), { fetch: send, retryMs: [0], silenceMs: 20 })({ onEvent: vi.fn(), onReset: vi.fn() })
    await vi.waitFor(() => expect(send.mock.calls.length).toBeGreaterThanOrEqual(2))
    expect(new Headers(send.mock.calls[1]![1]?.headers).get('Last-Event-ID')).toBe('h:1')
    stop()
  })
})
