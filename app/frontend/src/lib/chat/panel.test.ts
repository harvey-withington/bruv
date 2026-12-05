import { beforeEach, describe, expect, it } from 'vitest'
import { chatPanel } from './panel.svelte'

beforeEach(() => {
  localStorage.clear()
  chatPanel.reset()
})

describe('what the chats remember', () => {
  it("starts with a card's chat closed and a project chat told the whole board", () => {
    expect([chatPanel.card, chatPanel.contextLevel]).toEqual([false, 'all'])
  })

  it('remembers each on the device', () => {
    chatPanel.toggleCard()
    chatPanel.contextLevel = 'metadata'
    chatPanel.card = false
    chatPanel.reset()
    expect([chatPanel.card, chatPanel.contextLevel]).toEqual([true, 'metadata'])
  })

  it('goes back to the whole board when what is kept names no level', () => {
    localStorage.setItem('bruv-project-chat-context', 'everything')
    chatPanel.reset()
    expect(chatPanel.contextLevel).toBe('all')
  })
})
