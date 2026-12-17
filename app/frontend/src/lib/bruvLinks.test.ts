import { describe, expect, it, vi } from 'vitest'
import { followBruv } from './bruvLinks'
import { route } from './route.svelte'

describe('a bruv: link', () => {
  it('opens a card or shows a project, and names nothing else', () => {
    const openCard = vi.spyOn(route, 'openCard').mockImplementation(() => {})
    const showProject = vi.spyOn(route, 'showProject').mockImplementation(() => {})
    expect(followBruv('card:c1')).toBe(true)
    expect(openCard).toHaveBeenCalledWith('c1')
    expect(followBruv('project:p1')).toBe(true)
    expect(showProject).toHaveBeenCalledWith('p1')
    expect(followBruv('card:')).toBe(false)
    expect(followBruv('nothing')).toBe(false)
  })
})
