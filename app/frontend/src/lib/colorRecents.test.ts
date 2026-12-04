import { expect, it } from 'vitest'
import { loadRecents, MAX_RECENTS, RECENTS_KEY, rememberColor, withRecent } from './colorRecents'

const shade = (n: number) => `#0000${n.toString(16).padStart(2, '0')}`

it('has none until a colour is remembered', () => {
  expect(loadRecents()).toEqual([])
})

it('remembers the most recent first, each once, in canonical form', () => {
  rememberColor('#111111')
  rememberColor('#222222')
  expect(rememberColor('111111')).toEqual(['#111111', '#222222'])
  expect(loadRecents()).toEqual(['#111111', '#222222'])
  expect(JSON.parse(localStorage.getItem(RECENTS_KEY)!)).toEqual(['#111111', '#222222'])
})

it('keeps only the last ten', () => {
  for (let n = 0; n < 12; n++) rememberColor(shade(n))
  const recents = loadRecents()
  expect(recents).toHaveLength(MAX_RECENTS)
  expect(recents[0]).toBe(shade(11))
  expect(recents).not.toContain(shade(1))
})

it('leaves the list alone for something that is no colour', () => {
  expect(withRecent(['#111111'], 'tomato')).toEqual(['#111111'])
})

it('reads a damaged store as empty, and drops entries that are no colour', () => {
  localStorage.setItem(RECENTS_KEY, '{not json')
  expect(loadRecents()).toEqual([])
  localStorage.setItem(RECENTS_KEY, '"#111111"')
  expect(loadRecents()).toEqual([])
  localStorage.setItem(RECENTS_KEY, JSON.stringify(['#ABCDEF', 7, 'red', '#abcdef', '#123456']))
  expect(loadRecents()).toEqual(['#abcdef', '#123456'])
})
