import { describe, expect, it } from 'vitest'
import { checklist, text } from './fixtures'
import type { OfflineConflict } from './merge'
import type { OfflineCardSummary } from './records'
import { conflictLabel, conflictValueText, markTone, statusText } from './text'

const summary = (over: Partial<OfflineCardSummary> = {}): OfflineCardSummary => ({ cardId: 'c1', title: 'Post', status: 'synced', fetchedAt: Date.now(), syncedAt: null, conflicts: 0, syncError: null, categoryIds: [], bytes: 10, created: false, kept: [], skipped: [], ...over })

describe('statusText', () => {
  it('says where a card stands', () => {
    expect(statusText(summary(), false)).toBe('Synced just now')
    expect(statusText(summary({ status: 'pending' }), false)).toBe('Syncing changes made offline…')
    expect(statusText(summary({ status: 'pending' }), true)).toBe('Edited on this device')
    expect(statusText(summary({ status: 'pending', created: true }), true)).toBe('New — goes home on the next sync')
    expect(statusText(summary({ status: 'conflict' }), false)).toBe('Needs your choice')
    expect(statusText(summary({ status: 'error' }), false)).toBe('Sync failed')
  })

  it('is as loud as the card needs', () => {
    expect(markTone(summary())).toBe('quiet')
    expect(markTone(summary({ status: 'pending' }))).toBe('pending')
    expect(markTone(summary({ status: 'conflict' }))).toBe('attention')
    expect(markTone(summary({ status: 'error' }))).toBe('attention')
  })
})

describe('a conflict', () => {
  const conflict = (over: Partial<OfflineConflict>): OfflineConflict => ({ id: 'title', kind: 'title', mine: 'Mine', theirs: 'Theirs', ...over })

  it('is named for what it is about', () => {
    expect(conflictLabel(conflict({}))).toBe('Title')
    expect(conflictLabel(conflict({ kind: 'due_date' }))).toBe('Due date')
    expect(conflictLabel(conflict({ kind: 'block', label: 'Notes' }))).toBe('Field “Notes”')
    expect(conflictLabel(conflict({ kind: 'block', label: '' }))).toBe('Field “untitled”')
  })

  it('shows each side as text', () => {
    expect(conflictValueText(conflict({}), 'mine')).toBe('Mine')
    expect(conflictValueText(conflict({ kind: 'description', mine: '  ' }), 'mine')).toBe('(empty)')
    expect(conflictValueText(conflict({ kind: 'due_date', theirs: '2026-11-01T00:00:00Z' }), 'theirs')).toBe('2026-11-01')
    expect(conflictValueText(conflict({ kind: 'due_date', mine: null }), 'mine')).toBe('(empty)')
    expect(conflictValueText(conflict({ kind: 'block', mine: null }), 'mine')).toBe('(deleted)')
    expect(conflictValueText(conflict({ kind: 'block', mine: text('n', 'my notes') }), 'mine')).toBe('my notes')
    expect(conflictValueText(conflict({ kind: 'block', mine: checklist('cl', [['i1', 'pack', true], ['i2', 'book', false]]) }), 'mine')).toBe('☑ pack\n☐ book')
    expect(conflictValueText(conflict({ kind: 'block', mine: { id: 'l', type: 'list', label: 'l', value: ['one', 'two'] } }), 'mine')).toBe('• one\n• two')
  })
})
