import { describe, expect, it } from 'vitest'
import { ancestors, baseName, childPath, cleanPath, isListable, isMarkdown, parentPath } from './paths'

describe('workspace paths', () => {
  it('splits a path into its folder and its name', () => {
    expect(baseName('notes/today.md')).toBe('today.md')
    expect(baseName('README.md')).toBe('README.md')
    expect(parentPath('notes/2027/today.md')).toBe('notes/2027')
    expect(parentPath('README.md')).toBe('')
  })

  it('cleans what was typed: either slash, no empty part, no slash at the ends', () => {
    expect(cleanPath('\\notes\\\\ today.md /')).toBe('notes/today.md')
    expect(childPath('', 'a/b.md')).toBe('a/b.md')
    expect(childPath('notes', '/drafts/one.md')).toBe('notes/drafts/one.md')
  })

  it('lists the folders above a path, outermost first', () => {
    expect(ancestors('a/b/c.md')).toEqual(['a', 'a/b'])
    expect(ancestors('c.md')).toEqual([])
  })

  it('tells a path a tree can place from one it cannot', () => {
    expect(isListable('a/b')).toBe(true)
    expect(['', '/a', 'a/', 'a//b'].map(isListable)).toEqual([false, false, false, false])
  })

  it('knows Markdown by its extension', () => {
    expect(['a.md', 'A.MARKDOWN', 'x.mdown', 'y.mkd'].map(isMarkdown)).toEqual([true, true, true, true])
    expect(['a.txt', 'md', 'a.md.bak'].map(isMarkdown)).toEqual([false, false, false])
  })
})
