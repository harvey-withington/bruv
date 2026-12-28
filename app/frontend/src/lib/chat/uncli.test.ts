import { afterEach, describe, expect, it, vi } from 'vitest'
import type { UncliChat } from '@goodegg/uncli-chat/element'
import type { UncliProvider } from '../api/contract.gen'
import { t } from '../i18n'
import { cardTurnContext, chatHost, chatMeta, chosenRunsOn, DELETED_ELSEWHERE_MS, followChatSessions, modeControl, openChatSession, parseRunsOn, projectTurnContext, runsOnFor, runsOnGroups, runsOnValue, turnContext, type ChatSessions } from './uncli'

/** A stand-in for the element: its events, and the sessions it makes. */
function fakeElement(made = 'new-1') {
  const target = new EventTarget() as UncliChat
  target.session = ''
  target.newSession = vi.fn(async () => made)
  return target
}

function sessions(recorded = ''): ChatSessions & { saved: string[] } {
  const saved: string[] = []
  return {
    saved,
    get: async () => recorded,
    set: async (s) => void saved.push(s),
    title: () => 'Trip',
    meta: 'bruv/r1/card/c1',
    runsOn: () => null,
  }
}

describe('a chat on UNCLI', () => {
  it('is known by its vault and its card or project', () => {
    expect(chatMeta('r1', { kind: 'card', id: 'c1' })).toBe('bruv/r1/card/c1')
    expect(chatMeta('r1', { kind: 'project', id: 'p1' })).toBe('bruv/r1/project/p1')
  })

  it('shows the session it had', async () => {
    const el = fakeElement()
    await openChatSession(el, sessions('s1'))
    expect(el.session).toBe('s1')
    expect(el.newSession).not.toHaveBeenCalled()
  })

  it('starts one named after it, with its meta, on the chosen CLI and model, and records it', async () => {
    const el = fakeElement()
    const s = { ...sessions(), runsOn: () => ({ provider: 'claude', model: 'sonnet' }) }
    const saved: string[] = []
    s.set = async (x) => void saved.push(x)
    await openChatSession(el, s)
    expect(el.newSession).toHaveBeenCalledWith('chat', '', 'sonnet', { meta: 'bruv/r1/card/c1', title: 'Trip', provider: 'claude' })
    expect(saved).toEqual(['new-1'])
  })

  it("leaves the CLI to UNCLI when none is chosen", async () => {
    const el = fakeElement()
    await openChatSession(el, sessions())
    expect(el.newSession).toHaveBeenCalledWith('chat', '', '', { meta: 'bruv/r1/card/c1', title: 'Trip' })
  })

  const gone = (type: 'uncli-deleted' | 'uncli-missing', session: string) => new CustomEvent(type, { detail: { session } })
  afterEach(() => {
    vi.restoreAllMocks()
    vi.useRealTimers()
  })

  it('makes its New chat itself, replaces a deleted or missing one, and records one the element started', async () => {
    vi.spyOn(document, 'hasFocus').mockReturnValue(true)
    const el = fakeElement()
    const s = sessions('s1')
    const onError = vi.fn()
    const stop = followChatSessions(el, s, onError)
    const newChat = new CustomEvent('uncli-new-chat', { cancelable: true })
    el.dispatchEvent(newChat)
    expect(newChat.defaultPrevented).toBe(true)
    el.dispatchEvent(gone('uncli-deleted', 's1'))
    el.dispatchEvent(new CustomEvent('uncli-new-session', { detail: { session: 's9', previous: 's1' } }))
    await vi.waitFor(() => expect(s.saved).toEqual(['s9', 'new-1', 'new-1']))
    el.dispatchEvent(gone('uncli-missing', 's1'))
    await vi.waitFor(() => expect(el.newSession).toHaveBeenCalledTimes(3))
    stop()
    el.dispatchEvent(gone('uncli-missing', 's1'))
    await Promise.resolve()
    expect(el.newSession).toHaveBeenCalledTimes(3)
    expect(onError).not.toHaveBeenCalled()
  })

  it('starts no chat for a card or project that was deleted with its chat', async () => {
    const el = fakeElement()
    const s = { ...sessions(), get: vi.fn(async () => '') }
    followChatSessions(el, s, vi.fn())
    el.dispatchEvent(gone('uncli-deleted', 's1'))
    await vi.waitFor(() => expect(s.get).toHaveBeenCalled())
    await Promise.resolve()
    expect(el.newSession).not.toHaveBeenCalled()
  })

  it('shows the chat another page started when it was deleted there, and starts one if none did', async () => {
    vi.useFakeTimers()
    vi.spyOn(document, 'hasFocus').mockReturnValue(false)
    const el = fakeElement()
    let recorded = 's1'
    const s = { ...sessions(), get: async () => recorded }
    followChatSessions(el, s, vi.fn())
    el.dispatchEvent(gone('uncli-deleted', 's1'))
    await vi.advanceTimersByTimeAsync(DELETED_ELSEWHERE_MS / 2)
    expect(el.newSession).not.toHaveBeenCalled()
    recorded = 's2'
    await vi.advanceTimersByTimeAsync(DELETED_ELSEWHERE_MS)
    expect(el.session).toBe('s2')
    expect(el.newSession).not.toHaveBeenCalled()

    el.dispatchEvent(gone('uncli-deleted', 's2'))
    await vi.advanceTimersByTimeAsync(DELETED_ELSEWHERE_MS)
    expect(el.newSession).toHaveBeenCalledOnce()
  })
})

