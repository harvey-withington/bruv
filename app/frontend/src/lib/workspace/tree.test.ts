import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { WorkspaceEntry } from '../api/contract.gen'
import { WorkspaceTree } from './tree.svelte'

const disk: Record<string, WorkspaceEntry[]> = {
  '': [{ path: 'README.md' }, { path: 'notes', is_dir: true }, { path: 'starter', is_dir: true }, { path: 'link', symlink: true }],
  notes: [{ path: 'notes/today.md' }, { path: 'notes/old', is_dir: true }],
  'notes/old': [],
  starter: [{ path: 'starter/.ft', is_dir: true }, { path: 'starter/{title}.md' }],
}

function setup(files = disk) {
  const load = vi.fn(async (dir: string) => {
    const entries = files[dir]
    if (!entries) throw new Error(`no folder ${dir}`)
    return entries
  })
  return { tree: new WorkspaceTree(load), load }
}

const names = (tree: WorkspaceTree, dir: string) => {
  const listed = tree.dir(dir)
  return listed?.status === 'ready' ? listed.children.map((child) => child.name) : listed?.status
}

beforeEach(() => localStorage.clear())

describe('WorkspaceTree', () => {
  it('reads a folder only when it is opened, and only once', async () => {
    const { tree, load } = setup()
    expect(tree.dir('')).toBeUndefined()
    await tree.ensure('')
    expect(names(tree, '')).toEqual(['README.md', 'notes', 'starter', 'link'])
    expect(tree.dir('notes')).toBeUndefined()
    await tree.open('notes')
    tree.toggle('notes')
    tree.toggle('notes')
    expect(tree.isOpen('notes')).toBe(true)
    expect(load.mock.calls.map(([dir]) => dir)).toEqual(['', 'notes'])
  })

  it('keeps what a row needs: folder or file, and a link that is never followed', async () => {
    const { tree } = setup()
    await tree.ensure('')
    const listed = tree.dir('')
    expect(listed?.status === 'ready' && listed.children.find((child) => child.name === 'link')).toMatchObject({ isDir: false, symlink: true })
    expect(listed?.status === 'ready' && listed.children.find((child) => child.name === 'notes')).toMatchObject({ isDir: true, path: 'notes' })
  })

  it('tells a folder that failed from an empty one, and reads it again when asked', async () => {
    const files = { ...disk }
    delete files['notes/old']
    const { tree } = setup(files)
    await tree.open('notes/old')
    expect(tree.dir('notes/old')).toEqual({ status: 'error', error: 'no folder notes/old' })
    await tree.ensure('notes/old')
    expect(tree.dir('notes/old')?.status).toBe('error')
    files['notes/old'] = []
    await tree.reload('notes/old')
    expect(names(tree, 'notes/old')).toEqual([])
  })

  it('knows a folder template once the folder has been read', async () => {
    const { tree } = setup()
    expect(tree.isTemplate('starter')).toBe(false)
    await tree.open('starter')
    expect(tree.isTemplate('starter')).toBe(true)
    expect(tree.isTemplate('notes')).toBe(false)
  })

  it('reads every listed folder again without hiding what is on show', async () => {
    const files = { ...disk }
    const { tree } = setup(files)
    await tree.ensure('')
    await tree.open('notes')
    files.notes = [...disk.notes!, { path: 'notes/new.md' }]
    const done = tree.refresh()
    expect(tree.dir('notes')?.status).toBe('ready')
    await done
    expect(names(tree, 'notes')).toEqual(['today.md', 'old', 'new.md'])
    expect(tree.isOpen('notes')).toBe(true)
  })

  it('reveals something new: the folders above it opened and read again', async () => {
    const files = { ...disk }
    const { tree } = setup(files)
    await tree.ensure('')
    files['notes/old'] = [{ path: 'notes/old/deep.md' }]
    await tree.reveal('notes/old/deep.md', false)
    expect(tree.isOpen('notes')).toBe(true)
    expect(tree.isOpen('notes/old')).toBe(true)
    expect(names(tree, 'notes/old')).toEqual(['deep.md'])
    expect(tree.presence('notes/old/deep.md')).toBe('present')
  })

  it('says whether a path is there only when its folder has been read', async () => {
    const { tree } = setup()
    expect(tree.presence('notes/today.md')).toBe('unknown')
    await tree.ensure('notes')
    expect(tree.presence('notes/today.md')).toBe('present')
    expect(tree.presence('notes/gone.md')).toBe('missing')
  })

  it('opens the folders already read, and closes them all', async () => {
    const { tree, load } = setup()
    await tree.ensure('')
    await tree.ensure('notes')
    tree.expandLoaded()
    expect([tree.isOpen('notes'), tree.isOpen('starter')]).toEqual([true, false])
    expect(load).toHaveBeenCalledTimes(2)
    tree.collapseAll()
    expect(tree.isOpen('notes')).toBe(false)
  })

  it('closes the folders beside one that is opened, when set to, and remembers the setting', async () => {
    const { tree } = setup()
    await tree.open('notes')
    await tree.open('starter')
    expect(tree.isOpen('notes')).toBe(true)
    tree.setAccordion(true)
    await tree.open('notes/old')
    await tree.open('starter')
    expect([tree.isOpen('notes'), tree.isOpen('starter'), tree.isOpen('notes/old')]).toEqual([false, true, true])
    expect(new WorkspaceTree(async () => []).accordion).toBe(true)
  })

  it('drops an answer that arrives after it was cleared', async () => {
    let finish = (): void => undefined
    const tree = new WorkspaceTree(() => new Promise((resolve) => (finish = () => resolve([{ path: 'late.md' }]))))
    const reading = tree.ensure('')
    tree.clear()
    finish()
    await reading
    expect(tree.dir('')).toBeUndefined()
  })
})
