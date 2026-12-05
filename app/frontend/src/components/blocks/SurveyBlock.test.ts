import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { block } from './fixtures'
import SurveyBlock from './SurveyBlock.svelte'

const survey = () => [
  { id: 'sq-1', prompt: 'How was it?', type: 'text', answer: 'Fine' },
  { id: 'sq-2', prompt: 'Lunch?', type: 'choice', options: ['Soup', 'Salad'] },
]

function setup(value: unknown = survey()) {
  const onchange = vi.fn()
  const view = render(SurveyBlock, { block: block('survey', value), onchange })
  return { onchange, view }
}

describe('SurveyBlock', () => {
  it('says so when there are no questions', () => {
    setup([])
    expect(screen.getByText('No questions yet. Add one below.')).toBeInTheDocument()
  })

  it('shows each question with its answer, dragged by itself', () => {
    const { view } = setup()
    expect(screen.getAllByLabelText('Question').map((field) => (field as HTMLInputElement).value)).toEqual(['How was it?', 'Lunch?'])
    expect(screen.getByLabelText('Answer')).toHaveValue('Fine')
    const rows = [...view.container.querySelectorAll('li[data-drag-kind="question"]')]
    expect(rows.map((row) => row.getAttribute('data-drag-id'))).toEqual(['sq-1', 'sq-2'])
    expect(rows.every((row) => row.getAttribute('data-drag-kind') === 'question' && row.querySelector('.grip') === null)).toBe(true)
  })

  it('adds a text question with nothing asked yet', async () => {
    const { onchange } = setup()
    await userEvent.click(screen.getByRole('button', { name: 'Add question' }))
    const added = onchange.mock.lastCall![0].value[2]
    expect(added).toMatchObject({ prompt: '', type: 'text' })
    expect(added.id).toMatch(/^sq-[0-9a-f]{8}$/)
  })

  it('saves a change to one question with the others as they were', async () => {
    const { onchange } = setup()
    await userEvent.click(screen.getByRole('radio', { name: 'Salad' }))
    expect(onchange).toHaveBeenCalledExactlyOnceWith({ value: [survey()[0], { ...survey()[1], answer: 'Salad' }] })
  })

  it('removes a question without asking', async () => {
    const { onchange } = setup()
    await userEvent.click(screen.getAllByRole('button', { name: 'Remove question' })[0]!)
    expect(onchange.mock.lastCall![0].value.map((question: { id: string }) => question.id)).toEqual(['sq-2'])
  })
})
