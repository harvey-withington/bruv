import { describe, expect, it } from 'vitest'
import { takesType, toggleType } from './acceptedTypes'

const ALL = ['task', 'note', 'idea']

describe('takesType', () => {
  it('ticks every type when the category takes any', () => {
    expect(ALL.map((id) => takesType([], id))).toEqual([true, true, true])
  })

  it('ticks only the types taken otherwise', () => {
    expect(ALL.map((id) => takesType(['note'], id))).toEqual([false, true, false])
  })
})

describe('toggleType', () => {
  it('unticking one of any leaves the others', () => {
    expect(toggleType(ALL, [], 'note')).toEqual(['task', 'idea'])
  })

  it('ticking one keeps the order the types are listed in', () => {
    expect(toggleType(ALL, ['idea'], 'task')).toEqual(['task', 'idea'])
  })

  it('ticking the last unticked one goes back to any', () => {
    expect(toggleType(ALL, ['task', 'idea'], 'note')).toEqual([])
  })

  it('unticking the only one taken goes back to any', () => {
    expect(toggleType(ALL, ['note'], 'note')).toEqual([])
  })
})
