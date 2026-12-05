import { beforeEach, describe, expect, it } from 'vitest'
import { CHAT_DEFAULT, MAIN_DEFAULT, MIN_PANE, cardSplit } from './cardSplit.svelte'

beforeEach(() => {
  localStorage.clear()
  cardSplit.reset()
})

describe('cardSplit', () => {
  it('starts at 1.0 widths', () => {
    expect([cardSplit.main, cardSplit.chat]).toEqual([MAIN_DEFAULT, CHAT_DEFAULT])
  })

  it('moves the edge between the card and its chat, keeping the whole', () => {
    cardSplit.resizeChat(500)
    expect([cardSplit.main, cardSplit.chat]).toEqual([MAIN_DEFAULT + CHAT_DEFAULT - 500, 500])
  })

  it('leaves neither narrower than the least a pane takes', () => {
    cardSplit.resizeChat(10)
    expect(cardSplit.chat).toBe(MIN_PANE)
    cardSplit.resizeChat(5000)
    expect([cardSplit.main, cardSplit.chat]).toEqual([MIN_PANE, cardSplit.maxChat])
  })

  it('keeps the widths on the device once asked to', () => {
    cardSplit.resizeChat(450)
    cardSplit.reset()
    expect(cardSplit.chat).toBe(CHAT_DEFAULT)
    cardSplit.resizeChat(450)
    cardSplit.keep()
    cardSplit.reset()
    expect(cardSplit.chat).toBe(450)
  })

  it('ignores a kept width it cannot use', () => {
    localStorage.setItem('bruv-card-chat-width', 'wide')
    localStorage.setItem('bruv-card-main-width', '20')
    cardSplit.reset()
    expect([cardSplit.main, cardSplit.chat]).toEqual([MAIN_DEFAULT, CHAT_DEFAULT])
  })
})
