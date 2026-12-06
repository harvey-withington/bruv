import { beforeEach, describe, expect, it } from 'vitest'
import { formatHash, parseHash, parseSettingsLink, route, takeSettingsLink } from './route.svelte'

describe('parseHash and formatHash', () => {
  const cases: [string, { project: string | null; card: string | null }][] = [
    ['#/', { project: null, card: null }],
    ['#/p/p1', { project: 'p1', card: null }],
    ['#/p/p1/c/c1', { project: 'p1', card: 'c1' }],
    ['#/c/c1', { project: null, card: 'c1' }],
  ]
  it.each(cases)('%s round-trips', (hash, place) => {
    expect(parseHash(hash)).toEqual(place)
    expect(formatHash(place)).toBe(hash)
  })

  it('reads an empty or unknown hash as nowhere', () => {
    expect(parseHash('')).toEqual({ project: null, card: null })
    expect(parseHash('#/settings/x')).toEqual({ project: null, card: null })
  })
})

describe('route', () => {
  beforeEach(() => route.replace({ project: null, card: null }))

  it('opens a card over the project and closes it again', () => {
    route.showProject('p1')
    route.openCard('c1')
    expect(location.hash).toBe('#/p/p1/c/c1')
    route.closeCard()
    expect(location.hash).toBe('#/p/p1')
    expect(route.card).toBeNull()
  })

  it('closes the card when the project changes', () => {
    route.showProject('p1')
    route.openCard('c1')
    route.showProject('p2')
    expect(route).toMatchObject({ project: 'p2', card: null })
  })

  it('follows the address when it changes underneath (Back, a pasted link)', () => {
    location.hash = '#/p/p9/c/c9'
    window.dispatchEvent(new HashChangeEvent('hashchange'))
    expect(route).toMatchObject({ project: 'p9', card: 'c9' })
  })
})

describe('settings links', () => {
  it('reads a tab, and the pairing view of Devices', () => {
    expect(parseSettingsLink('#/settings/devices/pair')).toEqual({ tab: 'devices', pair: true })
    expect(parseSettingsLink('#/settings/capture')).toEqual({ tab: 'capture', pair: false })
    expect(parseSettingsLink('#/settings/devices/')).toEqual({ tab: 'devices', pair: false })
  })

  it('reads anything else as no link', () => {
    for (const hash of ['', '#/', '#/p/p1', '#/settings', '#/settings/ai/pair', '#/pair/ABC123']) expect(parseSettingsLink(hash)).toBeNull()
  })

  it('takes the link out of the address as it is read', () => {
    history.replaceState(null, '', '/#/settings/devices/pair')
    expect(takeSettingsLink()).toEqual({ tab: 'devices', pair: true })
    expect(location.hash).toBe('')
    expect(takeSettingsLink()).toBeNull()
  })
})
