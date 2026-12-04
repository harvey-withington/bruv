import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { FolderTemplate, FolderTemplateParam } from '../api/contract.gen'
import { DROP_END } from '../reorder'
import { isVaultTemplate, PREVIEW_DELAY_MS, scopeLabel, startingValues, TemplateDraft, TemplateFill, visibleParams } from './templates.svelte'

const param = (name: string, patch: Partial<FolderTemplateParam> = {}): FolderTemplateParam => ({ name, type: 'text', prompt: `${name}?`, replace_in_file_names: true, replace_in_files: true, ...patch })
const template = (scope: string, brandId?: string): FolderTemplate => ({ id: `t-${scope}`, name: 'Screenplay', description: '', default_target_path: '', parameters: [], scope, brand_id: brandId })

describe('folder templates', () => {
  it('asks only for parameters with a name and a prompt', () => {
    const params = [param('title'), param('year', { prompt: null }), param('', { match: 'x' })]
    expect(visibleParams(params).map((each) => each.name)).toEqual(['title'])
  })

  it('starts a form with each default, and a card title where a title or name is asked for', () => {
    const params = [param('title'), param('author', { default_value: 'Me' }), param('projectName'), param('hidden', { prompt: '' })]
    expect(startingValues(params)).toEqual({ title: '', author: 'Me', projectName: '' })
    expect(startingValues(params, 'Brick and Steel')).toEqual({ title: 'Brick and Steel', author: 'Me', projectName: 'Brick and Steel' })
  })

  it('says who a template is for', () => {
    const brands = (id: string) => (id === 'b1' ? 'Good Egg' : undefined)
    expect(scopeLabel(template('global'), brands)).toBe('Every brand')
    expect(scopeLabel(template('brand', 'b1'), brands)).toBe('Good Egg')
    expect(scopeLabel(template('brand', 'gone'), brands)).toBe('One brand')
    expect(scopeLabel(template('workspace'), brands)).toBe('This workspace')
    expect([isVaultTemplate(template('global')), isVaultTemplate(template('workspace'))]).toEqual([true, false])
  })
})

describe('TemplateDraft', () => {
  const descriptor = { name: 'Screenplay', description: 'A film', default_target_path: 'Scripts', parameters: [param('title', { placeholder: 'e.g. Brick' }), param('author', { replace_in_file_names: false })] }

  it('writes back what it read when nothing was changed', () => {
    expect(new TemplateDraft(descriptor).descriptor()).toEqual({
      ...descriptor,
      parameters: [
        { name: 'title', type: 'text', prompt: 'title?', placeholder: 'e.g. Brick', default_value: null, match: null, replace_in_file_names: true, replace_in_files: true },
        { name: 'author', type: 'text', prompt: 'author?', placeholder: null, default_value: null, match: null, replace_in_file_names: false, replace_in_files: true },
      ],
    })
  })

  it('adds, changes, moves and removes parameters by id', () => {
    const draft = new TemplateDraft(descriptor)
    const added = draft.add()
    draft.change(added, { name: 'year', prompt: 'Which year?' })
    draft.move(draft.params[0]!.id, DROP_END)
    draft.remove(draft.params[0]!.id)
    expect(draft.descriptor().parameters.map((each) => [each.name, each.prompt, each.replace_in_files])).toEqual([
      ['year', 'Which year?', true],
      ['title', 'title?', true],
    ])
  })

  it('needs a name', () => {
    const draft = new TemplateDraft(descriptor)
    expect(draft.valid).toBe(true)
    draft.name = '  '
    expect(draft.valid).toBe(false)
  })
})

describe('TemplateFill', () => {
  beforeEach(() => vi.useFakeTimers())
  afterEach(() => vi.useRealTimers())

  const preview = (title: string) => ({ entries: [{ source_path: '{title}', output_path: title || '{title}', is_dir: true, processed: true }], warnings: [] })
  function reader() {
    return {
      templateParams: vi.fn(async () => [param('title'), param('hidden', { prompt: null })]),
      templatePreview: vi.fn(async (_ref: string, values: Record<string, string>) => preview(values.title ?? '')),
    }
  }

  it('asks what the template asks, starts from a card title, and previews at once', async () => {
    const source = reader()
    const fill = new TemplateFill(source, 'templates/screenplay', 'Brick')
    await fill.load()
    expect([fill.loadState, fill.params.map((each) => each.name), fill.values]).toEqual(['ready', ['title'], { title: 'Brick' }])
    expect(source.templatePreview).toHaveBeenCalledExactlyOnceWith('templates/screenplay', { title: 'Brick' })
    expect(fill.preview?.entries[0]?.output_path).toBe('Brick')
  })

  it('previews again once typing has stopped', async () => {
    const source = reader()
    const fill = new TemplateFill(source, 'ref')
    await fill.load()
    fill.set('title', 'S')
    fill.set('title', 'Steel')
    expect(source.templatePreview).toHaveBeenCalledTimes(1)
    await vi.advanceTimersByTimeAsync(PREVIEW_DELAY_MS)
    expect(source.templatePreview).toHaveBeenLastCalledWith('ref', { title: 'Steel' })
    expect(fill.preview?.entries[0]?.output_path).toBe('Steel')
  })

  it('says why a template could not be read or previewed', async () => {
    const unreadable = new TemplateFill({ ...reader(), templateParams: async () => Promise.reject(new Error('that is not a folder template')) }, 'ref')
    await unreadable.load()
    expect([unreadable.loadState, unreadable.error]).toEqual(['error', 'that is not a folder template'])

    const fill = new TemplateFill({ ...reader(), templatePreview: async () => Promise.reject(new Error('bad name')) }, 'ref')
    await fill.load()
    expect([fill.loadState, fill.previewError, fill.preview]).toEqual(['ready', 'bad name', null])
  })
})
