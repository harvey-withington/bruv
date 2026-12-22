import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { LocalUncli, ServerUncli } from '../api/contract.gen'
import { mockBackend } from '../api/mock'
import { chatEngine, resolveDeviceEngine, resolveServerEngine } from './engine.svelte'

const ready: LocalUncli = { url: 'http://127.0.0.1:9871/uncli', token: 'tok', ready: true }
const reach = { url: 'http://ripped:9870', token: 'phone' }
const builtin = { engine: 'builtin', fallback: null, host: 'device', detail: '' }

beforeEach(() => chatEngine.reset())

describe('the chat engine in the desktop app', () => {
  const { shell } = mockBackend({ shell: {} })

  it("is BRUV's own unless the device chose UNCLI", () => {
    expect(resolveDeviceEngine(null, shell!, ready)).toEqual(builtin)
    expect(resolveDeviceEngine({ chat_engine: 'builtin' }, shell!, ready)).toEqual(builtin)
    expect(resolveDeviceEngine({ chat_engine: 'uncli' }, shell!, ready)).toMatchObject({ engine: 'uncli', place: { host: 'device', url: ready.url, token: 'tok' } })
    expect(resolveDeviceEngine({ chat_engine: 'uncli' }, shell!, null)).toEqual({ engine: 'pending' })
  })

  it("keeps to BRUV's own, saying why, when this computer's UNCLI can't run", () => {
    expect(resolveDeviceEngine({ chat_engine: 'uncli' }, shell!, { ...ready, ready: false, reason: 'service_account', account: 'LocalSystem' })).toEqual({ engine: 'builtin', fallback: 'service_account', host: 'device', detail: 'LocalSystem' })
    expect(resolveDeviceEngine({ chat_engine: 'uncli' }, shell!, { ...ready, ready: false, reason: 'failed', detail: 'folder locked' })).toEqual({ engine: 'builtin', fallback: 'failed', host: 'device', detail: 'folder locked' })
    expect(resolveDeviceEngine({ chat_engine: 'uncli' }, shell!, null, 'no answer')).toEqual({ engine: 'builtin', fallback: 'failed', host: 'device', detail: 'no answer' })
  })

  it('records sessions on this computer', async () => {
    const updateLocalUncliChat = vi.fn(async () => {})
    const { shell } = mockBackend({ shell: { getLocalUncliChat: async () => 's1', updateLocalUncliChat } })
    const choice = resolveDeviceEngine({ chat_engine: 'uncli' }, shell!, ready)
    if (choice.engine !== 'uncli') throw new Error('want uncli')
    expect(await choice.place.getChat('m')).toBe('s1')
    await choice.place.setChat('m', 's2')
    expect(updateLocalUncliChat).toHaveBeenCalledWith('m', 's2')
  })

  it("asks the shell how UNCLI stands once it's chosen", async () => {
    const getLocalUncli = vi.fn(async () => ready)
    const { shell } = mockBackend({ shell: { getLocalUncli } })
    await chatEngine.loadDevice(shell!, { chat_engine: 'builtin' }, null, reach)
    expect(getLocalUncli).not.toHaveBeenCalled()
    await chatEngine.loadDevice(shell!, { chat_engine: 'uncli' }, null, reach)
    await chatEngine.loadDevice(shell!, { chat_engine: 'uncli' }, null, reach)
    expect(getLocalUncli).toHaveBeenCalledOnce()
    expect(chatEngine.choice).toMatchObject({ engine: 'uncli', place: { host: 'device' } })
  })

  it("chats on the server's UNCLI when the device chose it, as a phone does", async () => {
    const getLocalUncli = vi.fn(async () => ready)
    const getUncli = vi.fn(async (): Promise<ServerUncli> => ({ offered: true, ready: true }))
    const { shell, server } = mockBackend({ shell: { getLocalUncli }, server: { getUncli } })
    await chatEngine.loadDevice(shell!, { chat_engine: 'server' }, server, reach)
    expect(getLocalUncli).not.toHaveBeenCalled()
    expect(chatEngine.choice).toMatchObject({ engine: 'uncli', place: { host: 'server', url: 'http://ripped:9870/uncli', token: 'phone' } })
    // Its AI settings stop sharing them: the device is told why it is on BRUV's own.
    getUncli.mockResolvedValueOnce({ offered: false, ready: true })
    chatEngine.settingsChanged('llm_config')
    await vi.waitFor(() => expect(chatEngine.choice).toEqual({ engine: 'builtin', fallback: 'not_shared', host: 'server', detail: '' }))
  })

  it('says why when the server it chose is not to be had', () => {
    const { server } = mockBackend()
    expect(resolveServerEngine(server, reach, { offered: false, ready: true }, '', true)).toEqual({ engine: 'builtin', fallback: 'not_shared', host: 'server', detail: '' })
    expect(resolveServerEngine(server, reach, null, 'no answer', true)).toEqual({ engine: 'builtin', fallback: 'failed', host: 'server', detail: 'no answer' })
  })
})

describe('the chat engine in a browser', () => {
  const offered: ServerUncli = { offered: true, ready: true }

  it("is the server's UNCLI when it offers it, with the browser's token, sessions recorded on the server", async () => {
    const updateUncliChat = vi.fn(async () => {})
    const { server } = mockBackend({ server: { getUncliChat: async () => 's1', updateUncliChat } })
    const choice = resolveServerEngine(server, reach, offered)
    expect(choice).toMatchObject({ engine: 'uncli', place: { host: 'server', url: 'http://ripped:9870/uncli', token: 'phone' } })
    if (choice.engine !== 'uncli') throw new Error('want uncli')
    expect(await choice.place.getChat('m')).toBe('s1')
    await choice.place.setChat('m', 's2')
    expect(updateUncliChat).toHaveBeenCalledWith('m', 's2')
  })

  it("is BRUV's own when the server doesn't offer it or can't say, and says why when it can't run", () => {
    const { server } = mockBackend()
    expect(resolveServerEngine(server, reach, null)).toEqual({ engine: 'pending' })
    expect(resolveServerEngine(server, reach, { offered: false, ready: true })).toEqual(builtin)
    expect(resolveServerEngine(server, reach, null, 'no answer')).toEqual(builtin)
    expect(resolveServerEngine(server, reach, { offered: true, ready: false, reason: 'failed', detail: 'boom' })).toEqual({ engine: 'builtin', fallback: 'failed', host: 'server', detail: 'boom' })
  })

  it('reads the server once, and again when its AI settings change', async () => {
    const getUncli = vi.fn(async () => offered)
    const { server } = mockBackend({ server: { getUncli } })
    await chatEngine.loadServer(server, reach)
    await chatEngine.loadServer(server, reach)
    expect(getUncli).toHaveBeenCalledOnce()
    expect(chatEngine.choice).toMatchObject({ engine: 'uncli', place: { host: 'server' } })
    getUncli.mockResolvedValueOnce({ offered: false, ready: true })
    chatEngine.settingsChanged('llm_accounts')
    chatEngine.settingsChanged('llm_config')
    await vi.waitFor(() => expect(chatEngine.choice.engine).toBe('builtin'))
    expect(getUncli).toHaveBeenCalledTimes(2)
  })
})
