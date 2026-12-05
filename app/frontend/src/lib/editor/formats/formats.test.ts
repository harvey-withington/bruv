import { describe, expect, it } from 'vitest'
import { countWords, documentFormatForPath, documentName, documentWords } from './index'
import { markdownOutline } from './markdown'
import { stripInlineMarkdown } from './text'

// 1.0's tests of the format registry, the Markdown outline and the counts.

describe('documentFormatForPath', () => {
  it('knows Markdown and Fountain by extension, whatever the case, and anything else is plain text', () => {
    expect(documentFormatForPath('notes/README.md').id).toBe('markdown')
    expect(documentFormatForPath('a/b/Chapter.MARKDOWN').id).toBe('markdown')
    expect(documentFormatForPath('drafts/pilot.fountain').id).toBe('fountain')
    expect(documentFormatForPath('script.txt').id).toBe('plaintext')
    expect(documentFormatForPath('Makefile').id).toBe('plaintext')
    expect(documentFormatForPath('.gitignore').id).toBe('plaintext')
    // A dotted folder is not the file's extension.
    expect(documentFormatForPath('vault.md/notes').id).toBe('plaintext')
  })

  it('gives an outline to Markdown and Fountain, and Print to Fountain only', () => {
    expect(['a.md', 'a.fountain', 'a.txt'].map((path) => documentFormatForPath(path).outline !== undefined)).toEqual([true, true, false])
    expect(['a.md', 'a.fountain', 'a.txt'].map((path) => documentFormatForPath(path).printable === true)).toEqual([false, true, false])
  })

  it('takes the file name after either separator', () => {
    expect(documentName('a/b/c.md')).toBe('c.md')
    expect(documentName('a\\b\\c.md')).toBe('c.md')
    expect(documentName('c.md')).toBe('c.md')
  })
})

describe('markdownOutline', () => {
  it('collects ATX headings with their level and line', () => {
    expect(markdownOutline('# Title\n\ntext\n\n## Part **one**\n### Sub [link](x) `code`\n####### not a heading\n#no space')).toEqual([
      { id: '1', level: 1, title: 'Title', line: 1 },
      { id: '5', level: 2, title: 'Part one', line: 5 },
      { id: '6', level: 3, title: 'Sub link code', line: 6 },
    ])
  })

  it('drops closing hashes and leaves out empty headings', () => {
    expect(markdownOutline('## Closed ##\n#\n##   ').map((node) => node.title)).toEqual(['Closed'])
  })

  it('knows setext headings, but not a rule under a list item or a blank line', () => {
    expect(markdownOutline('Title\n=====\n\nSecond\n---\n\n- item\n---\n\n---\n')).toEqual([
      { id: '1', level: 1, title: 'Title', line: 1 },
      { id: '4', level: 2, title: 'Second', line: 4 },
    ])
  })

  it('reads no headings inside fenced code', () => {
    expect(markdownOutline('# Real\n```md\n# Not a heading\n```\n~~~\n## Also not\n~~~\n# Real again').map((node) => node.title)).toEqual(['Real', 'Real again'])
  })

  it('takes CRLF line endings', () => {
    expect(markdownOutline('# A\r\n\r\n## B').map((node) => [node.title, node.line])).toEqual([
      ['A', 1],
      ['B', 3],
    ])
  })
})

describe('countWords', () => {
  it('counts what holds a letter or a digit', () => {
    expect(countWords('')).toBe(0)
    expect(countWords('One two,  three\n\n- 4 *** --')).toBe(4)
    expect(countWords("It's 2 words — no, three\n")).toBe(5)
    expect(countWords('café naïve 日本語')).toBe(3)
  })

  it('counts a script as its format does', () => {
    expect(documentWords(documentFormatForPath('a.md'), '# One two')).toBe(2)
    // A section is the writer's own, not the reader's.
    expect(documentWords(documentFormatForPath('a.fountain'), '# Act One\n\nINT. HOUSE - DAY')).toBe(3)
  })
})

describe('stripInlineMarkdown', () => {
  it('leaves the text of emphasis, code, links and images', () => {
    expect(stripInlineMarkdown('**Bold** _it_ `x` [link](u) ![alt](i) ~~gone~~')).toBe('Bold it x link alt gone')
  })
})
