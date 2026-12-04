import { describe, expect, it, vi } from 'vitest'
import { ApiError } from './client'
import { awaitPairing, claimPairing, enrol, getVersion, localPair, requestPairing } from './pairing'

const URL = 'http://bruv.test'
const device = { device_token: 'tok', device_id: 'd1', device_name: 'Phone' }
const ticket = { id: 'r1', claim: 'c1' }

type Answer = [status: number, body?: unknown]

/** A server that gives the next answer to each call. */
function answering(...answers: Answer[]) {
  return vi.fn(async (_url: RequestInfo | URL, _init?: RequestInit) => {
    const [status, body] = answers.shift() ?? [500]
    return new Response(body === undefined ? null : JSON.stringify(body), { status })
  })
}

const sent = (send: ReturnType<typeof answering>, call = 0) => {
  const [url, init] = send.mock.calls[call]!
  return { url: String(url), method: init?.method, body: init?.body ? (JSON.parse(String(init.body)) as unknown) : null, headers: new Headers(init?.headers) }
}

describe('getVersion', () => {
  it('asks with no token and reads the protocol', async () => {
    const send = answering([200, { version: '2.0.0', desktop: false, protocol: 1, capabilities: ['pair-code'] }])
    await expect(getVersion(URL, { fetch: send })).resolves.toMatchObject({ protocol: 1 })
    expect(sent(send)).toMatchObject({ url: 'http://bruv.test/version', method: 'GET' })
    expect(sent(send).headers.get('Authorization')).toBeNull()
  })
})

describe('requestPairing', () => {
  it('posts the code and name as JSON and returns the ticket', async () => {
    const send = answering([200, ticket])
    await expect(requestPairing(URL, 'ABCDE23456', 'Phone', { fetch: send })).resolves.toEqual(ticket)
    const call = sent(send)
    expect(call).toMatchObject({ url: 'http://bruv.test/pair/request', method: 'POST', body: { code: 'ABCDE23456', name: 'Phone' } })
    expect(call.headers.get('Content-Type')).toBe('application/json')
  })

  it('says a refused code is no longer valid, and a 429 to wait', async () => {
    await expect(requestPairing(URL, 'X', 'Phone', { fetch: answering([403, { error: 'no' }]) })).rejects.toThrow("That pairing code isn't valid any more")
    await expect(requestPairing(URL, 'X', 'Phone', { fetch: answering([429, { error: 'no' }]) })).rejects.toThrow('Too many tries')
  })

  it("passes on what the server said about anything else, and says when it can't be reached", async () => {
    await expect(requestPairing(URL, 'X', '', { fetch: answering([400, { error: 'give this device a name' }]) })).rejects.toThrow('The server answered 400: give this device a name')
    await expect(requestPairing(URL, 'X', 'Phone', { fetch: answering([502]) })).rejects.toThrow('The server answered 502.')
    const failure = await requestPairing(URL, 'X', 'Phone', { fetch: vi.fn().mockRejectedValue(new TypeError('offline')) }).catch((error: unknown) => error)
    expect(failure).toBeInstanceOf(ApiError)
    expect(failure).toMatchObject({ code: 'unavailable' })
  })
})

describe('claimPairing', () => {
  it('is null while waiting, then the device', async () => {
    const send = answering([202, { error: 'waiting' }], [200, device])
    await expect(claimPairing(URL, ticket, { fetch: send })).resolves.toBeNull()
    await expect(claimPairing(URL, ticket, { fetch: send })).resolves.toEqual(device)
    expect(sent(send)).toMatchObject({ url: 'http://bruv.test/pair/claim', body: ticket })
  })

  it('tells denied from expired', async () => {
    await expect(claimPairing(URL, ticket, { fetch: answering([403]) })).rejects.toThrow("This device wasn't allowed.")
    await expect(claimPairing(URL, ticket, { fetch: answering([404]) })).rejects.toThrow('Nobody answered in time')
  })

  it('refuses an answer with no token in it', async () => {
    await expect(claimPairing(URL, ticket, { fetch: answering([200, { device_id: 'd1' }]) })).rejects.toThrow('no device token')
  })
})

describe('awaitPairing', () => {
  it('asks again each time the server says not yet', async () => {
    const send = answering([202], [202], [200, device])
    await expect(awaitPairing(URL, ticket, { fetch: send, retryMs: 0 })).resolves.toEqual(device)
    expect(send).toHaveBeenCalledTimes(3)
  })

  it('rides out a moment out of reach, and a 429', async () => {
    const send = vi.fn<typeof fetch>().mockRejectedValueOnce(new TypeError('offline')).mockResolvedValueOnce(new Response(null, { status: 429 })).mockResolvedValueOnce(new Response(JSON.stringify(device)))
    await expect(awaitPairing(URL, ticket, { fetch: send, retryMs: 0 })).resolves.toEqual(device)
  })

  it('gives up when the server stays out of reach', async () => {
    const send = vi.fn<typeof fetch>().mockRejectedValue(new TypeError('offline'))
    await expect(awaitPairing(URL, ticket, { fetch: send, retryMs: 0 })).rejects.toMatchObject({ code: 'unavailable' })
    expect(send).toHaveBeenCalledTimes(5)
  })

  it('ends at once when denied, and when cancelled', async () => {
    await expect(awaitPairing(URL, ticket, { fetch: answering([403]), retryMs: 0 })).rejects.toThrow("wasn't allowed")
    const abort = new AbortController()
    abort.abort()
    const send = answering([202])
    await expect(awaitPairing(URL, ticket, { fetch: send, retryMs: 0, signal: abort.signal })).rejects.toThrow('cancelled')
    expect(send).not.toHaveBeenCalled()
  })
})

describe('enrol and localPair', () => {
  it('sends the connection token in the body, never the address', async () => {
    const send = answering([200, device])
    await expect(enrol(URL, 'bootstrap', 'Laptop', { fetch: send })).resolves.toEqual(device)
    expect(sent(send)).toMatchObject({ url: 'http://bruv.test/auth/enrol', body: { bootstrap_token: 'bootstrap', device_name: 'Laptop' } })
  })

  it('says a wrong connection token is wrong', async () => {
    await expect(enrol(URL, 'nope', 'Laptop', { fetch: answering([401, { error: 'no' }]) })).rejects.toThrow("That connection token isn't right.")
  })

  it('pairs this machine with only a name, and says when that is off or refused', async () => {
    const send = answering([200, device])
    await expect(localPair(URL, 'Laptop', { fetch: send })).resolves.toEqual(device)
    expect(sent(send)).toMatchObject({ url: 'http://bruv.test/auth/local-pair', body: { device_name: 'Laptop' } })
    await expect(localPair(URL, 'Laptop', { fetch: answering([404]) })).rejects.toThrow('turned off on this server')
    await expect(localPair(URL, 'Laptop', { fetch: answering([405]) })).rejects.toThrow('turned off on this server')
    await expect(localPair(URL, 'Laptop', { fetch: answering([403]) })).rejects.toThrow('on its own computer')
  })
})
