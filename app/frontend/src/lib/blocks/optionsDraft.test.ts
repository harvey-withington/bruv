import { describe, expect, it } from 'vitest'
import type { Block } from '../api/contract.gen'
import { DROP_END } from '../reorder'
import { OptionsDraft } from './optionsDraft.svelte'

const block = (type: string, meta: Record<string, unknown>): Block => ({ id: 'b1', type, label: 'Size', value: '', meta })
const texts = (draft: OptionsDraft) => draft.options.map((option) => option.text)

describe('OptionsDraft', () => {
  it('starts from the block, each option with an id of its own', () => {
    const draft = new OptionsDraft(block('select', { options: ['S', 'M', 'M'], multi: true }))
    expect(texts(draft)).toEqual(['S', 'M'])
    expect(new Set(draft.options.map((option) => option.id)).size).toBe(2)
    expect(draft.multi).toBe(true)
    expect(draft.dropdown).toBe(true)
  })

  it('adds an option, ignoring a blank or a duplicate', () => {
    const draft = new OptionsDraft(block('select', { options: ['S'] }))
    expect(draft.add(' M ')).toBe(true)
    expect(draft.add('M')).toBe(false)
    expect(draft.add('   ')).toBe(false)
    expect(texts(draft)).toEqual(['S', 'M'])
  })

  it('renames an option, keeping the old name when the new one is blank or taken', () => {
    const draft = new OptionsDraft(block('select', { options: ['S', 'M'] }))
    const [small] = draft.options
    expect(draft.rename(small!.id, 'Small')).toBe(true)
    expect(draft.rename(small!.id, 'M')).toBe(false)
    expect(draft.rename(small!.id, '')).toBe(false)
    expect(texts(draft)).toEqual(['Small', 'M'])
    expect(draft.options[0]!.id).toBe(small!.id)
  })

  it('removes and moves options by id', () => {
    const draft = new OptionsDraft(block('radio', { options: ['S', 'M', 'L'] }))
    const [small, medium] = draft.options
    draft.move(small!.id, DROP_END)
    expect(texts(draft)).toEqual(['M', 'L', 'S'])
    draft.remove(medium!.id)
    expect(texts(draft)).toEqual(['L', 'S'])
  })

  it('saves the options with multi for a select', () => {
    const draft = new OptionsDraft(block('select', { options: ['S'] }))
    draft.multi = true
    expect(draft.change()).toEqual({ meta: { options: ['S'], multi: true } })
  })

  it('saves the options with the layout for a radio or checkbox group', () => {
    const draft = new OptionsDraft(block('checkbox_group', { options: ['S'], orientation: 'horizontal' }))
    expect(draft.orientation).toBe('horizontal')
    draft.orientation = 'vertical'
    expect(draft.change()).toEqual({ meta: { options: ['S'], orientation: 'vertical' } })
  })
})
