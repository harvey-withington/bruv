import { describe, expect, it } from 'vitest'
import { hasWorkspaceDrag, readWorkspaceDrag, setWorkspaceDrag, WORKSPACE_DRAG_TYPE } from './drag'

class FakeTransfer {
  #data = new Map<string, string>()
  effectAllowed = 'all'
  get types(): string[] {
    return [...this.#data.keys()]
  }
  setData(type: string, value: string): void {
    this.#data.set(type, value)
  }
  getData(type: string): string {
    return this.#data.get(type) ?? ''
  }
}

const transfer = () => new FakeTransfer() as unknown as DataTransfer

describe('workspace drag', () => {
  it('carries a file or folder from the tree to where it is dropped', () => {
    const data = transfer()
    setWorkspaceDrag(data, { workspaceId: 'ws1', path: 'notes/today.md', isDir: false })
    expect(hasWorkspaceDrag(data)).toBe(true)
    expect(data.effectAllowed).toBe('copy')
    expect(readWorkspaceDrag(data)).toEqual({ workspaceId: 'ws1', path: 'notes/today.md', isDir: false })
  })

  it('takes nothing else for one', () => {
    const data = transfer()
    expect(hasWorkspaceDrag(data)).toBe(false)
    expect(readWorkspaceDrag(data)).toBeNull()
    data.setData(WORKSPACE_DRAG_TYPE, 'not json')
    expect(readWorkspaceDrag(data)).toBeNull()
    data.setData(WORKSPACE_DRAG_TYPE, JSON.stringify({ workspaceId: 'ws1', path: '' }))
    expect(readWorkspaceDrag(data)).toBeNull()
    expect(hasWorkspaceDrag(null)).toBe(false)
  })
})
