import { describe, expect, it, vi } from 'vitest'
import { ApiError, bind, httpBackend, rpc } from './client'

const connection = { url: 'http://bruv.test', token: 'secret' }

const reply = (body: unknown, status = 200) =>
  vi.fn(async (_url: RequestInfo | URL, _init?: RequestInit) => new Response(JSON.stringify(body), { status }))

describe('bind', () => {
  it('maps camelCase methods onto wire names with positional params', async () => {
    const call = vi.fn(async () => 'ok')
    const api = bind<{ getCard(id: string, deep: boolean): Promise<string> }>(['GetCard'], call)
    await expect(api.getCard('abc', true)).resolves.toBe('ok')
    expect(call).toHaveBeenCalledWith('GetCard', ['abc', true])
  })
})

describe('rpc', () => {
  it('posts JSON-RPC with the token and returns the result', async () => {
    const send = reply({ jsonrpc: '2.0', id: 1, result: { version: '1.0' } })
    const result = await rpc(connection, '/server/rpc', { fetch: send })('GetBuildInfo', [])
    expect(result).toEqual({ version: '1.0' })
    const [url, init] = send.mock.calls[0]!
    expect(url).toBe('http://bruv.test/server/rpc')
    expect(new Headers(init?.headers).get('Authorization')).toBe('Bearer secret')
    expect(JSON.parse(String(init?.body))).toMatchObject({ jsonrpc: '2.0', method: 'GetBuildInfo', params: [] })
  })

  it("throws the server's message with its kind", async () => {
    const send = reply({ jsonrpc: '2.0', id: 1, error: { code: -32000, message: 'No such card', data: { code: 'not_found' } } })
    const failure = await rpc(connection, '/x', { fetch: send })('GetCard', ['abc']).catch((e: unknown) => e)
    expect(failure).toBeInstanceOf(ApiError)
    expect(failure).toMatchObject({ message: 'No such card', code: 'not_found' })
  })

  it('treats an error with no kind as internal', async () => {
    const send = reply({ jsonrpc: '2.0', id: 1, error: { code: -32602, message: 'Nope takes 1 argument' } })
    await expect(rpc(connection, '/x', { fetch: send })('Nope', [])).rejects.toMatchObject({ code: 'internal' })
  })

  it('takes a method an older server lacks as unsupported, though it does not say so', async () => {
    const send = reply({ jsonrpc: '2.0', id: 1, error: { code: -32601, message: "this BRUV doesn't offer Nope" } })
    await expect(rpc(connection, '/x', { fetch: send })('Nope', [])).rejects.toMatchObject({ code: 'unsupported' })
  })

  it('says the device is not paired on a 401', async () => {
    const send = vi.fn(async () => new Response('nope', { status: 401 }))
    await expect(rpc(connection, '/x', { fetch: send })('GetBuildInfo', [])).rejects.toMatchObject({
      code: 'unauthorized',
      message: "This device isn't paired with BRUV.",
    })
  })

  it('says BRUV is not answering when the request fails', async () => {
    const send = vi.fn(async () => {
      throw new TypeError('Failed to fetch')
    })
    const failure = await rpc(connection, '/x', { fetch: send })('GetBuildInfo', []).catch((e: unknown) => e)
    expect(failure).toMatchObject({ code: 'unavailable' })
    expect((failure as ApiError).message).not.toContain('Failed to fetch')
  })

  it('gives up after the timeout', async () => {
    const send = vi.fn(
      (_url: RequestInfo | URL, init?: RequestInit) =>
        new Promise<Response>((_resolve, reject) => {
          init?.signal?.addEventListener('abort', () => reject(new DOMException('aborted', 'AbortError')))
        }),
    )
    await expect(rpc(connection, '/x', { fetch: send, timeoutMs: 5 })('GetBuildInfo', [])).rejects.toMatchObject({
      code: 'unavailable',
      message: 'BRUV took too long to answer.',
    })
  })

  it('treats a reply that is not JSON as unreachable', async () => {
    const send = vi.fn(async () => new Response('<html>proxy error</html>', { status: 502 }))
    await expect(rpc(connection, '/x', { fetch: send })('GetBuildInfo', [])).rejects.toMatchObject({ code: 'unavailable' })
  })
})

describe('httpBackend', () => {
  it('sends server calls to /server/rpc', async () => {
    const send = reply({ jsonrpc: '2.0', id: 1, result: { version: '2.0', desktop: false } })
    const backend = httpBackend(connection, null, { fetch: send })
    await expect(backend.server.getBuildInfo()).resolves.toEqual({ version: '2.0', desktop: false })
    expect(send.mock.calls[0]![0]).toBe('http://bruv.test/server/rpc')
    expect(backend.shell).toBeNull()
  })
})

describe('a backend, beyond its calls', () => {
  it('says so when the server no longer knows the token', async () => {
    const onUnauthorized = vi.fn()
    const send = vi.fn(async () => new Response('nope', { status: 401 }))
    await expect(rpc({ ...connection, onUnauthorized }, '/x', { fetch: send })('GetBuildInfo', [])).rejects.toMatchObject({ code: 'unauthorized' })
    expect(onUnauthorized).toHaveBeenCalledTimes(1)
  })

  it('asks the server what it is without a token', async () => {
    const send = reply({ version: '2.0', desktop: false, protocol: 7, capabilities: [] })
    const backend = httpBackend(connection, null, { fetch: send })
    await expect(backend.version()).resolves.toMatchObject({ protocol: 7 })
    const [url, init] = send.mock.calls[0]!
    expect(url).toBe('http://bruv.test/version')
    expect(new Headers(init?.headers).get('Authorization')).toBeNull()
    expect(backend.url).toBe('http://bruv.test')
  })

  it("subscribes to the server's own feed, and reconnects it when asked", async () => {
    const send = vi
      .fn<typeof fetch>()
      .mockRejectedValueOnce(new TypeError('offline'))
      .mockImplementation(() => new Promise<Response>(() => {}))
    const backend = httpBackend(connection, null, { fetch: send })
    const stop = backend.subscribe({ onEvent: vi.fn(), onReset: vi.fn() })
    await vi.waitFor(() => expect(send).toHaveBeenCalledTimes(1))
    expect(send.mock.calls[0]![0]).toBe('http://bruv.test/server/events')
    await new Promise((resolve) => setTimeout(resolve, 10))
    backend.reconnect() // well before the half second it would have waited
    await vi.waitFor(() => expect(send).toHaveBeenCalledTimes(2), { timeout: 200 })
    stop()
  })
})
