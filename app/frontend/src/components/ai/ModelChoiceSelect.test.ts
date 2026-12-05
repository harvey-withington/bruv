import { render, screen, within } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { claude, local, routing } from '../../lib/llm/fixtures'
import ModelChoiceSelect from './ModelChoiceSelect.svelte'

const providers = [claude, local]
const options = () => screen.getAllByRole('option').map((option) => option.textContent)

describe('ModelChoiceSelect', () => {
  it('offers the models that are on under their providers, then the routers', () => {
    render(ModelChoiceSelect, { value: 'model:m-opus', routing: routing(), providers, label: 'Default', inheritLabel: 'First available model', onchange: vi.fn() })
    expect(screen.getByLabelText('Default')).toHaveValue('model:m-opus')
    expect(options()).toEqual(['First available model', 'Opus', 'llama3.1', 'Auto · Everyday'])
    expect(within(screen.getByRole('group', { name: 'Work Claude' })).getByRole('option', { name: 'Opus' })).toBeInTheDocument()
    expect(screen.getByRole('group', { name: 'Routers' })).toBeInTheDocument()
  })

  it('offers tiers and no routers for a router target', () => {
    render(ModelChoiceSelect, { value: 'tier:fast', routing: routing(), providers, label: 'Use', tiers: true, routers: false, onchange: vi.fn() })
    expect(options()).toEqual(['Opus', 'llama3.1', 'Fast tier', 'Balanced tier', 'Powerful tier'])
  })

  it('keeps showing a choice that is off or gone, and asks for one where there is none', () => {
    const off = render(ModelChoiceSelect, { value: 'model:m-haiku', routing: routing(), providers, label: 'Use', onchange: vi.fn() })
    expect(screen.getByRole('option', { name: 'claude-haiku-5 (disabled)' })).toBeInTheDocument()
    off.unmount()
    const gone = render(ModelChoiceSelect, { value: 'router:gone', routing: routing(), providers, label: 'Use', onchange: vi.fn() })
    expect(screen.getByLabelText('Use')).toHaveDisplayValue('Missing (deleted)')
    gone.unmount()
    render(ModelChoiceSelect, { value: '', routing: routing(), providers, label: 'Use', onchange: vi.fn() })
    expect(screen.getByRole('option', { name: 'Choose…' })).toBeDisabled()
  })

  it('reports the choice as a ref', async () => {
    const onchange = vi.fn()
    render(ModelChoiceSelect, { value: 'model:m-opus', routing: routing(), providers, label: 'Default', inheritLabel: 'First available model', onchange })
    await userEvent.selectOptions(screen.getByLabelText('Default'), 'Auto · Everyday')
    expect(onchange).toHaveBeenCalledWith('router:r-auto')
    await userEvent.selectOptions(screen.getByLabelText('Default'), 'First available model')
    expect(onchange).toHaveBeenLastCalledWith('')
  })
})
