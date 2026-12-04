import { beforeEach, describe, expect, it } from 'vitest'
import type { CardSummary } from './api/contract.gen'
import { boardFilter, FILTER_FIELDS, matchesCard, type FilterField } from './boardFilter.svelte'

const card = (patch: Partial<CardSummary> = {}): CardSummary => ({ id: 'c1', type: 'task', title: 'Plan the party', tags: ['fun'], project_tag_ids: ['t1'], due_date: null, has_description: false, checklist_done: 0, checklist_total: 0, attachment_count: 0, updated_at: '', ...patch })
const context = { cardTypes: [{ id: 'task', label: 'To-do', color: '', description: '', builtin: true }], tags: [{ id: 't1', name: 'Urgent', color: '' }] }
const all = new Set<FilterField>(FILTER_FIELDS)
const only = (...fields: FilterField[]) => new Set(fields)

describe('matchesCard', () => {
  it('matches everything when nothing is typed', () => {
    expect(matchesCard(card(), '  ', only(), context)).toBe(true)
  })

  it('finds the words in the title, the type or the tags, whatever the case', () => {
    expect(matchesCard(card(), 'PARTY', all, context)).toBe(true)
    expect(matchesCard(card(), 'to-do', all, context)).toBe(true)
    expect(matchesCard(card(), 'task', all, context)).toBe(true)
    expect(matchesCard(card(), 'fun', all, context)).toBe(true)
    expect(matchesCard(card(), 'urg', all, context)).toBe(true)
    expect(matchesCard(card(), 'budget', all, context)).toBe(false)
  })

  it('looks only in the fields switched on', () => {
    expect(matchesCard(card(), 'party', only('type', 'tags'), context)).toBe(false)
    expect(matchesCard(card(), 'to-do', only('title', 'tags'), context)).toBe(false)
    expect(matchesCard(card(), 'urgent', only('title', 'type'), context)).toBe(false)
    expect(matchesCard(card(), 'urgent', only('tags'), context)).toBe(true)
  })
})

describe('boardFilter', () => {
  beforeEach(() => boardFilter.reset())

  it('starts with every field on and nothing typed', () => {
    expect(boardFilter.active).toBe(false)
    expect([...boardFilter.fields]).toEqual([...FILTER_FIELDS])
  })

  it('switches a field off and on', () => {
    boardFilter.query = 'party'
    boardFilter.toggle('title')
    expect(boardFilter.matches(card(), context)).toBe(false)
    boardFilter.toggle('title')
    expect(boardFilter.matches(card(), context)).toBe(true)
  })

  it('clears the words and keeps the fields', () => {
    boardFilter.query = 'x'
    boardFilter.toggle('tags')
    boardFilter.clear()
    expect(boardFilter.active).toBe(false)
    expect(boardFilter.fields.has('tags')).toBe(false)
  })
})
