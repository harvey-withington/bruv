import { describe, expect, it, vi } from 'vitest'
import { connect, desktopShell, forgetDevice, isLoopback, saveDevice, TOKEN_KEY, V1_SERVER_KEY, V1_TOKEN_KEY } from './connection'
import type { ActiveServer } from './contract.gen'

describe('desktopShell', () => {
  it('is null in a browser', () => {
    expect(desktopShell({})).toBeNull()
  })

  it("calls the shell's bound methods by their wire names", async () => {
    const GetFolderChoice = vi.fn(async () => 'D:/Vaults')
    const shell = desktopShell({ go: { bridge: { Shell: { GetFolderChoice } } } })
    await expect(shell?.getFolderChoice('Folder')).resolves.toBe('D:/Vaults')
    expect(GetFolderChoice).toHaveBeenCalledExactlyOnceWith('Folder')
  })

  it('rejects a method this build of the shell lacks', async () => {
    const shell = desktopShell({ go: { bridge: { Shell: {} } } })
    await expect(shell?.getActiveServer()).rejects.toThrow('GetActiveServer')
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

  it('stays paired with the token BRUV 1.0 gave this browser for this server', async () => {
    localStorage.setItem(V1_TOKEN_KEY, 'old')
    localStorage.setItem(V1_SERVER_KEY, `${location.origin}/`)
    const backend = await connect()
    expect(backend?.url).toBe(location.origin)
    expect(localStorage.getItem(TOKEN_KEY)).toBe('old')
    expect(localStorage.getItem(V1_TOKEN_KEY)).toBeNull()
    expect(localStorage.getItem(V1_SERVER_KEY)).toBeNull()
  })

  it('ignores a BRUV 1.0 token for another server', async () => {
    localStorage.setItem(V1_TOKEN_KEY, 'old')
    localStorage.setItem(V1_SERVER_KEY, 'https://elsewhere.example')
    await expect(connect()).resolves.toBeNull()
    expect(localStorage.getItem(TOKEN_KEY)).toBeNull()
  })

  it('forgets the token when the device is unpaired', async () => {
    saveDevice({ device_token: 'tok', device_id: 'd1', device_name: 'Phone' })
    forgetDevice()
    expect(localStorage.getItem(TOKEN_KEY)).toBeNull()
    await expect(connect()).resolves.toBeNull()
  })
})

describe('connect, in the desktop app', () => {
  const shellFor = (active: ActiveServer) => desktopShell({ go: { bridge: { Shell: { GetActiveServer: async () => active } } } })

  it("uses the app's own server, whose vaults are on this computer", async () => {
    const backend = await connect(undefined, shellFor({ url: 'http://127.0.0.1:9870', token: 'own', local: true, connection_id: '', name: '', local_name: 'DEVIANT' }))
    expect(backend).toMatchObject({ url: 'http://127.0.0.1:9870', local: true, serverName: '', localName: 'DEVIANT' })
    expect(backend?.shell).not.toBeNull()
  })

  it('uses the saved server that was chosen', async () => {
    const backend = await connect(undefined, shellFor({ url: 'http://ripped:9870', token: 'theirs', local: false, connection_id: 'c1', name: 'Home', local_name: 'DEVIANT' }))
    expect(backend).toMatchObject({ url: 'http://ripped:9870', local: false, serverName: 'Home', connectionId: 'c1', localName: 'DEVIANT' })
    expect(backend?.shell).not.toBeNull()
  })
})

describe('isLoopback', () => {
  it('knows the names of this machine', () => {
    expect(['http://localhost:9870', 'http://127.0.0.1:9870', 'http://[::1]:9870', 'http://127.1.2.3'].map(isLoopback)).toEqual([true, true, true, true])
    expect(['https://bruv.example', 'http://192.168.1.20:9870', 'http://localhost.example', 'wails://wails', 'nonsense'].map(isLoopback)).toEqual([false, false, false, false, false])
  })
})
