import { afterEach, describe, expect, it, vi } from 'vitest'
import { ApiError } from './api/client'
import type { Paired } from './api/pairing'
import { cleanCode, ConnectFlow, guessDeviceName, takePairingCode, type ConnectApi } from './connectFlow.svelte'

const URL = 'http://bruv.test'
const device: Paired = { device_token: 'tok', device_id: 'd1', device_name: 'Phone' }
const ticket = { id: 'r1', claim: 'c1' }

function api(overrides: Partial<ConnectApi> = {}): ConnectApi {
  return {
    requestPairing: vi.fn(async () => ticket),
    awaitPairing: vi.fn(async () => device),
    enrol: vi.fn(async () => device),
    localPair: vi.fn(async () => device),
    ...overrides,
  }
}

afterEach(() => history.replaceState(null, '', '/'))

describe('takePairingCode', () => {
  it("reads a pairing link's code and takes it out of the address", () => {
    history.replaceState(null, '', '/?x=1#/pair/abcde23456')
    expect(takePairingCode()).toBe('ABCDE23456')
    expect(location.hash).toBe('')
    expect(location.search).toBe('?x=1')
  })

  it('leaves any other address alone', () => {
    history.replaceState(null, '', '/#/p/p1/c/c1')
    expect(takePairingCode()).toBe('')
    expect(location.hash).toBe('#/p/p1/c/c1')
  })
})

describe('cleanCode and guessDeviceName', () => {
  it('reads a code however it was typed', () => {
    expect(cleanCode(' abcde-23456 ')).toBe('ABCDE23456')
  })

  it('names the device by what the browser runs on', () => {
    expect(guessDeviceName('Mozilla/5.0 (Linux; Android 14; Pixel 8)')).toBe('Android phone')
    expect(guessDeviceName('Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X)')).toBe('iPhone')
    expect(guessDeviceName('Mozilla/5.0 (Windows NT 10.0; Win64; x64)')).toBe('Windows PC')
    expect(guessDeviceName('Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)')).toBe('Mac')
    expect(guessDeviceName('curl/8')).toBe('Browser')
  })
})

describe('ConnectFlow', () => {
  it('starts from the code in the link and a guessed name, ready to send', () => {
    const flow = new ConnectFlow(URL, vi.fn(), 'abcde23456', api())
    expect(flow.code).toBe('ABCDE23456')
    expect(flow.name).not.toBe('')
    expect(flow.ready).toBe(true)
  })

  it('needs a code and a name', () => {
    const flow = new ConnectFlow(URL, vi.fn(), '', api())
    expect(flow.ready).toBe(false)
    flow.code = 'abc'
    expect(flow.ready).toBe(true)
    flow.name = '  '
    expect(flow.ready).toBe(false)
  })

  it('gives the code, waits to be allowed, then hands over the device', async () => {
    let allow: (paired: Paired) => void = () => {}
    const calls = api({ awaitPairing: vi.fn(() => new Promise<Paired>((resolve) => (allow = resolve))) })
    const onpaired = vi.fn()
    const flow = new ConnectFlow(URL, onpaired, 'abcde-23456', calls)
    flow.name = ' Pixel '
    const done = flow.submit()
    await vi.waitFor(() => expect(flow.phase).toBe('waiting'))
    expect(calls.requestPairing).toHaveBeenCalledWith(URL, 'ABCDE23456', 'Pixel')
    expect(flow.code).toBe('') // spent

    allow(device)
    await done
    expect(onpaired).toHaveBeenCalledWith(device)
  })

  it('goes back to the form saying why when the code is refused, or the device is', async () => {
    const refused = new ConnectFlow(URL, vi.fn(), 'abc', api({ requestPairing: vi.fn(async () => Promise.reject(new ApiError('That code is spent.', 'unauthorized'))) }))
    await refused.submit()
    expect([refused.phase, refused.failure]).toEqual(['form', 'That code is spent.'])

    const onpaired = vi.fn()
    const denied = new ConnectFlow(URL, onpaired, 'abc', api({ awaitPairing: vi.fn(async () => Promise.reject(new ApiError("This device wasn't allowed.", 'unauthorized'))) }))
    await denied.submit()
    expect([denied.phase, denied.failure]).toEqual(['form', "This device wasn't allowed."])
    expect(onpaired).not.toHaveBeenCalled()
  })

  it('stops waiting when cancelled, without a failure', async () => {
    let signal: AbortSignal | undefined
    const calls = api({
      awaitPairing: vi.fn(
        (_url, _ticket, options) =>
          new Promise<Paired>((_resolve, reject) => {
            signal = options?.signal
            signal?.addEventListener('abort', () => reject(new Error('pairing cancelled')))
          }),
      ),
    })
    const flow = new ConnectFlow(URL, vi.fn(), 'abc', calls)
    const done = flow.submit()
    await vi.waitFor(() => expect(flow.phase).toBe('waiting'))
    flow.cancel()
    await done
    expect(signal?.aborted).toBe(true)
    expect([flow.phase, flow.failure]).toEqual(['form', ''])
  })

  it('pairs with a connection token instead', async () => {
    const calls = api()
    const onpaired = vi.fn()
    const flow = new ConnectFlow(URL, onpaired, '', calls)
    flow.setMode('token')
    expect(flow.ready).toBe(false)
    flow.token = ' bootstrap '
    flow.name = 'Laptop'
    await flow.submit()
    expect(calls.enrol).toHaveBeenCalledWith(URL, 'bootstrap', 'Laptop')
    expect(onpaired).toHaveBeenCalledWith(device)
    expect(flow.token).toBe('') // not kept once used
  })

  it('pairs this machine with nothing but a name', async () => {
    const calls = api()
    const onpaired = vi.fn()
    const flow = new ConnectFlow(URL, onpaired, '', calls)
    flow.name = 'This PC'
    await flow.pairLocal()
    expect(calls.localPair).toHaveBeenCalledWith(URL, 'This PC')
    expect(onpaired).toHaveBeenCalledWith(device)
  })

  it('clears the last failure when the way in is changed', async () => {
    const flow = new ConnectFlow(URL, vi.fn(), 'abc', api({ requestPairing: vi.fn(async () => Promise.reject(new Error('no'))) }))
    await flow.submit()
    expect(flow.failure).toBe('no')
    flow.setMode('token')
    expect(flow.failure).toBe('')
  })
})
