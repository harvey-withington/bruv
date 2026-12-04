import { beforeEach, describe, expect, it } from 'vitest'
import { CARD, PROJECT, chatOf, chatVault, message, said, turn } from './fixtures'

beforeEach(() => localStorage.clear())

function setup(...args: Parameters<typeof chatVault>) {
  const made = chatVault(...args)
  return { ...made, session: made.vault.chats.session(CARD) }
}

describe('a chat session', () => {
  it('reads the chat: its messages, the answer in progress and its model', async () => {
    const { session } = setup(chatOf([said('m1', 'Hello')], { turn: turn({ text: 'Hi' }), model: 'model:m-opus' }))
    expect(session.loadState).toBe('loading')
    await session.load()
    expect([session.loadState, session.messages.length, session.running, session.turn?.text, session.model]).toEqual(['ready', 1, true, 'Hi', 'model:m-opus'])
  })

  it('says why a chat could not be read, and reads it again', async () => {
    const { session, getChat } = setup()
    getChat.mockRejectedValueOnce(new Error('offline'))
    await session.load()
    expect([session.loadState, session.error]).toEqual(['error', 'offline'])
    await session.retry()
    expect(session.loadState).toBe('ready')
  })

  it('is one session per chat, however often it is asked for', () => {
    const { vault, session } = setup()
    expect(vault.chats.session({ kind: 'card', id: 'c1' })).toBe(session)
    expect(vault.chats.session(PROJECT)).not.toBe(session)
  })

  it('sends what is typed, and the answer starts', async () => {
    const { session, createChatMessage } = setup()
    await session.load()
    session.draft = '  Plan the launch  '
    await session.send({ populate: true })
    expect(createChatMessage).toHaveBeenCalledExactlyOnceWith(CARD, { text: 'Plan the launch', context_level: undefined, populate: true })
    expect([session.messages.at(-1)?.content, session.running, session.draft]).toEqual(['Plan the launch', true, ''])
    // Nothing more is sent while the AI answers.
    session.draft = 'And another thing'
    await session.send()
    expect(createChatMessage).toHaveBeenCalledTimes(1)
  })

  it('keeps what was typed when it could not be sent, and across a restart', async () => {
    const { vault, session, createChatMessage } = setup()
    createChatMessage.mockRejectedValueOnce(new Error('no model is set up'))
    session.draft = 'Hello'
    await expect(session.send()).rejects.toThrow('no model is set up')
    expect([session.draft, session.sending]).toEqual(['Hello', false])
    expect(localStorage.getItem('bruv-chat-draft:card:c1')).toBe('Hello')
    expect(vault.chats.session(PROJECT).draft).toBe('')
    session.draft = ''
    expect(localStorage.getItem('bruv-chat-draft:card:c1')).toBeNull()
  })

  it('shows the answer as the feed says it is written, and reads the chat when it ends', async () => {
    const { session, backend, stored } = setup(chatOf([said('m1', 'Hello')], { turn: turn() }))
    await session.load()
    backend.feed.emit('chat.progress', { chat: CARD, seq: 3, call: 2, text: 'Working on it', used: 120, budget: 2000, over_budget: false })
    expect(session.turn).toMatchObject({ seq: 3, call: 2, text: 'Working on it', used: 120, budget: 2000 })
    // An older report that arrives late changes nothing; nor does another chat's.
    backend.feed.emit('chat.progress', { chat: CARD, seq: 2, call: 1, text: 'Work', used: 60, budget: 2000, over_budget: false })
    backend.feed.emit('chat.progress', { chat: PROJECT, seq: 9, call: 1, text: 'Elsewhere', used: 1, budget: 0, over_budget: false })
    expect(session.turn?.text).toBe('Working on it')
    stored(chatOf([said('m1', 'Hello'), message('m2', { content: 'Done.' })]))
    backend.feed.emit('chat.changed', { chat: CARD, running: false })
    await expect.poll(() => session.running).toBe(false)
    expect(session.messages.map((each) => each.content)).toEqual(['Hello', 'Done.'])
  })

  it('picks up an answer started on another device', async () => {
    const { session, backend, stored } = setup()
    await session.load()
    stored(chatOf([said('m1', 'From the phone')], { turn: turn() }))
    backend.feed.emit('chat.changed', { chat: CARD, running: true })
    await expect.poll(() => session.running).toBe(true)
    expect(session.messages).toHaveLength(1)
  })

  it('stops, bookmarks, settles suggestions, changes the model and clears', async () => {
    const edits = [
      { id: 'e1', tool: 'set_card_title', input: {}, label: 'Rename', detail: '', status: 'pending' },
      { id: 'e2', tool: 'add_card_tags', input: {}, label: 'Tag', detail: '', status: 'pending' },
    ]
    const { session, deleteChatTurn, deleteChatMessages } = setup(chatOf([message('m1', { pending_edits: edits })], { turn: turn() }))
    await session.load()
    await session.stop()
    expect(deleteChatTurn).toHaveBeenCalledExactlyOnceWith(CARD)
    await session.bookmark(session.messages[0]!)
    expect(session.messages[0]?.bookmarked).toBe(true)
    const settled = await session.settle('m1', ['e1'], ['e2'])
    expect(settled?.pending_edits?.map((edit) => edit.status)).toEqual(['accepted', 'rejected'])
    await session.setModel('tier:fast')
    expect(session.model).toBe('tier:fast')
    await session.clear()
    expect(deleteChatMessages).toHaveBeenCalledExactlyOnceWith(CARD)
    expect([session.messages, session.turn]).toEqual([[], null])
  })
})
