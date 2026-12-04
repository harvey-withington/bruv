import { describe, expect, it, vi } from 'vitest'
import { mockBackend, type Stubs } from './api/mock'
import type { Tree } from './api/contract.gen'
import { DROP_END } from './reorder'
import { createNode, dropBrand, dropProject, dropStream, orderWith, uniqueName } from './treeOps'
import { VaultStore } from './vault.svelte'

const NOW = '2027-01-01T00:00:00Z'
const base = { position: 0, created_at: NOW, updated_at: NOW }
const project = (id: string, streamId: string) => ({ ...base, id, name: id, slug: id, stream_id: streamId, brand_id: 'b1', categories: [] })
const stream = (id: string, brandId: string, projects: string[]) => ({ ...base, id, name: id, slug: id, brand_id: brandId, projects: projects.map((p) => project(p, id)) })
const tree: Tree = {
  brands: [
    { ...base, id: 'b1', name: 'New Brand', slug: 'b1', streams: [stream('s1', 'b1', ['p1', 'p2', 'p3']), stream('s2', 'b1', ['p4'])] },
    { ...base, id: 'b2', name: 'Other', slug: 'b2', streams: [stream('s3', 'b2', [])] },
  ],
}

async function open(repo: Stubs['repo']): Promise<VaultStore> {
  const vault = new VaultStore('r1', mockBackend({ repo: { getTree: async () => tree, ...repo } }).repo('r1'))
  await vault.loadTree()
  return vault
}

describe('uniqueName', () => {
  it('adds the first free number, ignoring case', () => {
    expect(uniqueName('New Brand', [])).toBe('New Brand')
    expect(uniqueName('New Brand', ['new brand', 'New Brand 2'])).toBe('New Brand 3')
  })
})

describe('orderWith', () => {
  const items = [{ id: 'a' }, { id: 'b' }]
  it('places a newcomer, or moves one already there', () => {
    expect(orderWith(items, 'x', 'b')).toEqual(['a', 'x', 'b'])
    expect(orderWith(items, 'x', DROP_END)).toEqual(['a', 'b', 'x'])
    expect(orderWith(items, 'b', 'a')).toEqual(['b', 'a'])
  })
})

describe('createNode', () => {
  it('names the newcomer so it does not clash with its siblings', async () => {
    const createBrand = vi.fn(async (name: string) => ({ ...base, id: 'b9', name, slug: 'b9' }))
    const vault = await open({ createBrand })
    expect(await createNode(vault, 'brand', '')).toBe('b9')
    expect(createBrand).toHaveBeenCalledWith('New Brand 2')
  })
})

describe('drops', () => {
  it('reorders brands, and does nothing for a drop that changes nothing', async () => {
    const reorderBrands = vi.fn(async () => {})
    const vault = await open({ reorderBrands })
    await dropBrand(vault, { kind: 'brand', id: 'b2' }, 'b1', false)
    expect(reorderBrands).toHaveBeenCalledExactlyOnceWith(['b2', 'b1'])
    await dropBrand(vault, { kind: 'brand', id: 'b1' }, 'b2', false)
    expect(reorderBrands).toHaveBeenCalledTimes(1)
  })

  it('copies a brand when asked', async () => {
    const copyBrand = vi.fn(async () => ({}) as never)
    const vault = await open({ copyBrand })
    await dropBrand(vault, { kind: 'brand', id: 'b1' }, DROP_END, true)
    expect(copyBrand).toHaveBeenCalledWith('b1')
  })

  it('reorders a project within its stream', async () => {
    const reorderProjects = vi.fn(async () => {})
    const vault = await open({ reorderProjects })
    await dropProject(vault, 's1', { kind: 'project', id: 'p3', zone: 's1' }, 'p1', false)
    expect(reorderProjects).toHaveBeenCalledWith('s1', ['p3', 'p1', 'p2'])
  })

  it('moves a project to another stream at the place it was dropped', async () => {
    const moveProject = vi.fn(async () => ({}) as never)
    const reorderProjects = vi.fn(async () => {})
    const vault = await open({ moveProject, reorderProjects })
    await dropProject(vault, 's2', { kind: 'project', id: 'p1', zone: 's1' }, 'p4', false)
    expect(moveProject).toHaveBeenCalledWith('p1', 's2')
    expect(reorderProjects).toHaveBeenCalledWith('s2', ['p1', 'p4'])
  })

  it('copies a project to where it was dropped', async () => {
    const copyProject = vi.fn(async () => project('p9', 's1'))
    const reorderProjects = vi.fn(async () => {})
    const vault = await open({ copyProject, reorderProjects })
    await dropProject(vault, 's1', { kind: 'project', id: 'p1', zone: 's1' }, 'p3', true)
    expect(reorderProjects).toHaveBeenCalledWith('s1', ['p1', 'p2', 'p9', 'p3'])
  })

  it('moves a stream to another brand', async () => {
    const moveStream = vi.fn(async () => ({}) as never)
    const reorderStreams = vi.fn(async () => {})
    const vault = await open({ moveStream, reorderStreams })
    await dropStream(vault, 'b2', { kind: 'stream', id: 's1', zone: 'b1' }, 's3', false)
    expect(moveStream).toHaveBeenCalledWith('s1', 'b2')
    expect(reorderStreams).toHaveBeenCalledWith('b2', ['s1', 's3'])
  })
})
