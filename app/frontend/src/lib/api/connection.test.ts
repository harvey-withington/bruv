import { describe, expect, it, vi } from 'vitest'
import { connect, desktopShell, forgetDevice, isLoopback, saveDevice, TOKEN_KEY } from './connection'

describe('desktopShell', () => {
  it('is null in a browser', () => {
    expect(desktopShell({})).toBeNull()
  })

  it("calls the shell's bound methods by their wire names", async () => {
    const GetLocalServer = vi.fn(async () => ({ url: 'http://127.0.0.1:9870', token: 'abc' }))
    const shell = desktopShell({ go: { bridge: { Shell: { GetLocalServer } } } })
    await expect(shell?.getLocalServer()).resolves.toEqual({ url: 'http://127.0.0.1:9870', token: 'abc' })
  })

  it('rejects a method this build of the shell lacks', async () => {
    const shell = desktopShell({ go: { bridge: { Shell: {} } } })
    await expect(shell?.getLocalServer()).rejects.toThrow('GetLocalServer')
  })
})

describe('connect', () => {
  it('is null in a browser that has no token, so the connect screen shows', async () => {
    await expect(connect()).resolves.toBeNull()
  })

  it("uses the page's own server with the token kept from pairing", async () => {
    saveDevice({ device_token: 'tok', device_id: 'd1', device_name: 'Phone' })
    expect(localStorage.getItem(TOKEN_KEY)).toBe('tok')
    const backend = await connect()
    expect(backend?.url).toBe(location.origin)
    expect(backend?.shell).toBeNull()
  })

  it('forgets the token when the device is unpaired', async () => {
    saveDevice({ device_token: 'tok', device_id: 'd1', device_name: 'Phone' })
    forgetDevice()
    expect(localStorage.getItem(TOKEN_KEY)).toBeNull()
    await expect(connect()).resolves.toBeNull()
  })
})

describe('isLoopback', () => {
  it('knows the names of this machine', () => {
    expect(['http://localhost:9870', 'http://127.0.0.1:9870', 'http://[::1]:9870', 'http://127.1.2.3'].map(isLoopback)).toEqual([true, true, true, true])
    expect(['https://bruv.example', 'http://192.168.1.20:9870', 'http://localhost.example', 'wails://wails', 'nonsense'].map(isLoopback)).toEqual([false, false, false, false, false])
  })
})
