import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { ConnectionInfo, ServerIdentity } from './api/contract.gen'
import { mockBackend, type Stubs } from './api/mock'
import { t } from './i18n'
import { session } from './session.svelte'

const says = (name: string, computer = name) => async (): Promise<ServerIdentity> => ({ name, computer })
const tooOld = () => Promise.reject(new Error('no such method'))

const start = ({ server, ...stubs }: Stubs) =>
  session.start(mockBackend({ server: { getBuildInfo: async () => ({ version: '2.0.0', desktop: false }), listRepos: async () => [], ...server }, ...stubs }))

beforeEach(() => session.close())

describe("the servers' names", () => {
  it('calls the server in a browser what it calls itself', async () => {
    await start({ url: 'http://100.1.2.3:9870', server: { getServerIdentity: says('RIPPED') } })
    await vi.waitFor(() => expect(session.serverLabel).toBe('RIPPED'))
    expect(session.serverPlace).toBe('RIPPED')
    expect(session.localName).toBe('')
    expect(t('uncli.server.section')).toBe('Chats on RIPPED, for phones and browsers')
  })

  it('goes by its address with one too old to say', async () => {
    await start({ url: 'http://ripped.local:9870', server: { getServerIdentity: tooOld } })
    expect(session.serverLabel).toBe('ripped.local')
    expect(session.identity).toBeNull()
  })

  it("marks the desktop app's own as this PC", async () => {
    await start({ local: true, localName: 'DEVIANT', shell: {}, server: { getServerIdentity: tooOld } })
    expect(session.serverLabel).toBe('DEVIANT')
    expect(session.serverPlace).toBe('DEVIANT (this PC)')
    expect(session.localPlace).toBe('DEVIANT (this PC)')
  })

  it("keeps the desktop app's own name for a saved server, and remembers what that server calls itself", async () => {
    const updateConnection = vi.fn(async (id: string) => ({ id, name: 'Home', url: 'http://ripped:9870' }) as ConnectionInfo)
    await start({ local: false, url: 'http://ripped:9870', connectionId: 'c1', serverName: 'Home', localName: 'DEVIANT', shell: { updateConnection }, server: { getServerIdentity: says('RIPPED') } })
    await vi.waitFor(() => expect(updateConnection).toHaveBeenCalledExactlyOnceWith('c1', { server_name: 'RIPPED' }))
    expect(session.serverPlace).toBe('Home')
    expect(session.localPlace).toBe('DEVIANT (this PC)')
    session.renamed('c1', 'Den')
    expect(session.serverPlace).toBe('Den')
    session.renamed('c2', 'Other')
    expect(session.serverPlace).toBe('Den')
  })
})
