import { describe, expect, it, vi } from 'vitest'
import { allowSignIn, awaitSignInPairing, denySignIn, getSignIn, requestSignInPairing } from './signIn'

const URL = 'http://bruv.test'
const signIn = { id: 's1', client: 'Claude Code', vault_id: 'v1', vault_name: 'Home', returns_to: '127.0.0.1:4000', expires_at: '2027-01-01T00:10:00Z' }
const back = 'http://127.0.0.1:4000/cb?code=abc&state=x'

type Answer = [status: number, body?: unknown]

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

describe('sign-in calls', () => {
  it('reads what asks, with no token', async () => {
    const send = answering([200, signIn])
    await expect(getSignIn(URL, 's1', { fetch: send })).resolves.toEqual(signIn)
    expect(sent(send)).toMatchObject({ url: 'http://bruv.test/oauth/requests/s1', method: 'GET' })
    expect(sent(send).headers.get('Authorization')).toBeNull()
  })

  it('says a sign-in that is gone should be started again', async () => {
    await expect(getSignIn(URL, 's1', { fetch: answering([404, { error: 'gone' }]) })).rejects.toThrow('Start it again from the assistant')
  })

  it("allows with this browser's token and returns where to go", async () => {
    const send = answering([200, { redirect: back }])
    await expect(allowSignIn(URL, 's1', 'Claude Code', { fetch: send, token: 'tok' })).resolves.toBe(back)
    expect(sent(send)).toMatchObject({ url: 'http://bruv.test/oauth/requests/s1/allow', body: { name: 'Claude Code' } })
    expect(sent(send).headers.get('Authorization')).toBe('Bearer tok')
  })

  it('says a token the server no longer knows means pairing by code', async () => {
    await expect(allowSignIn(URL, 's1', 'x', { fetch: answering([401, { error: 'no' }]), token: 'old' })).rejects.toMatchObject({ code: 'unauthorized' })
  })

  it('denies', async () => {
    const send = answering([200, { redirect: 'http://127.0.0.1/cb?error=access_denied' }])
    await expect(denySignIn(URL, 's1', { fetch: send })).resolves.toContain('error=access_denied')
    expect(sent(send).url).toBe('http://bruv.test/oauth/requests/s1/deny')
  })

  it('asks a paired device with a code, then waits for its answer', async () => {
    const send = answering([200, { id: 'p1', claim: 'c1' }], [202], [200, { redirect: back }])
    const ticket = await requestSignInPairing(URL, 's1', 'ABCDE23456', 'Claude Code', { fetch: send })
    expect(sent(send)).toMatchObject({ url: 'http://bruv.test/oauth/requests/s1/pair', body: { code: 'ABCDE23456', name: 'Claude Code' } })
    await expect(awaitSignInPairing(URL, 's1', ticket, { fetch: send, retryMs: 0 })).resolves.toBe(back)
    expect(sent(send, 2)).toMatchObject({ url: 'http://bruv.test/oauth/requests/s1/claim', body: { id: 'p1', claim: 'c1' } })
  })

  it('says a refused code is no longer valid', async () => {
    await expect(requestSignInPairing(URL, 's1', 'X', 'n', { fetch: answering([403, { error: 'no' }]) })).rejects.toThrow("That pairing code isn't valid any more.")
  })
})
