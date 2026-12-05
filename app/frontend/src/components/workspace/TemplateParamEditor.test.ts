import { fireEvent, render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { ParamDraft } from '../../lib/workspace/templates.svelte'
import TemplateParamEditor from './TemplateParamEditor.svelte'

const draft = (patch: Partial<ParamDraft> = {}): ParamDraft => ({ id: 'par-1', name: 'title', prompt: 'Screenplay title?', placeholder: '', defaultValue: '', match: '', inNames: true, inFiles: false, ...patch })

function setup(param = draft()) {
  const onchange = vi.fn()
  const onremove = vi.fn()
  render(TemplateParamEditor, { param, onchange, onremove })
  return { onchange, onremove }
}

describe('TemplateParamEditor', () => {
  it('shows what the template asks and where the answer goes', () => {
    setup()
    expect(screen.getByLabelText('Name')).toHaveValue('title')
    expect(screen.getByLabelText('Prompt')).toHaveValue('Screenplay title?')
    // Left empty, the pattern is the name in braces.
    expect(screen.getByLabelText('Match (regex)')).toHaveAttribute('placeholder', '\\{title\\}')
    expect(screen.getByRole('checkbox', { name: 'File names' })).toBeChecked()
    expect(screen.getByRole('checkbox', { name: 'File contents' })).not.toBeChecked()
  })

  it('reports each change as it is made', async () => {
    const { onchange } = setup()
    await fireEvent.input(screen.getByLabelText('Default value'), { target: { value: 'Untitled' } })
    await fireEvent.input(screen.getByLabelText('Match (regex)'), { target: { value: 'TITLE' } })
    await userEvent.click(screen.getByRole('checkbox', { name: 'File contents' }))
    expect(onchange.mock.calls).toEqual([[{ defaultValue: 'Untitled' }], [{ match: 'TITLE' }], [{ inFiles: true }]])
  })

  it('is removed by its name, or as the unnamed one', async () => {
    const { onremove } = setup(draft({ name: '' }))
    await userEvent.click(screen.getByRole('button', { name: 'Remove the unnamed parameter' }))
    expect(onremove).toHaveBeenCalledTimes(1)
  })
})
