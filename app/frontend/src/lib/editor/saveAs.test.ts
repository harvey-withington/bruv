import { describe, expect, it } from 'vitest'
import { copyName, saveAsName } from './saveAs'

describe('copyName', () => {
  it('puts (copy) before the extension', () => {
    expect(copyName('post.md')).toBe('post (copy).md')
    expect(copyName('README')).toBe('README (copy)')
    expect(copyName('.env')).toBe('.env (copy)')
  })
})

describe('saveAsName', () => {
  it("keeps the copy to the original's format", () => {
    expect(saveAsName(' draft ', 'post.md')).toBe('draft.md')
    expect(saveAsName('draft.txt', 'post.md')).toBe('draft.txt')
    expect(saveAsName('draft', 'README')).toBe('draft')
    expect(saveAsName('  ', 'post.md')).toBe('')
  })
})
