import { afterEach, describe, expect, it, vi } from 'vitest'
import { downloadText, fileStem, pickFile, pickTextFile } from './download'

afterEach(() => vi.restoreAllMocks())

describe('fileStem', () => {
  it('replaces what a file name cannot hold and collapses spaces', () => {
    expect(fileStem('Plan: a/b  "launch"?')).toBe('Plan- a-b -launch--')
    expect(fileStem('C:\\notes\\<draft>|*')).toBe('C--notes--draft---')
  })

  it('stops at 80 characters and falls back when nothing is left', () => {
    expect(fileStem('x'.repeat(200))).toHaveLength(80)
    expect(fileStem('   ', 'card')).toBe('card')
  })
})

describe('downloadText', () => {
  it('downloads the text under the name given', () => {
    const made = vi.fn(() => 'blob:1')
    const freed = vi.fn()
    Object.assign(URL, { createObjectURL: made, revokeObjectURL: freed })
    const click = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(function (this: HTMLAnchorElement) {
      expect(this.download).toBe('types.json')
    })
    downloadText('types.json', '{}')
    expect(click).toHaveBeenCalledTimes(1)
    expect(freed).toHaveBeenCalledWith('blob:1')
  })
})

describe('pickTextFile', () => {
  it('resolves the text of the file picked', async () => {
    vi.spyOn(HTMLInputElement.prototype, 'click').mockImplementation(function (this: HTMLInputElement) {
      Object.defineProperty(this, 'files', { value: [new File(['{"a":1}'], 'a.json')] })
      this.dispatchEvent(new Event('change'))
    })
    expect(await pickTextFile('.json')).toBe('{"a":1}')
    expect(await pickFile('.json')).toEqual({ name: 'a.json', text: '{"a":1}' })
  })

  it('resolves null when the user backs out', async () => {
    vi.spyOn(HTMLInputElement.prototype, 'click').mockImplementation(function (this: HTMLInputElement) {
      this.dispatchEvent(new Event('cancel'))
    })
    expect(await pickTextFile('.json')).toBeNull()
  })
})
