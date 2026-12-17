import { render, screen } from '@testing-library/svelte'
import { beforeAll, beforeEach, describe, expect, it, vi } from 'vitest'
import type { LocalUncli, ShellApi, UIPreferences } from '../../lib/api/contract.gen'
import { mockBackend } from '../../lib/api/mock'
import { chatEngine } from '../../lib/chat/engine.svelte'
import { defineFakeUncliChat, findUncliChat } from '../../lib/chat/uncli.fixtures'
import { devicePreferences } from '../../lib/devicePreferences.svelte'
import { desktopSession } from '../../lib/thisComputer.fixtures'
import { VaultStore } from '../../lib/vault.svelte'
import { uiPreferences } from '../settingsFixtures'
import ChatSurface from './ChatSurface.svelte'

vi.mock('@goodegg/uncli-chat/element', () => ({}))

const ready: LocalUncli = { url: 'http://127.0.0.1:9871/uncli', token: 'tok', ready: true }
const emptyChat = async () => ({ chat: { kind: 'card' as const, id: 'c1' }, messages: [], turn: null, model: '', engine: 'builtin' as const })

async function setup(prefs: Partial<UIPreferences>, shell: Partial<ShellApi>) {
  const all: UIPreferences = { ...uiPreferences, ...prefs }
  await desktopSession({ getUIPreferences: async () => all, getLocalUncliChat: async () => 's1', ...shell })
  devicePreferences.value = all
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
})
