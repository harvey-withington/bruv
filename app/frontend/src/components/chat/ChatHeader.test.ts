import { render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { ModelRef } from '../../lib/api/contract.gen'
import { chatVault } from '../../lib/chat/fixtures'
import { chatPanel } from '../../lib/chat/panel.svelte'
import { ai } from '../../lib/llm/ai.svelte'
import ChatHeader from './ChatHeader.svelte'

async function setup(project: boolean, count = 0) {
  chatVault()
  await ai.ensure()
  const onmodel = vi.fn<(model: ModelRef) => void>()
  const onclose = vi.fn()
  render(ChatHeader, { project, count, model: '', locked: false, onmodel, onclose, closeLabel: 'Close the card' })
  return { onmodel, onclose }
}

beforeEach(() => {
  localStorage.clear()
  chatPanel.reset()
  ai.disconnect()
})

describe('ChatHeader', () => {
  it("titles a card's chat with how many messages it has, and closes the card", async () => {
    const { onclose } = await setup(false, 3)
    expect(screen.getByText('Chat (3)')).toBeInTheDocument()
    expect(screen.queryByRole('group', { name: 'Context' })).toBeNull()
    await userEvent.click(screen.getByRole('button', { name: 'Close the card' }))
    expect(onclose).toHaveBeenCalledTimes(1)
  })

  it("lets a project's chat choose how much of the board the AI is told", async () => {
    await setup(true)
    expect(screen.getByText('Project Chat')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'All' })).toHaveAttribute('aria-pressed', 'true')
    await userEvent.click(screen.getByRole('button', { name: 'None' }))
    expect(chatPanel.contextLevel).toBe('none')
  })

  it('names the model a chat follows when it has none of its own', async () => {
    const { onmodel } = await setup(false)
    const model = screen.getByRole('combobox', { name: /Model for this chat/ })
    expect(model).toHaveDisplayValue(/^Default · /)
    await userEvent.selectOptions(model, 'Opus')
    await waitFor(() => expect(onmodel).toHaveBeenCalledExactlyOnceWith('model:m-opus'))
  })
})
