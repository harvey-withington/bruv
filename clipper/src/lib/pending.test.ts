import { beforeEach, describe, expect, it } from 'vitest'
import { installChrome, installFetch, result, type FakeChrome } from '../testing/chrome'
import { settings } from '../testing/fixtures'
import { saveSettings } from './api'
import { loadPendingCards, refreshPendingBadge } from './pending'

const waiting = (count: number) => Array.from({ length: count }, (_, i) => ({ cardId: `c${i}`, title: `Post ${i}`, url: `https://x.com/a/status/${i}`, platform: 'twitter' }))
let fake: FakeChrome

beforeEach(() => {
  fake = installChrome()
})

describe('pending clips', () => {
  it('loads the first few of the clips waiting', async () => {
    installFetch(() => result(waiting(3)))
    expect(await loadPendingCards(settings(), 2)).toEqual([
      { id: 'c0', title: 'Post 0', url: 'https://x.com/a/status/0' },
      { id: 'c1', title: 'Post 1', url: 'https://x.com/a/status/1' },
    ])
  })

  it('shows how many are waiting on the toolbar icon, and nothing when none are', async () => {
    await saveSettings(settings())
    installFetch(() => result(waiting(3)))
    await refreshPendingBadge()
    expect(fake.badge.text).toBe('3')
    installFetch(() => result([]))
    await refreshPendingBadge()
    expect(fake.badge.text).toBe('')
  })

  it('leaves the badge as it was when unpaired or out of reach', async () => {
    fake.badge.text = '2'
    const calls = installFetch(() => result(waiting(5)))
    await refreshPendingBadge() // not paired: nothing is asked
    expect(calls).toEqual([])
    await saveSettings(settings())
    installFetch(() => new TypeError('Failed to fetch'))
    await refreshPendingBadge()
    expect(fake.badge.text).toBe('2')
  })
})
