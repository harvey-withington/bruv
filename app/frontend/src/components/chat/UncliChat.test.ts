import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeAll, describe, expect, it, vi } from 'vitest'
import type { LocalUncli } from '../../lib/api/contract.gen'
import { mockBackend } from '../../lib/api/mock'
import { defineFakeUncliChat, findUncliChat } from '../../lib/chat/uncli.fixtures'
import { VaultStore } from '../../lib/vault.svelte'
import UncliChat from './UncliChat.svelte'

vi.mock('@goodegg/uncli-chat/element', () => ({}))

const local: LocalUncli = { url: 'http://127.0.0.1:9871/uncli', token: 'tok', ready: true }

function setup(recorded = '') {
  const getLocalUncliChat = vi.fn(async () => recorded)
  const updateLocalUncliChat = vi.fn(async () => {})
  const backend = mockBackend({ shell: { getLocalUncliChat, updateLocalUncliChat } })
  const vault = new VaultStore('r1', backend.repo('r1'))
  const onclose = vi.fn()
  render(UncliChat, { vault, chat: { kind: 'card', id: 'c1' }, shell: backend.shell!, local, title: 'Trip', about: 'about the trip', runsOn: { provider: 'claude', model: '' }, onclose, closeLabel: 'Close card detail' })
  return { getLocalUncliChat, updateLocalUncliChat, onclose }
}

beforeAll(defineFakeUncliChat)

describe('UncliChat', () => {
  it("shows UNCLI's chat on this computer's UNCLI, signed in with the window's token", async () => {
    setup('s1')
    const el = await findUncliChat()
    expect(el.getAttribute('src')).toBe('http://127.0.0.1:9871/uncli')
    expect(el.getAttribute('link-schemes')).toBe('bruv')
    expect(el.host?.headers?.()).toEqual({ Authorization: 'Bearer tok' })
    expect(el.host?.turnContext?.()).toBe('about the trip')
    expect(el.host?.composerControls?.[0]).toMatchObject({ id: 'mode', value: 'edit' })
    await vi.waitFor(() => expect(el.session).toBe('s1'))
    expect(el.newSession).not.toHaveBeenCalled()
  })

  it('starts the chat a session of its own on the chosen CLI, recorded on this computer', async () => {
    const { getLocalUncliChat, updateLocalUncliChat } = setup()
    const el = await findUncliChat()
    await vi.waitFor(() => expect(updateLocalUncliChat).toHaveBeenCalledWith('bruv/r1/card/c1', 'new-1'))
    expect(getLocalUncliChat).toHaveBeenCalledWith('bruv/r1/card/c1')
    expect(el.newSession).toHaveBeenCalledWith('chat', '', '', { meta: 'bruv/r1/card/c1', title: 'Trip', provider: 'claude' })
  })

  it("says so when the chat's session can't be opened", async () => {
    const backend = mockBackend({ shell: { getLocalUncliChat: () => Promise.reject(new Error('the record is broken')) } })
    render(UncliChat, { vault: new VaultStore('r1', backend.repo('r1')), chat: { kind: 'project', id: 'p1' }, shell: backend.shell!, local, title: 'Trip', about: '', runsOn: null })
    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't open the chat's session: the record is broken")
  })

  it('closes from its own bar', async () => {
    const { onclose } = setup('s1')
    await userEvent.click(screen.getByRole('button', { name: 'Close card detail' }))
    expect(onclose).toHaveBeenCalledOnce()
    expect(screen.getByText('Through UNCLI, on this computer')).toBeInTheDocument()
  })
})
