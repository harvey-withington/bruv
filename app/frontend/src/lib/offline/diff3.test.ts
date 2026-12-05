import { describe, expect, it } from 'vitest'
import { matchMap, merge3 } from './diff3'

const lines = (...all: string[]) => all.join('\n')

describe('merge3', () => {
  it('takes the only side that changed', () => {
    expect(merge3('a', 'a', 'b')).toEqual({ clean: true, text: 'b' })
    expect(merge3('a', 'b', 'a')).toEqual({ clean: true, text: 'b' })
    expect(merge3('a', 'b', 'b')).toEqual({ clean: true, text: 'b' })
  })

  it('keeps both sides when they changed different lines', () => {
    const base = lines('one', 'two', 'three', 'four')
    const mine = lines('ONE', 'two', 'three', 'four')
    const theirs = lines('one', 'two', 'three', 'FOUR', 'five')
    expect(merge3(base, mine, theirs)).toEqual({ clean: true, text: lines('ONE', 'two', 'three', 'FOUR', 'five') })
  })

  it('keeps a line one side added and drops a line the other removed', () => {
    const base = lines('one', 'two', 'three')
    expect(merge3(base, lines('one', 'one and a half', 'two', 'three'), lines('one', 'two'))).toEqual({ clean: true, text: lines('one', 'one and a half', 'two') })
  })

  it('is a conflict where both changed the same line differently', () => {
    expect(merge3(lines('one', 'two'), lines('one', 'mine'), lines('one', 'theirs'))).toEqual({ clean: false })
  })

  it('is clean where both made the same change', () => {
    expect(merge3(lines('one', 'two'), lines('one', 'same', 'x'), lines('one', 'same', 'x'))).toEqual({ clean: true, text: lines('one', 'same', 'x') })
  })
})

describe('matchMap', () => {
  it('matches the lines two texts share, in order', () => {
    expect(matchMap(['a', 'b', 'c', 'd'], ['a', 'x', 'c', 'd'])).toEqual([0, -1, 2, 3])
    expect(matchMap(['a', 'b', 'c'], ['c', 'a', 'b'])).toEqual([1, 2, -1])
    expect(matchMap([], ['a'])).toEqual([])
    expect(matchMap(['a'], [])).toEqual([-1])
  })
})

describe('a long text', () => {
  it('merges scattered edits', () => {
    const base = Array.from({ length: 400 }, (_, i) => `line ${i}`)
    const mine = [...base]
    mine[10] = 'mine 10'
    mine.splice(200, 0, 'mine inserted')
    const theirs = [...base]
    theirs[350] = 'theirs 350'
    theirs.splice(5, 1)
    const want = [...mine]
    want[want.indexOf('line 350')] = 'theirs 350'
    want.splice(5, 1)
    expect(merge3(base.join('\n'), mine.join('\n'), theirs.join('\n'))).toEqual({ clean: true, text: want.join('\n') })
  })

  it('treats a rewrite against an edit as a conflict', () => {
    expect(merge3('one\ntwo', 'completely different', 'one\ntwo!').clean).toBe(false)
  })
})