describe('what new chats open on', () => {
  const providers: UncliProvider[] = [
    { id: 'claude', name: 'Claude Code', ready: true, models: [{ id: 'sonnet', label: 'Sonnet' }], board_tools: true, default_model: 'sonnet' },
    { id: 'codex', name: 'Codex', ready: false, reason: "Codex isn't installed", models: [], board_tools: false },
  ]

  it('is a group per CLI, a CLI that cannot run now listed but not chosen', () => {
    expect(runsOnGroups(providers, t)).toEqual([
      {
        label: 'Claude Code',
        options: [
          { value: runsOnValue({ provider: 'claude', model: '' }), label: 'Claude Code · its default (Sonnet)', disabled: false },
          { value: runsOnValue({ provider: 'claude', model: 'sonnet' }), label: 'Claude Code · Sonnet', disabled: false },
        ],
      },
      { label: "Codex: Codex isn't installed", options: [{ value: runsOnValue({ provider: 'codex', model: '' }), label: 'Codex · its own choice of model', disabled: true }] },
    ])
  })

  it('round-trips through a select, blank being UNCLI\'s default', () => {
    expect(runsOnValue({ provider: '', model: '' })).toBe('')
    expect(parseRunsOn('')).toEqual({ provider: '', model: '' })
    expect(parseRunsOn(runsOnValue({ provider: 'claude', model: 'opus' }))).toEqual({ provider: 'claude', model: 'opus' })
    expect(chosenRunsOn({ provider: '', model: '' })).toBeNull()
  })
})

describe('the host', () => {
  it("signs in with BRUV's token, follows bruv: links and offers cards to mention", async () => {
    const follow = vi.fn()
    const host = chatHost({
      token: 'tok',
      follow,
      searchCards: async () => [{ card_id: 'c2', title: 'Eggs [large]', type: '', project_context: 'Home / Shop' }],
      context: () => 'about',
      controls: [],
      enter: 'newline',
    })
    expect(host.enter).toBe('newline')
    expect(host.headers?.()).toEqual({ Authorization: 'Bearer tok' })
    expect(host.openLink?.('bruv:card:c2')).toBe(true)
    expect(follow).toHaveBeenCalledWith('card:c2')
    expect(host.openLink?.('https://example.com')).toBe(false)
    expect(await host.complete?.('eggs')).toEqual([{ label: 'Eggs [large]', detail: 'Home / Shop', insert: '[Eggs \\[large\\]](bruv:card:c2)' }])
    expect(await host.complete?.('  ')).toEqual([])
    expect(host.turnContext?.()).toBe('about')
  })

  it("puts the AI's mode in the message box, for every chat", () => {
    const onChange = vi.fn()
    const control = modeControl('suggest', t, onChange)
    expect(control).toMatchObject({ id: 'mode', label: 'Chat Mode', value: 'suggest' })
    expect('options' in control && control.options.map((o) => [o.id, o.label, o.tone])).toEqual([
      ['chat', 'Chat', 'success'],
      ['suggest', 'Suggest', 'warning'],
      ['edit', 'Edit', 'danger'],
    ])
    if ('onChange' in control) {
      control.onChange('edit')
      control.onChange('nonsense')
    }
    expect(onChange.mock.calls).toEqual([['edit']])
  })

  it("tells the model in Chat mode that the board can't be changed, before it tries", () => {
    expect(turnContext('About the trip.', 'edit')).toBe('About the trip.')
    expect(turnContext('About the trip.', 'suggest')).toBe('About the trip.')
    const told = turnContext('About the trip.', 'chat')
    expect(told).toMatch(/^About the trip\. /)
    expect(told).toContain("the board can't be changed")
    expect(told).toContain('switch to Suggest or Edit')
  })

  it('tells the model what the user has open', () => {
    expect(cardTurnContext({ id: 'c1', title: 'Trip', type: 'Plan' })).toBe(
      'The user has the BRUV card [Trip](bruv:card:c1), a Plan card, open beside this chat. Read and change it with the bruv board tools.',
    )
    expect(projectTurnContext({ label: 'Home / Life / Trip' })).toBe(
      'The user has the BRUV project "Home / Life / Trip" open beside this chat. Read and change its cards with the bruv board tools.',
    )
  })
})

describe('runsOnFor', () => {
  it("opens a project's chat as a card's unless it has its own choice", () => {
    const card = { provider: 'claude', model: 'opus' }
    const own = { provider: 'antigravity', model: '' }
    const same = { uncli_runs_on: card, uncli_project_runs_on: { provider: '', model: '' } }
    expect(runsOnFor('project', same)).toEqual(card)
    expect(runsOnFor('project', { ...same, uncli_project_runs_on: own })).toEqual(own)
    expect(runsOnFor('card', { ...same, uncli_project_runs_on: own })).toEqual(card)
    expect(runsOnFor('project', null)).toBeNull()
  })
})
