import { describe, expect, it } from 'vitest'
import { asFileEntries, asFilesDisplay, buildFilesTree, mergeFileEntries, newFileEntry, replaceFileEntry, sortedFileEntries, type FileEntry, type FilesNode } from './entries'

const entry = (path: string, patch: Partial<FileEntry> = {}): FileEntry => ({ id: `id-${path}`, workspace_id: 'w1', path, ...patch })
const outline = (nodes: FilesNode[], depth = 0): string[] => nodes.flatMap((node) => [`${'  '.repeat(depth)}${node.name}${node.entry ? '' : ' (implied)'}`, ...outline(node.children, depth + 1)])

describe('workspace file entries', () => {
  it('reads what is stored, leaving out what names no file', () => {
    const stored = [{ id: 'a', workspace_id: 'w1', path: 'notes\\a.md' }, { workspace_id: 'w1', path: 'docs/', is_dir: true }, { path: 'orphan.md' }, 'junk', null]
    expect(asFileEntries(stored)).toEqual([
      { id: 'a', workspace_id: 'w1', path: 'notes/a.md' },
      { id: 'wsf-1', workspace_id: 'w1', path: 'docs', is_dir: true },
    ])
    expect(asFileEntries('nothing')).toEqual([])
  })

  it('shows as a tree unless the block says flat', () => {
    expect([asFilesDisplay(undefined), asFilesDisplay({ display: 'flat' }), asFilesDisplay({ display: 'x' })]).toEqual(['tree', 'flat', 'tree'])
  })

  it('makes an entry with an id of its own', () => {
    const made = newFileEntry('w1', 'docs/', true)
    expect(made).toMatchObject({ workspace_id: 'w1', path: 'docs', is_dir: true })
    expect(made.id).toMatch(/^wsf-[0-9a-f]{8}$/)
    expect('is_dir' in newFileEntry('w1', 'a.md', false)).toBe(false)
  })

  it('adds only what is not already there', () => {
    const merged = mergeFileEntries([entry('a.md')], [entry('a.md', { id: 'other' }), entry('b.md'), entry('a.md', { workspace_id: 'w2' })])
    expect(merged.map((item) => `${item.workspace_id}:${item.path}`)).toEqual(['w1:a.md', 'w1:b.md', 'w2:a.md'])
  })

  it('swaps one entry for others', () => {
    const swapped = replaceFileEntry([entry('a.md'), entry('gone.md'), entry('z.md')], 'id-gone.md', [entry('found.md'), entry('a.md', { id: 'dup' })])
    expect(swapped.map((item) => item.path)).toEqual(['a.md', 'z.md', 'found.md'])
  })

  it('lists flat by workspace, then path, whatever the case', () => {
    expect(sortedFileEntries([entry('b.md'), entry('A.md'), entry('a.md', { workspace_id: 'w0' })]).map((item) => `${item.workspace_id}:${item.path}`)).toEqual(['w0:a.md', 'w1:A.md', 'w1:b.md'])
  })

  it('groups entries under the folders their paths share, folders first', () => {
    const tree = buildFilesTree([entry('notes/b.md'), entry('README.md'), entry('notes/a.md'), entry('assets', { is_dir: true }), entry('notes/deep/c.md')])
    expect(outline(tree)).toEqual(['assets', 'notes (implied)', '  deep (implied)', '    c.md', '  a.md', '  b.md', 'README.md'])
  })

  it('keeps an entry that is itself a folder others sit under', () => {
    const tree = buildFilesTree([entry('notes', { is_dir: true }), entry('notes/a.md')])
    expect(outline(tree)).toEqual(['notes', '  a.md'])
  })
})
