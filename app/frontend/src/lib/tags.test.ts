import { describe, expect, it } from 'vitest'
import type { ProjectTag } from './api/contract.gen'
import { addTags, hasTag, removeTag, suggestTags, tagLook } from './tags'

const projectTags: ProjectTag[] = [
  { id: 't1', name: 'Bug', color: 'red', icon: 'bug' },
  { id: 't2', name: 'Idea', color: '' },
]

describe('tagLook', () => {
  it('takes colour and icon from the project tag of that name, whatever the case', () => {
    expect(tagLook('bug', projectTags, {})).toEqual({ name: 'bug', color: 'red', icon: 'bug' })
  })

  it('falls back to the colour the vault remembers for the name', () => {
    expect(tagLook('idea', projectTags, { Idea: 'blue' })).toEqual({ name: 'idea', color: 'blue', icon: undefined })
    expect(tagLook('new', projectTags, {})).toEqual({ name: 'new', color: undefined, icon: undefined })
  })
})

describe('changing a card\'s tags', () => {
  it('adds one, or several separated by commas, skipping those already there', () => {
    expect(addTags(['Bug'], ' urgent , bug,, later ')).toEqual(['Bug', 'urgent', 'later'])
    expect(addTags([], 'a, A')).toEqual(['a'])
  })

  it('returns the same list when nothing is new', () => {
    const tags = ['Bug']
    expect(addTags(tags, 'bug')).toBe(tags)
    expect(addTags(tags, '  ')).toBe(tags)
  })

  it('removes a tag whatever its case', () => {
    expect(removeTag(['Bug', 'Idea'], 'bug')).toEqual(['Idea'])
    expect(hasTag(['Bug'], 'BUG')).toBe(true)
  })
})

describe('suggestTags', () => {
  it('offers the project tags the card lacks, narrowed by what is typed', () => {
    expect(suggestTags(projectTags, ['bug'], '').map((tag) => tag.name)).toEqual(['Idea'])
    expect(suggestTags(projectTags, [], 'de').map((tag) => tag.name)).toEqual(['Idea'])
    expect(suggestTags(projectTags, [], 'zzz')).toEqual([])
  })
})
