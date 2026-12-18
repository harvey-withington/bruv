import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeAll, describe, expect, it, vi } from 'vitest'
import { mockBackend } from '../../lib/api/mock'
import type { UncliHost, UncliPlace } from '../../lib/chat/engine.svelte'
import { defineFakeUncliChat, findUncliChat } from '../../lib/chat/uncli.fixtures'
import { session } from '../../lib/session.svelte'
import { VaultStore } from '../../lib/vault.svelte'
import UncliChat from './UncliChat.svelte'

vi.mock('@goodegg/uncli-chat/element', () => ({}))

function place(recorded = '', host: UncliHost = 'device') {
  return {
    host,
    url: 'http://127.0.0.1:9871/uncli',
    token: 'tok',
    getChat: vi.fn(async () => recorded),
    setChat: vi.fn(async () => {}),
  } satisfies UncliPlace
}

function setup(at = place()) {
  const vault = new VaultStore('r1', mockBackend().repo('r1'))
  const onclose = vi.fn()
  render(UncliChat, { vault, chat: { kind: 'card', id: 'c1' }, place: at, title: 'Trip', about: 'about the trip', runsOn: { provider: 'claude', model: '' }, onclose, closeLabel: 'Close card detail' })
  return { ...at, onclose }
}

beforeAll(defineFakeUncliChat)
afterEach(() => vi.restoreAllMocks())

/** The window on its own server (null), or on another one, by name. */
function using(server: string | null) {
  vi.spyOn(session, 'local', 'get').mockReturnValue(server === null)
  vi.spyOn(session, 'serverLabel', 'get').mockReturnValue(server ?? '')
}

describe('UncliChat', () => {
  it("shows UNCLI's chat at its place, signed in with its token", async () => {
    setup(place('s1'))
    const el = await findUncliChat()
    expect(el.getAttribute('src')).toBe('http://127.0.0.1:9871/uncli')
    expect(el.getAttribute('link-schemes')).toBe('bruv')
    expect(el.host?.headers?.()).toEqual({ Authorization: 'Bearer tok' })
    expect(el.host?.turnContext?.()).toBe('about the trip')
    expect(el.host?.composerControls?.[0]).toMatchObject({ id: 'mode', value: 'edit' })
    await vi.waitFor(() => expect(el.session).toBe('s1'))
    expect(el.newSession).not.toHaveBeenCalled()
  })

  it('starts the chat a session of its own on the chosen CLI, and records it', async () => {
    const { getChat, setChat } = setup()
    const el = await findUncliChat()
    await vi.waitFor(() => expect(setChat).toHaveBeenCalledWith('bruv/r1/card/c1', 'new-1'))
    expect(getChat).toHaveBeenCalledWith('bruv/r1/card/c1')
    expect(el.newSession).toHaveBeenCalledWith('chat', '', '', { meta: 'bruv/r1/card/c1', title: 'Trip', provider: 'claude' })
  })

  it("says so when the chat's session can't be opened", async () => {
    const at = { ...place(), getChat: () => Promise.reject(new Error('the record is broken')) }
    render(UncliChat, { vault: new VaultStore('r1', mockBackend().repo('r1')), chat: { kind: 'project', id: 'p1' }, place: at, title: 'Trip', about: '', runsOn: null })
    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't open the chat's session: the record is broken")
  })

  it("keeps UNCLI's chat in sight when the session can't start, for its setup steps, and tries again when asked", async () => {
    const at = place()
    at.getChat.mockRejectedValueOnce(new Error("Claude Code isn't signed in"))
    render(UncliChat, { vault: new VaultStore('r1', mockBackend().repo('r1')), chat: { kind: 'card', id: 'c1' }, place: at, title: 'Trip', about: '', runsOn: null })
    expect(await screen.findByRole('alert')).toHaveTextContent("Claude Code isn't signed in")
    const el = await findUncliChat()
    await userEvent.click(screen.getByRole('button', { name: 'Try again' }))
    await vi.waitFor(() => expect(at.setChat).toHaveBeenCalledWith('bruv/r1/card/c1', 'new-1'))
    expect(el.newSession).toHaveBeenCalledOnce()
    expect(screen.queryByRole('alert')).toBeNull()
  })

  it('closes from its own bar, which says whose CLIs answer', async () => {
    using(null)
    const { onclose } = setup(place('s1'))
    await userEvent.click(screen.getByRole('button', { name: 'Close card detail' }))
    expect(onclose).toHaveBeenCalledOnce()
    expect(screen.getByText('CLIs on this computer, through UNCLI')).toBeInTheDocument()
  })

  it("says the CLIs are this computer's, not the server's it uses", () => {
    using('RIPPED')
    setup(place('s1'))
    expect(screen.getByText('CLIs on this computer, not on RIPPED, through UNCLI')).toBeInTheDocument()
  })

  it('says whose CLIs answer with no close button too, as in the project chat', () => {
    using(null)
    render(UncliChat, { vault: new VaultStore('r1', mockBackend().repo('r1')), chat: { kind: 'project', id: 'p1' }, place: place('s1'), title: 'Trip', about: '', runsOn: null })
    expect(screen.getByText('CLIs on this computer, through UNCLI')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /close/i })).toBeNull()
  })

  it("says when the shown session's CLI can't use the board tools", async () => {
    setup(place('s1'))
    const el = await findUncliChat()
    const line = /can't use BRUV's board tools/
    el.reportRunsOn('claude')
    await vi.waitFor(() => expect(el.session).toBe('s1'))
    expect(screen.queryByText(line)).toBeNull()
    el.reportRunsOn('codex')
    expect(await screen.findByText(line)).toBeInTheDocument()
  })

  it("says when the CLIs are the server's", () => {
    using('RIPPED')
    setup(place('s1', 'server'))
    expect(screen.getByText('CLIs on RIPPED, the server, through UNCLI')).toBeInTheDocument()
  })
})
