import { describe, expect, it, vi } from 'vitest'
import { CardLabels } from './cardLabels.svelte'

const settle = () => new Promise((resolve) => setTimeout(resolve))

describe('CardLabels', () => {
  it('reads a label once and then knows it', async () => {
    const load = vi.fn(async () => ({ title: 'Plan', context: 'Acme / Web / Site' }))
    const labels = new CardLabels(load)
    expect(labels.get('c1')).toBeUndefined()
    expect(labels.get('c1')).toBeUndefined()
    await settle()
    expect(labels.get('c1')).toEqual({ title: 'Plan', context: 'Acme / Web / Site' })
    expect(load).toHaveBeenCalledOnce()
  })

  it('leaves a card that cannot be read unknown, without asking again', async () => {
    const load = vi.fn(async () => Promise.reject(new Error('gone')))
    const labels = new CardLabels(load)
    labels.get('c1')
    await settle()
    expect(labels.get('c1')).toBeUndefined()
    expect(load).toHaveBeenCalledOnce()
  })

  it('follows a rename of a card it knows', async () => {
    const labels = new CardLabels(async () => ({ title: 'Plan', context: '' }))
    labels.retitle('c1', 'Ignored: not known yet')
    labels.get('c1')
    await settle()
    labels.retitle('c1', 'Plan B')
    expect(labels.get('c1')?.title).toBe('Plan B')
  })

  it('reads a forgotten card again', async () => {
    const load = vi.fn(async () => ({ title: 'Plan', context: '' }))
    const labels = new CardLabels(load)
    labels.get('c1')
    await settle()
    labels.forget('c1')
    expect(labels.get('c1')).toBeUndefined()
    labels.forget()
    labels.get('c1')
    expect(load).toHaveBeenCalledTimes(3)
  })
})
