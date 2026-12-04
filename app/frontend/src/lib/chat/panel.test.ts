import { beforeEach, describe, expect, it } from 'vitest'
import { chatPanel } from './panel.svelte'

beforeEach(() => {
  localStorage.clear()
  chatPanel.reset()
})

describe('where the chats sit', () => {
  it('starts with both chats closed and a project chat told the whole board', () => {
    expect([chatPanel.open, chatPanel.card, chatPanel.contextLevel]).toEqual([false, false, 'all'])
  })

  it('remembers each on the device, apart from the Workspace panel', () => {
    chatPanel.toggle()
    chatPanel.toggleCard()
    chatPanel.contextLevel = 'metadata'
    chatPanel.open = false
    chatPanel.card = false
    chatPanel.reset()
    expect([chatPanel.open, chatPanel.card, chatPanel.contextLevel]).toEqual([true, true, 'metadata'])
    expect(localStorage.getItem('bruv-workspace-panel-open')).toBeNull()
  })

  it('goes back to the whole board when what is kept names no level', () => {
    localStorage.setItem('bruv-project-chat-context', 'everything')
    chatPanel.reset()
    expect(chatPanel.contextLevel).toBe('all')
  })
})
