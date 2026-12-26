import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { ConnectionInfo, ShellApi } from './api/contract.gen'
import { mockBackend } from './api/mock'
import { PROTOCOL } from './api/pairing'
import { cleanServerUrl, ServerList } from './servers.svelte'
import { toasts } from './toast.svelte'

const NOW = '2027-01-01T00:00:00Z'
const home: ConnectionInfo = { id: 'c1', name: 'Home', url: 'http://ripped:9870', added_at: NOW }
const work: ConnectionInfo = { id: 'c2', name: 'Work', url: 'https://bruv.example', added_at: NOW }
const device = { device_token: 'tok', device_id: 'd1', device_name: 'Desktop' }
const messages = () => toasts.items.map((toast) => toast.message)

function setup(shell: Partial<ShellApi> = {}, active = '') {
  const restart = vi.fn(async () => {})
  const full = mockBackend({ shell: { listConnections: async () => ({ active, connections: [home, work] }), ...shell } }).shell
  const getVersion = vi.fn(async () => ({ version: '2.0.0', desktop: false, protocol: PROTOCOL, capabilities: [] }))
  return { list: new ServerList(full, restart, { getVersion }), restart, getVersion }
}

beforeEach(() => {
  toasts.items = []
})

describe('cleanServerUrl', () => {
  it('keeps the scheme, host and port, and assumes http', () => {
    expect(cleanServerUrl(' ripped:9870 ')).toBe('http://ripped:9870')
    expect(cleanServerUrl('https://bruv.example/')).toBe('https://bruv.example')
    expect(cleanServerUrl('http://100.64.0.7:9870/some/page?x=1')).toBe('http://100.64.0.7:9870')
  })

  it('is empty for what is no address', () => {
    expect(['', '   ', 'ftp://ripped', 'http://', 'not an address'].map(cleanServerUrl)).toEqual(['', '', '', '', ''])
  })
})

describe('ServerList', () => {
  it('has nothing to list in a browser', async () => {
    const list = new ServerList(null, async () => {})
    expect(list.available).toBe(false)
    await list.load()
    expect(list.state).toBe('idle')
  })

  it('loads the saved servers and which is in use', async () => {
    const { list } = setup({}, 'c2')
    expect(list.available).toBe(true)
    await list.load()
    expect(list.state).toBe('ready')
    expect(list.servers).toEqual([home, work])
    expect(list.active).toBe('c2')
  })

  it('says why the list could not be loaded', async () => {
    const { list } = setup({ listConnections: () => Promise.reject(new Error('the file is broken')) })
    await list.load()
    expect(list.state).toBe('failed')
    expect(list.error).toBe('the file is broken')
  })

  it('checks a server answers and speaks this version of the API', async () => {
    const { list, getVersion } = setup()
    await expect(list.check('http://ripped:9870')).resolves.toBeUndefined()
    expect(getVersion).toHaveBeenCalledExactlyOnceWith('http://ripped:9870')
    getVersion.mockResolvedValueOnce({ version: '3.1.0', desktop: false, protocol: PROTOCOL + 1, capabilities: [] })
    await expect(list.check('http://ripped:9870')).rejects.toThrow(/it is BRUV 3\.1\.0, which speaks another version of the API/)
  })

  it('saves a server it was paired with, replacing the entry it already had', async () => {
    const renewed = { ...home, name: 'Home' }
    const createConnection = vi.fn(async () => renewed)
    const { list, restart } = setup({ createConnection })
    await list.load()
    expect(await list.add('http://ripped:9870', device)).toEqual(renewed)
    expect(createConnection).toHaveBeenCalledExactlyOnceWith({ name: '', url: 'http://ripped:9870', device_token: 'tok' })
    expect(list.servers.map((server) => server.id)).toEqual(['c2', 'c1'])
    // Saved, not switched to.
    expect(restart).not.toHaveBeenCalled()
  })

  it('uses a server, and connects the window to it', async () => {
    const updateActiveConnection = vi.fn(async () => ({ url: home.url, token: 't', local: false, connection_id: 'c1', name: 'Home', local_name: 'DEVIANT' }))
    const { list, restart } = setup({ updateActiveConnection })
    await list.load()
    await list.use('c1')
    expect(updateActiveConnection).toHaveBeenCalledExactlyOnceWith('c1')
    expect(list.active).toBe('c1')
    expect(restart).toHaveBeenCalledTimes(1)
    expect(list.switching).toBeNull()

    // The one already in use is not switched to again.
    await list.use('c1')
    expect(updateActiveConnection).toHaveBeenCalledTimes(1)
  })

  it('stays where it is when the switch fails, and says why', async () => {
    const { list, restart } = setup({ updateActiveConnection: () => Promise.reject(new Error('no server with id "c9"')) })
    await list.load()
    await list.use('c9')
    expect(list.active).toBe('')
    expect(restart).not.toHaveBeenCalled()
    expect(messages()).toEqual(['Couldn\'t switch servers: no server with id "c9"'])
  })

  it('renames a server', async () => {
    const updateConnection = vi.fn(async () => ({ ...home, name: 'Ripped' }))
    const { list } = setup({ updateConnection })
    await list.load()
    await list.rename('c1', 'Ripped')
    expect(updateConnection).toHaveBeenCalledExactlyOnceWith('c1', { name: 'Ripped' })
    expect(list.servers[0]?.name).toBe('Ripped')
  })

  it("forgets a server; forgetting the one in use goes back to this computer's own", async () => {
    const deleteConnection = vi.fn(async () => {})
    const { list, restart } = setup({ deleteConnection }, 'c1')
    await list.load()
    await list.remove('c2')
    expect(list.servers).toEqual([home])
    expect(restart).not.toHaveBeenCalled()

    await list.remove('c1')
    expect(list.servers).toEqual([])
    expect(list.active).toBe('')
    expect(restart).toHaveBeenCalledTimes(1)
  })

  it('keeps a server it could not forget, and says why', async () => {
    const { list } = setup({ deleteConnection: () => Promise.reject(new Error('the disk is full')) })
    await list.load()
    await list.remove('c1')
    expect(list.servers).toEqual([home, work])
    expect(messages()).toEqual(["Couldn't forget the server: the disk is full"])
  })
})
