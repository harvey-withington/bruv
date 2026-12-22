import { render, screen } from '@testing-library/svelte'
import { beforeAll, beforeEach, describe, expect, it, vi } from 'vitest'
import type { LocalUncli, ServerApi, ServerUncli, ShellApi, UIPreferences } from '../../lib/api/contract.gen'
import { mockBackend } from '../../lib/api/mock'
import { chatEngine } from '../../lib/chat/engine.svelte'
import { llmConfig } from '../../lib/chat/fixtures'
import { defineFakeUncliChat, findUncliChat } from '../../lib/chat/uncli.fixtures'
import { devicePreferences } from '../../lib/devicePreferences.svelte'
import { session } from '../../lib/session.svelte'
import { desktopSession, elsewhere } from '../../lib/thisComputer.fixtures'
import { VaultStore } from '../../lib/vault.svelte'
import { uiPreferences } from '../settingsFixtures'
import ChatSurface from './ChatSurface.svelte'

vi.mock('@goodegg/uncli-chat/element', () => ({}))

const ready: LocalUncli = { url: 'http://127.0.0.1:9871/uncli', token: 'tok', ready: true }
const emptyChat = async () => ({ chat: { kind: 'card' as const, id: 'c1' }, messages: [], turn: null, model: '', engine: 'builtin' as const })

async function setup(prefs: Partial<UIPreferences>, shell: Partial<ShellApi>, server: Partial<ServerApi> = {}) {
  const all: UIPreferences = { ...uiPreferences, ...prefs }
  await desktopSession({ getUIPreferences: async () => all, getLocalUncliChat: async () => 's1', ...shell }, { ...elsewhere, server })
  devicePreferences.value = all
  const vault = new VaultStore('r1', mockBackend({ repo: { getChat: emptyChat } }).repo('r1'))
  render(ChatSurface, { vault, chat: { kind: 'card', id: 'c1' }, title: 'Trip', about: '' })
}

/** A browser's chat: no shell, the server saying how its UNCLI stands. */
async function inBrowser(uncli: ServerUncli, server: Partial<ServerApi> = {}) {
  const backend = mockBackend({ url: 'http://ripped:9870', server: { getBuildInfo: async () => ({ version: '2.0.0', desktop: false }), listRepos: async () => [], getUncli: async () => uncli, getUncliChat: async () => 's9', ...server } })
  await session.start(backend)
  const vault = new VaultStore('r1', mockBackend({ repo: { getChat: emptyChat } }).repo('r1'))
  render(ChatSurface, { vault, chat: { kind: 'card', id: 'c1' }, title: 'Trip', about: '' })
}

beforeAll(defineFakeUncliChat)
beforeEach(() => chatEngine.reset())

describe('ChatSurface', () => {
  it("is BRUV's own chat unless this device chose UNCLI", async () => {
    await setup({ chat_engine: 'builtin' }, {})
    expect(await screen.findByText('No messages yet. Start a conversation.')).toBeInTheDocument()
    expect(document.querySelector('uncli-chat')).toBeNull()
  })

  it("is UNCLI's chat when this device chose it and its UNCLI runs", async () => {
    await setup({ chat_engine: 'uncli' }, { getLocalUncli: async () => ready })
    const el = await findUncliChat()
    await vi.waitFor(() => expect(el.session).toBe('s1'))
  })

  it("keeps to BRUV's own, saying why, when this computer's UNCLI can't run", async () => {
    await setup({ chat_engine: 'uncli' }, { getLocalUncli: async () => ({ ...ready, ready: false, reason: 'service_account', account: 'LocalSystem' }) })
    expect(await screen.findByRole('status')).toHaveTextContent("UNCLI won't run as Windows' LocalSystem account")
    expect(await screen.findByText('No messages yet. Start a conversation.')).toBeInTheDocument()
  })

  it("is the server's UNCLI in the desktop app when this device chose it, on the server's choice of CLI", async () => {
    const getLocalUncli = vi.fn(async () => ready)
    await setup({ chat_engine: 'server' }, { getLocalUncli }, {
      getUncli: async () => ({ offered: true, ready: true }),
      getUncliChat: async () => '',
      getLLMStatus: async () => ({ configured: true, key_storage: 'keychain' }),
      getLLMConfig: async () => llmConfig({ uncli_runs_on: { provider: 'antigravity', model: '' } }),
      getLLMRegistry: async () => ({ routing: { models: [], routers: [], default: '', tasks: {} }, providers: [] }),
    })
    const el = await findUncliChat()
    expect(el.getAttribute('src')).toBe('http://ripped:9870/uncli')
    await vi.waitFor(() => expect(el.newSession).toHaveBeenCalledWith('chat', '', '', expect.objectContaining({ provider: 'antigravity' })))
    expect(getLocalUncli).not.toHaveBeenCalled()
  })

  it("keeps to BRUV's own in the desktop app, saying where to share them, when the server it chose doesn't share its CLIs", async () => {
    await setup({ chat_engine: 'server' }, {}, { getUncli: async () => ({ offered: false, ready: true }) })
    expect(await screen.findByRole('status')).toHaveTextContent("the server doesn't share its CLIs")
  })

  it("is the server's UNCLI in a browser when the server offers it", async () => {
    await inBrowser({ offered: true, ready: true })
    const el = await findUncliChat()
    expect(el.getAttribute('src')).toBe('http://ripped:9870/uncli')
    expect(el.host?.headers?.()).toEqual({ Authorization: 'Bearer test-token' })
    await vi.waitFor(() => expect(el.session).toBe('s9'))
  })

  it("is BRUV's own in a browser when the server doesn't offer its UNCLI", async () => {
    await inBrowser({ offered: false, ready: true })
    expect(await screen.findByText('No messages yet. Start a conversation.')).toBeInTheDocument()
    expect(screen.queryByRole('status')).toBeNull()
  })

  it("keeps to BRUV's own in a browser, saying why, when the server's UNCLI can't run", async () => {
    await inBrowser({ offered: true, ready: false, reason: 'service_account', account: 'LocalSystem' })
    expect(await screen.findByRole('status')).toHaveTextContent("the server runs as Windows' LocalSystem account")
  })

  it("opens a browser's new chat on the CLI the server chose, once it has read it", async () => {
    await inBrowser({ offered: true, ready: true }, {
      getUncliChat: async () => '',
      getLLMStatus: async () => ({ configured: true, key_storage: 'keychain' }),
      getLLMConfig: async () => llmConfig({ uncli_runs_on: { provider: 'antigravity', model: '' } }),
      getLLMRegistry: async () => ({ routing: { models: [], routers: [], default: '', tasks: {} }, providers: [] }),
    })
    const el = await findUncliChat()
    await vi.waitFor(() => expect(el.newSession).toHaveBeenCalled())
    expect(el.newSession).toHaveBeenCalledWith('chat', '', '', expect.objectContaining({ provider: 'antigravity' }))
  })
})
