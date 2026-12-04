import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import NodeEditor from './NodeEditor.svelte'

function setup(description = '') {
  const oncommit = vi.fn()
  const oncancel = vi.fn()
  render(NodeEditor, { name: 'Good Egg', description, oncommit, oncancel })
  return { oncommit, oncancel, name: screen.getByLabelText('Name'), about: screen.getByLabelText('Description') }
}

describe('NodeEditor', () => {
  it('starts in the name, selected, and commits both fields on Enter in either', async () => {
    const { oncommit, about } = setup()
    await userEvent.keyboard('Better Egg')
    await userEvent.click(about)
    expect(oncommit).not.toHaveBeenCalled()
    await userEvent.keyboard('Our apps{Enter}')
    expect(oncommit).toHaveBeenCalledWith({ name: 'Better Egg', description: 'Our apps' })
  })

  it('hands over only what changed, which may be nothing', async () => {
    const { oncommit, oncancel } = setup('Our apps')
    await userEvent.keyboard('{End}{Enter}')
    expect(oncommit).toHaveBeenCalledWith({})
    expect(oncancel).not.toHaveBeenCalled()
  })

  it('takes Shift+Enter in the description as a new line', async () => {
    const { oncommit, about } = setup()
    await userEvent.click(about)
    await userEvent.keyboard('One{Shift>}{Enter}{/Shift}Two{Enter}')
    expect(oncommit).toHaveBeenCalledWith({ description: 'One\nTwo' })
  })

  it('cancels on Escape, and when the name is emptied', async () => {
    const first = setup()
    await userEvent.keyboard('Changed{Escape}')
    expect(first.oncancel).toHaveBeenCalled()
    expect(first.oncommit).not.toHaveBeenCalled()
  })

  it('treats an emptied name as a cancel', async () => {
    const { oncommit, oncancel } = setup()
    await userEvent.keyboard('{Backspace}{Enter}')
    expect(oncancel).toHaveBeenCalled()
    expect(oncommit).not.toHaveBeenCalled()
  })

  it('commits when the focus leaves both fields', async () => {
    const { oncommit } = setup()
    await userEvent.keyboard('Better Egg')
    await userEvent.tab()
    expect(oncommit).not.toHaveBeenCalled()
    await userEvent.tab()
    expect(oncommit).toHaveBeenCalledWith({ name: 'Better Egg' })
  })
})
