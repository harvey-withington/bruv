import { fireEvent, render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { SurveyQuestion as Question } from '../../lib/blocks/values'
import SurveyQuestion from './SurveyQuestion.svelte'

const lunch = (patch: Partial<Question> = {}): Question => ({ id: 'sq-1', prompt: 'Lunch?', type: 'choice', options: ['Soup', 'Salad'], ...patch })

function setup(question: Question) {
  const onchange = vi.fn()
  const onremove = vi.fn()
  render(SurveyQuestion, { question, onchange, onremove })
  return { onchange, onremove }
}

describe('SurveyQuestion', () => {
  it('edits what it asks', async () => {
    const { onchange } = setup({ id: 'sq-1', prompt: '', type: 'text' })
    await userEvent.type(screen.getByLabelText('Question'), 'How was it?{Enter}')
    expect(onchange).toHaveBeenCalledExactlyOnceWith({ id: 'sq-1', prompt: 'How was it?', type: 'text' })
  })

  it('takes a text answer when the field is left', async () => {
    const { onchange } = setup({ id: 'sq-1', prompt: 'How was it?', type: 'text' })
    await userEvent.type(screen.getByLabelText('Answer'), 'Fine')
    expect(onchange).not.toHaveBeenCalled()
    await userEvent.tab()
    expect(onchange.mock.lastCall![0].answer).toBe('Fine')
  })

  it('keeps Escape while typing to itself', async () => {
    const { onchange } = setup({ id: 'sq-1', prompt: 'How was it?', type: 'text', answer: 'Fine' })
    const field = screen.getByLabelText('Answer')
    await userEvent.type(field, ' thanks')
    expect(await fireEvent.keyDown(field, { key: 'Escape' })).toBe(false)
    expect(field).toHaveValue('Fine')
    expect(onchange).not.toHaveBeenCalled()
  })

  it('changes kind, dropping the answer', async () => {
    const { onchange } = setup({ id: 'sq-1', prompt: 'How was it?', type: 'text', answer: 'Fine' })
    expect(screen.getAllByRole('option').map((option) => option.textContent)).toEqual(['Text', 'Rating', 'Choice'])
    await userEvent.selectOptions(screen.getByLabelText('Kind of answer'), 'rating')
    expect(onchange).toHaveBeenCalledExactlyOnceWith({ id: 'sq-1', prompt: 'How was it?', type: 'rating', max: 5 })
  })

  it('takes a rating in stars, and clears it on a press of the rating it has', async () => {
    const { onchange } = setup({ id: 'sq-1', prompt: 'How was it?', type: 'rating', max: 5, answer: 3 })
    await userEvent.click(screen.getByRole('button', { name: 'Rate 4 of 5' }))
    expect(onchange.mock.lastCall![0].answer).toBe(4)
    await userEvent.click(screen.getByRole('button', { name: 'Rate 3 of 5' }))
    expect('answer' in onchange.mock.lastCall![0]).toBe(false)
  })

  it('takes one choice, or several when allowed', async () => {
    const { onchange } = setup(lunch({ answer: 'Soup' }))
    expect(screen.getByRole('radio', { name: 'Soup' })).toBeChecked()
    await userEvent.click(screen.getByRole('radio', { name: 'Salad' }))
    expect(onchange.mock.lastCall![0].answer).toBe('Salad')
    await userEvent.click(screen.getByRole('checkbox', { name: 'Allow multiple' }))
    expect(onchange.mock.lastCall![0]).toEqual(lunch({ multi: true }))
  })

  it('ticks several options of a multiple choice', async () => {
    const { onchange } = setup(lunch({ multi: true, answer: ['Salad'] }))
    await userEvent.click(screen.getByRole('checkbox', { name: 'Soup' }))
    expect(onchange.mock.lastCall![0].answer).toEqual(['Salad', 'Soup'])
  })

  it('renames an option, carrying the answer over', async () => {
    const { onchange } = setup(lunch({ answer: 'Soup' }))
    const [soup] = screen.getAllByLabelText('Option')
    await userEvent.clear(soup!)
    await userEvent.type(soup!, 'Stew{Enter}')
    expect(onchange).toHaveBeenCalledExactlyOnceWith(lunch({ options: ['Stew', 'Salad'], answer: 'Stew' }))
  })

  it('adds and removes options, the remove button saying what it removes', async () => {
    const { onchange, onremove } = setup(lunch())
    await userEvent.click(screen.getByRole('button', { name: 'Add option' }))
    expect(onchange.mock.lastCall![0].options).toEqual(['Soup', 'Salad', 'Option 3'])
    await userEvent.click(screen.getAllByRole('button', { name: 'Remove option' })[0]!)
    expect(onchange.mock.lastCall![0].options).toEqual(['Salad'])
    await userEvent.click(screen.getByRole('button', { name: 'Remove question' }))
    expect(onremove).toHaveBeenCalledTimes(1)
  })
})
