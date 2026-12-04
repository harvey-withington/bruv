import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { DiscoveredModel } from '../../lib/api/contract.gen'
import ModelDiscovery from './ModelDiscovery.svelte'

const offered: DiscoveredModel[] = [
  { id: 'claude-opus-5', label: 'Claude Opus 5', tier: 'powerful' },
  { id: 'claude-sonnet-5', tier: 'balanced' },
  { id: 'claude-haiku-5', tier: 'fast' },
]

function setup(load: () => Promise<DiscoveredModel[]>, existing: string[] = []) {
  const onadd = vi.fn<(models: DiscoveredModel[]) => void>()
  const onclose = vi.fn()
  render(ModelDiscovery, { load, existing, onadd, onclose })
  return { onadd, onclose }
}

describe('ModelDiscovery', () => {
  it('lists what the provider offers, which says the connection works, and adds the ticked ones', async () => {
    const { onadd } = setup(async () => offered, ['claude-opus-5'])
    expect(screen.getByRole('status')).toHaveTextContent('Asking the provider for its models…')
    expect(await screen.findByText('Connected. The provider offers 3 models: tick the ones to add.')).toBeInTheDocument()
    expect(screen.getByText('Claude Opus 5')).toBeInTheDocument()
    expect(screen.getByRole('checkbox', { name: /claude-opus-5/ })).toBeDisabled()
    expect(screen.getByRole('checkbox', { name: /claude-opus-5/ })).toBeChecked()
    expect(screen.getByRole('button', { name: 'Add (0)' })).toBeDisabled()

    await userEvent.click(screen.getByRole('checkbox', { name: /claude-haiku-5/ }))
    await userEvent.click(screen.getByRole('button', { name: 'Add (1)' }))
    expect(onadd).toHaveBeenCalledWith([{ id: 'claude-haiku-5', tier: 'fast' }])
  })

  it('says why the provider could not be asked, and asks again on Try again', async () => {
    const load = vi.fn<() => Promise<DiscoveredModel[]>>().mockRejectedValueOnce(new Error('the key was refused')).mockResolvedValue(offered)
    const { onclose } = setup(load)
    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't list the provider's models: the key was refused")
    await userEvent.click(screen.getByRole('button', { name: 'Try again' }))
    expect(await screen.findByText('claude-sonnet-5')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Cancel' }))
    expect(onclose).toHaveBeenCalled()
  })

  it('says so when the provider lists nothing', async () => {
    setup(async () => [])
    expect(await screen.findByText('Connected, but the provider listed no models. Add one by name.')).toBeInTheDocument()
  })

  it('filters a long list by name, keeping what was ticked', async () => {
    const many = Array.from({ length: 9 }, (_, n): DiscoveredModel => ({ id: `model-${n}`, tier: 'balanced' }))
    const { onadd } = setup(async () => [...many, { id: 'special', label: 'The Odd One', tier: 'fast' }])
    await userEvent.click(await screen.findByRole('checkbox', { name: /model-3/ }))
    await userEvent.type(screen.getByLabelText('Filter models…'), 'odd')
    expect(screen.getAllByRole('checkbox')).toHaveLength(1)
    await userEvent.click(screen.getByRole('checkbox', { name: /special/ }))
    await userEvent.click(screen.getByRole('button', { name: 'Add (2)' }))
    expect(onadd.mock.calls[0]![0].map((model) => model.id)).toEqual(['model-3', 'special'])
    await userEvent.clear(screen.getByLabelText('Filter models…'))
    await userEvent.type(screen.getByLabelText('Filter models…'), 'zzz')
    expect(screen.getByText('No model matches the filter.')).toBeInTheDocument()
  })
})
