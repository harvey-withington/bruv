import { beforeEach, describe, expect, it } from 'vitest'
import type { Tree } from './api/contract.gen'
import { TreeFolding } from './treeFolding.svelte'

const NOW = '2027-01-01T00:00:00Z'
const base = { position: 0, created_at: NOW, updated_at: NOW, slug: '' }
const stream = (id: string, brandId: string) => ({ ...base, id, name: id, brand_id: brandId, projects: [] })
const tree: Tree = {
  brands: [
    { ...base, id: 'b1', name: 'b1', streams: [stream('s1', 'b1'), stream('s2', 'b1')] },
    { ...base, id: 'b2', name: 'b2', streams: [stream('s3', 'b2')] },
  ],
}
const open = (folding: TreeFolding) => ['b1', 's1', 's2', 'b2', 's3'].filter((id) => folding.isOpen(id))

beforeEach(() => localStorage.clear())

describe('TreeFolding', () => {
  it('starts with everything open, in single mode', () => {
    const folding = new TreeFolding()
    expect(folding.mode).toBe('single')
    expect(open(folding)).toEqual(['b1', 's1', 's2', 'b2', 's3'])
  })

  it('in single mode, opening a brand folds the other brands', () => {
    const folding = new TreeFolding()
    folding.collapseAll(tree)
    folding.open('b1', tree)
    folding.toggle('b2', tree)
    expect(open(folding)).toEqual(['b2'])
  })

  it('in single mode, opening a stream folds only its sibling streams', () => {
    const folding = new TreeFolding()
    folding.toggle('s1', tree)
    folding.toggle('s1', tree)
    expect(open(folding)).toEqual(['b1', 's1', 'b2', 's3'])
  })

  it('in multi mode, leaves the others as they are', () => {
    localStorage.setItem('bruv:accordionMode', 'multi')
    const folding = new TreeFolding()
    folding.toggle('b1', tree)
    folding.toggle('b1', tree)
    expect(open(folding)).toEqual(['b1', 's1', 's2', 'b2', 's3'])
  })

  it('expands everything, from then on any number at once, and collapses everything', () => {
    const folding = new TreeFolding()
    folding.collapseAll(tree)
    expect(open(folding)).toEqual([])
    folding.expandAll()
    expect(open(folding)).toHaveLength(5)
    expect(new TreeFolding().mode).toBe('multi')
  })

  it('remembers the mode, and going to single keeps the path asked for', () => {
    const folding = new TreeFolding()
    folding.setMode('multi', tree)
    expect(new TreeFolding().mode).toBe('multi')
    folding.setMode('single', tree, { brandId: 'b2', streamId: 's3' })
    expect(open(folding)).toEqual(['b2', 's3'])
  })

  it('going to single with no path keeps the first open brand and stream', () => {
    const folding = new TreeFolding()
    folding.setMode('multi', tree)
    folding.toggle('s1', tree)
    folding.setMode('single', tree)
    expect(open(folding)).toEqual(['b1', 's2'])
  })
})
