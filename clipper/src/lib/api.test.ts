import { beforeEach, describe, expect, it, vi } from 'vitest'
import { installChrome, installFetch, result } from '../testing/chrome'
import { SERVER, settings } from '../testing/fixtures'
import { HttpError, clearSettings, enrol, enrolLocal, enrolWithCode, errorText, isNetworkError, isPairingCode, loadSettings, postCapture, repoRPC, saveSettings, serverRPC } from './api'

const paired = { body: { device_token: 'tok', device_id: 'd9', device_name: 'BRUV Clipper' } }

beforeEach(() => {
  installChrome()
})

describe('the pairing kept in the browser', () => {
  it('is there once saved, and gone once cleared', async () => {
    expect(await loadSettings()).toBeNull()
    await saveSettings(settings())
    expect(await loadSettings()).toEqual(settings())
    await clearSettings()
    expect(await loadSettings()).toBeNull()
  })

  it('counts for nothing without a token', async () => {
    await saveSettings(settings({ deviceToken: '' }))
    expect(await loadSettings()).toBeNull()
  })
})

describe('pairing', () => {
  it('pairs with the connection token, sent in the body only', async () => {
    const calls = installFetch(() => paired)
    expect(await enrol(`${SERVER}//`, '  secret  ')).toEqual({ serverURL: SERVER, deviceToken: 'tok', deviceID: 'd9' })
    expect(calls).toEqual([{ url: `${SERVER}/auth/enrol`, method: 'POST', headers: { 'content-type': 'application/json' }, body: { bootstrap_token: 'secret', device_name: 'BRUV Clipper' } }])
  })

  it('asks for the address and a token before it sends anything', async () => {
    const calls = installFetch(() => paired)
    await expect(enrol(SERVER, ' ')).rejects.toThrow(/pairing code or connection token/)
    await expect(enrolLocal(' ')).rejects.toThrow('Enter the BRUV server URL.')
    expect(calls).toEqual([])
  })

  it('pairs with a server on this machine with nothing to prove', async () => {
    const calls = installFetch(() => paired)
    await enrolLocal(SERVER)
    expect(calls[0]).toMatchObject({ url: `${SERVER}/auth/local-pair`, body: { device_name: 'BRUV Clipper' } })
  })

  it('says why the server refused, in the server’s words', async () => {
    installFetch(() => ({ status: 403, body: { error: 'local pairing is for this machine only' } }))
    await expect(enrolLocal(SERVER)).rejects.toThrow('local pairing is for this machine only')
  })

  it('refuses an answer with no token in it', async () => {
    installFetch(() => ({ body: { device_id: 'd9' } }))
    await expect(enrol(SERVER, 'secret')).rejects.toThrow()
  })

  it('tells a pairing code from a token', () => {
    expect(isPairingCode('ABCDEFGHJK')).toBe(true)
    expect(isPairingCode(' abcde-fghjk ')).toBe(true)
    expect(isPairingCode('ABCDEFGHJ0')).toBe(false) // no zero in a code
    expect(isPairingCode('ABCDEFGHJ')).toBe(false)
    expect(isPairingCode('a-long-connection-token-0123456789')).toBe(false)
  })

  it('pairs with a code, asking again until the device is allowed', async () => {
    vi.useFakeTimers()
    try {
      let claims = 0
      const calls = installFetch((call) => {
        if (call.url.endsWith('/pair/request')) return { body: { id: 'p1', claim: 'c1' } }
        return ++claims < 3 ? { status: 202, body: { error: 'waiting to be allowed on a paired device' } } : paired
      })
      const pairing = enrolWithCode(SERVER, 'abcde fghjk')
      await vi.runAllTimersAsync()
      expect(await pairing).toEqual({ serverURL: SERVER, deviceToken: 'tok', deviceID: 'd9' })
      expect(calls[0]?.body).toEqual({ code: 'ABCDEFGHJK', name: 'BRUV Clipper' })
      expect(calls.slice(1).map((call) => call.body)).toEqual([{ id: 'p1', claim: 'c1' }, { id: 'p1', claim: 'c1' }, { id: 'p1', claim: 'c1' }])
    } finally {
      vi.useRealTimers()
    }
  })

  it('says a code was wrong, or the device turned away', async () => {
    installFetch((call) => (call.url.endsWith('/pair/request') ? { body: { id: 'p1', claim: 'c1' } } : { status: 403, body: { error: 'this device was turned away' } }))
    await expect(enrolWithCode(SERVER, 'ABCDEFGHJK')).rejects.toThrow('this device was turned away')
  })
})

