import { fireEvent, render, screen } from '@testing-library/svelte'
import { describe, expect, it, vi } from 'vitest'
import type { FolderTemplateParam, FolderTemplatePreview } from '../../lib/api/contract.gen'
import { TemplateFill, type TemplateReader } from '../../lib/workspace/templates.svelte'
import TemplateForm from './TemplateForm.svelte'

const param = (name: string, patch: Partial<FolderTemplateParam> = {}): FolderTemplateParam => ({ name, type: 'text', prompt: `${name}?`, replace_in_file_names: true, replace_in_files: true, ...patch })
const made = (title: string): FolderTemplatePreview => ({ entries: [{ source_path: '{title}', output_path: title || '{title}', is_dir: true, processed: true }, { source_path: '{title}/script.fountain', output_path: `${title}/script.fountain`, is_dir: false, processed: true }], warnings: [] })

async function setup(reader: Partial<TemplateReader> = {}, cardTitle = '') {
  const templatePreview = vi.fn(async (_ref: string, values: Record<string, string>) => made(values.title ?? ''))
  const fill = new TemplateFill({ templateParams: async () => [param('title', { placeholder: 'e.g. Brick and Steel' }), param('hidden', { prompt: null })], templatePreview, ...reader }, 'tpl-1', cardTitle, 0)
  await fill.load()
  render(TemplateForm, { fill })
  return { fill, templatePreview }
}

describe('TemplateForm', () => {
  it('asks what the template asks, and shows what it would make', async () => {
    await setup({}, 'Brick')
    const title = screen.getByLabelText('title?')
    expect(title).toHaveValue('Brick')
    expect(title).toHaveAttribute('placeholder', 'e.g. Brick and Steel')
    expect(screen.queryByLabelText('hidden?')).toBeNull()
    const preview = screen.getByRole('region', { name: 'What it makes' })
    expect([...preview.querySelectorAll('li')].map((item) => item.textContent?.trim())).toEqual(['Brick', 'Brick/script.fountain'])
  })

  it('follows the answers with the preview', async () => {
    const { fill, templatePreview } = await setup()
    await fireEvent.input(screen.getByLabelText('title?'), { target: { value: 'Steel' } })
    expect(fill.values).toEqual({ title: 'Steel' })
    expect(await screen.findByText('Steel/script.fountain')).toBeInTheDocument()
    expect(templatePreview).toHaveBeenLastCalledWith('tpl-1', { title: 'Steel' })
  })

  it('says so when the template asks for nothing or makes nothing', async () => {
    await setup({ templateParams: async () => [], templatePreview: async () => ({ entries: [], warnings: ['The template has no files.'] }) })
    expect(screen.getByText('This template asks for nothing.')).toBeInTheDocument()
    expect(screen.getByText('The template would make nothing.')).toBeInTheDocument()
    expect(screen.getByText('The template has no files.')).toBeInTheDocument()
  })

  it('says why the template or its preview could not be read', async () => {
    await setup({ templatePreview: async () => Promise.reject(new Error('bad pattern')) })
    expect(screen.getByRole('alert')).toHaveTextContent("Couldn't preview the template: bad pattern")
  })

  it('says why the template could not be read at all', async () => {
    await setup({ templateParams: async () => Promise.reject(new Error('gone')) })
    expect(screen.getByRole('alert')).toHaveTextContent("Couldn't read the template: gone")
  })
})
