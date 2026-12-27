import { beforeEach, describe, expect, it, vi } from 'vitest'
import { mockBackend } from '../api/mock'
import { desktopSession } from '../thisComputer.fixtures'
import { toasts } from '../toast.svelte'
import { deleteLocalChats } from './localChats'

beforeEach(() => {
  toasts.items = []
})

describe('deleteLocalChats', () => {
  it("deletes each chat's session on this computer", async () => {
    const deleteLocalUncliChat = vi.fn(async () => {})
    const { shell } = mockBackend({ shell: { deleteLocalUncliChat } })
    await deleteLocalChats(shell!, 'r1', [{ kind: 'card', id: 'c1' }, { kind: 'project', id: 'p1' }])
    expect(deleteLocalUncliChat.mock.calls).toEqual([['bruv/r1/card/c1'], ['bruv/r1/project/p1']])
    expect(toasts.items).toEqual([])
  })

  it('says when one could not be deleted', async () => {
    const { shell } = mockBackend({ shell: { deleteLocalUncliChat: async () => Promise.reject(new Error('locked')) } })
    await deleteLocalChats(shell!, 'r1', [{ kind: 'card', id: 'c1' }])
    expect(toasts.items[0]?.message).toBe("Couldn't delete the CLI chat of what was deleted: locked")
  })

  it('is what the desktop app does when a card goes', async () => {
    const deleteLocalUncliChat = vi.fn(async () => {})
    const backend = await desktopSession({ deleteLocalUncliChat }, { server: { listRepos: async () => [{ id: 'r1', name: 'Home', path: '', description: '', disabled: false }] } })
    backend.feed.emit('chats.deleted', { chats: [{ kind: 'card', id: 'c1' }] })
    await vi.waitFor(() => expect(deleteLocalUncliChat).toHaveBeenCalledExactlyOnceWith('bruv/r1/card/c1'))
  })
})
