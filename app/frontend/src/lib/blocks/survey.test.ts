import { describe, expect, it } from 'vitest'
import { addOption, answer, choose, newQuestion, removeOption, renameOption, retype, setMulti } from './survey'
import type { SurveyQuestion } from './values'

const choice = (patch: Partial<SurveyQuestion> = {}): SurveyQuestion => ({ id: 'sq-1', prompt: 'Lunch?', type: 'choice', options: ['Soup', 'Salad'], ...patch })

describe('survey questions', () => {
  it('start as a text question with no prompt', () => {
    const question = newQuestion()
    expect(question).toMatchObject({ prompt: '', type: 'text' })
    expect(question.id).toMatch(/^sq-[0-9a-f]{8}$/)
  })

  it('lose their answer when the kind changes', () => {
    const rating = retype({ id: 'sq-1', prompt: 'How was it?', type: 'text', answer: 'Fine' }, 'rating')
    expect(rating).toEqual({ id: 'sq-1', prompt: 'How was it?', type: 'rating', max: 5 })
  })

  it('get two options on becoming a choice, or keep the ones they had', () => {
    expect(retype({ id: 'sq-1', prompt: '', type: 'text' }, 'choice').options).toEqual(['Option 1', 'Option 2'])
    expect(retype(choice({ type: 'text' }), 'choice').options).toEqual(['Soup', 'Salad'])
  })

  it('are left alone by a change that changes nothing', () => {
    const question = choice()
    expect(retype(question, 'choice')).toBe(question)
    expect(setMulti(question, false)).toBe(question)
    expect(renameOption(question, 'Soup', 'Salad')).toBe(question)
    expect(renameOption(question, 'Soup', '  ')).toBe(question)
  })

  it('lose their answer when multiple is turned on or off', () => {
    expect(setMulti(choice({ answer: 'Soup' }), true)).toEqual(choice({ multi: true }))
  })

  it('take one option, or several in the order picked', () => {
    expect(choose(choice({ answer: 'Soup' }), 'Salad').answer).toBe('Salad')
    const both = choose(choose(choice({ multi: true }), 'Salad'), 'Soup')
    expect(both.answer).toEqual(['Salad', 'Soup'])
    expect(choose(both, 'Salad').answer).toEqual(['Soup'])
    expect('answer' in choose(choose(choice({ multi: true }), 'Soup'), 'Soup')).toBe(false)
  })

  it('are unanswered once the answer is emptied', () => {
    expect('answer' in answer({ id: 'sq-1', prompt: '', type: 'text', answer: 'Fine' }, '')).toBe(false)
    expect('answer' in answer({ id: 'sq-1', prompt: '', type: 'rating', answer: 3 }, 0)).toBe(false)
  })

  it('name a new option by the next free number', () => {
    expect(addOption(choice()).options).toEqual(['Soup', 'Salad', 'Option 3'])
    expect(addOption(choice({ options: ['Option 2'] })).options).toEqual(['Option 2', 'Option 3'])
  })

  it('carry the answer over when an option is renamed', () => {
    expect(renameOption(choice({ answer: 'Soup' }), 'Soup', 'Stew')).toMatchObject({ options: ['Stew', 'Salad'], answer: 'Stew' })
    expect(renameOption(choice({ multi: true, answer: ['Salad', 'Soup'] }), 'Soup', 'Stew').answer).toEqual(['Salad', 'Stew'])
  })

  it('drop the answer that picked a removed option', () => {
    const single = removeOption(choice({ answer: 'Soup' }), 'Soup')
    expect(single.options).toEqual(['Salad'])
    expect('answer' in single).toBe(false)
    expect(removeOption(choice({ multi: true, answer: ['Salad', 'Soup'] }), 'Soup').answer).toEqual(['Salad'])
    expect(removeOption(choice({ answer: 'Salad' }), 'Soup').answer).toBe('Salad')
  })
})