describe('calls', () => {
  it('calls the server and the vault by JSON-RPC, with the device’s token', async () => {
    const calls = installFetch(() => result(['ok']))
    expect(await serverRPC(settings(), 'ListRepos', [])).toEqual(['ok'])
    expect(await repoRPC(settings({ repoID: 'my vault' }), 'GetCard', ['c1'])).toEqual(['ok'])
    expect(calls.map((call) => call.url)).toEqual([`${SERVER}/server/rpc`, `${SERVER}/repos/my%20vault/rpc`])
    expect(calls[1]?.headers.authorization).toBe('Bearer device-token')
    expect(calls[1]?.body).toMatchObject({ jsonrpc: '2.0', method: 'GetCard', params: ['c1'] })
  })

  it('needs a vault to call one', async () => {
    const calls = installFetch(() => result(null))
    await expect(repoRPC(settings({ repoID: '' }), 'GetCard', ['c1'])).rejects.toThrow(/No vault selected/)
    await expect(postCapture(settings({ repoID: '' }), {})).rejects.toThrow(/No vault selected/)
    expect(calls).toEqual([])
  })

  it('gives the server’s reason when a call ran and failed', async () => {
    installFetch(() => ({ body: { error: { code: -32000, message: 'that card is gone' } } }))
    await expect(repoRPC(settings(), 'GetCard', ['c1'])).rejects.toThrow('that card is gone')
  })

  it('says the server is too old for a call it doesn’t have', async () => {
    installFetch(() => ({ body: { error: { code: -32601, message: 'no such method' } } }))
    await expect(repoRPC(settings(), 'GetCapturePreview', ['u'])).rejects.toThrow(/GetCapturePreview/)
  })

  it('sends a capture on its own route and reads why one was refused', async () => {
    const calls = installFetch((call) => (call.body && (call.body as { bad?: boolean }).bad ? { status: 400, body: { error: 'a captured file can be at most 64 MB' } } : { body: { cardId: 'c7' } }))
    expect(await postCapture(settings(), { clip: {} })).toEqual({ cardId: 'c7' })
    expect(calls[0]).toMatchObject({ url: `${SERVER}/repos/r1/capture`, method: 'POST', headers: { authorization: 'Bearer device-token', 'content-type': 'application/json' } })
    const refused = postCapture(settings(), { bad: true })
    await expect(refused).rejects.toThrow('a captured file can be at most 64 MB')
    await expect(refused).rejects.toBeInstanceOf(HttpError)
  })

  it('falls back to the status when a refusal says nothing', async () => {
    installFetch(() => ({ status: 500, body: 'oops' }))
    await expect(postCapture(settings(), {})).rejects.toThrow(/500/)
  })
})

describe('failures', () => {
  it('counts an unreachable server and a gateway’s answers as the network, and nothing else', () => {
    expect(isNetworkError(new TypeError('Failed to fetch'))).toBe(true)
    expect(isNetworkError(new HttpError(502, 'bad gateway'))).toBe(true)
    expect(isNetworkError(new HttpError(503, 'unavailable'))).toBe(true)
    expect(isNetworkError(new HttpError(400, 'no'))).toBe(false)
    expect(isNetworkError(new Error('that card is gone'))).toBe(false)
  })

  it('reads as "can’t reach" for the network, and as the server’s words otherwise', () => {
    expect(errorText(new TypeError('Failed to fetch'))).toBe(chrome.i18n.getMessage('err_unreachable'))
    expect(errorText(new Error('that card is gone'))).toBe('that card is gone')
    expect(errorText('odd')).toBe('odd')
  })
})
