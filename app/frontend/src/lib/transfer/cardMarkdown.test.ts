import { describe, expect, it } from 'vitest'
import type { Block, Card, Comment } from '../api/contract.gen'
import { cardToMarkdown } from './cardMarkdown'

const NOW = '2027-01-01T00:00:00Z'
const card = (patch: Partial<Card> = {}): Card => ({ id: 'c1', type: '', title: 'Buy eggs', description: '', created_at: '', updated_at: NOW, context_level: 'project', due_date: null, tags: [], blocks: [], ...patch })
const block = (type: string, value: unknown, patch: Partial<Block> = {}): Block => ({ id: `blk-${type}`, type, label: 'Field', value, ...patch })
/** The Markdown of a card with only these blocks, without its title. */
const blocksOf = (...blocks: Block[]): string => cardToMarkdown(card({ blocks })).replace('# Buy eggs\n', '').trim()

describe('cardToMarkdown', () => {
  it('is only a title for a card with nothing else, and names one that has none', () => {
    expect(cardToMarkdown(card())).toBe('# Buy eggs\n')
    expect(cardToMarkdown(card({ title: '  ' }))).toBe('# Untitled card\n')
  })

  it('opens with front matter for what the card has, quoting what YAML would misread', () => {
    const text = cardToMarkdown(card({ type: 'task', tags: ['food', 'to do', 'a: b'], due_date: '2027-02-01T00:00:00Z', created_at: '2026-12-25T10:00:00Z', members: ['harv'], description: ' A dozen. ' }))
    expect(text).toBe('---\ntype: task\ntags: [food, "to do", "a: b"]\ndue: 2027-02-01\ncreated: 2026-12-25\nmembers: [harv]\n---\n\n# Buy eggs\n\nA dozen.\n')
  })

  it('writes a section for each block that says something', () => {
    expect(
      blocksOf(
        block('text', ' Free range ', { label: 'Notes' }),
        block('checklist', [{ id: 'a', text: 'Market', done: true }, { id: 'b', text: 'Farm', done: false }, { id: 'c', text: ' ', done: false }], { label: 'Shops' }),
        block('list', [{ id: 'a', text: 'Eggs' }, { id: 'b', text: '' }], { label: 'Buy' }),
      ),
    ).toBe('## Notes\n\nFree range\n\n## Shops\n\n- [x] Market\n- [ ] Farm\n\n## Buy\n\n- Eggs')
  })

  it('leaves out a block with nothing in it, and keeps a divider as a rule', () => {
    expect(blocksOf(block('text', ''), block('checklist', []), block('list', null), block('url', { url: '' }), block('slide_deck', { slides: [] }), block('alarm', null))).toBe('')
    expect(blocksOf(block('text', 'a', { label: 'A' }), block('divider', null), block('text', 'b', { label: 'B' }))).toBe('## A\n\na\n\n---\n\n## B\n\nb')
  })

  it('says a zero, no stars and an unticked box, which are answers', () => {
    expect(blocksOf(block('number', 0, { label: 'Count', meta: { suffix: 'kg' } }), block('progress', 40, { label: 'Done' }), block('rating', 0, { label: 'Stars' }), block('rating', 7, { label: 'Of ten', meta: { max: 10 } }), block('checkbox', false, { label: 'Paid' }), block('checkbox', true, { label: 'Sent' }))).toBe(
      '## Count\n\n0 kg\n\n## Done\n\n40\n\n## Stars\n\n0 / 5\n\n## Of ten\n\n7 / 10\n\n## Paid\n\n- [ ]\n\n## Sent\n\n- [x]',
    )
  })

  it('writes links, pictures, choices and dates', () => {
    expect(
      blocksOf(
        block('url', { url: 'https://a.example', caption: 'Site' }, { label: 'Link' }),
        block('url', 'https://b.example', { label: 'Bare' }),
        block('media', [{ id: 'm', url: 'https://a.example/a.png', caption: 'Hen' }, { id: 'n', url: 'attachment:c1/att-1' }], { label: 'Media' }),
        block('image', { url: 'https://a.example/b.png' }, { label: 'Image' }),
        block('image', [{ id: 'm', url: 'https://a.example/c.png' }], { label: 'Old image' }),
        block('select', 'Large', { label: 'Size' }),
        block('date', '2027-03-04T00:00:00Z', { label: 'When' }),
        block('checkbox_group', ['b'], { label: 'Pick', meta: { options: ['a', 'b'] } }),
        block('checkbox_group', ['z'], { label: 'Loose' }),
      ),
    ).toBe(
      '## Link\n\n[Site](https://a.example)\n\n## Bare\n\n[https://b.example](https://b.example)\n\n## Media\n\n![Hen](https://a.example/a.png)\n\n![](attachment:c1/att-1)\n\n## Image\n\n![](https://a.example/b.png)\n\n## Old image\n\n![](https://a.example/c.png)\n\n## Size\n\nLarge\n\n## When\n\n2027-03-04\n\n## Pick\n\n- [ ] a\n- [x] b\n\n## Loose\n\n- [x] z',
    )
  })

  it('writes an alarm with its time, a survey with its answers, files and slides', () => {
    expect(
      blocksOf(
        block('alarm', null, { label: 'Remind', meta: { alarm_time: '2027-01-05T09:00:00Z', alarm_fired: true } }),
        block('alarm', null, { label: 'Later', meta: { alarm_time: '2027-01-06T09:00:00Z' } }),
        block('survey', [{ id: 'q1', prompt: 'Good?', type: 'text', answer: 'Yes' }, { id: 'q2', prompt: 'Which?', type: 'choice', answer: ['a', 'b'] }, { id: 'q3', prompt: 'Stars?', type: 'rating' }, { id: 'q4', prompt: 'None?', type: 'choice', answer: [] }, { id: 'q5', prompt: ' ', type: 'text' }], { label: 'Survey' }),
        block('workspace_files', [{ id: 'w', workspace_id: 'ws', path: 'docs', is_dir: true }, { id: 'x', workspace_id: 'ws', path: 'a.md' }, 'junk'], { label: 'Files' }),
        block('slide_deck', { slides: [{ id: 's', contentTypeId: 'title', values: { title: 'Intro' } }, { id: 't', values: {} }] }, { label: 'Deck' }),
      ),
    ).toBe(
      '## Remind\n\nAlarm: 2027-01-05T09:00:00Z (fired)\n\n## Later\n\nAlarm: 2027-01-06T09:00:00Z\n\n## Survey\n\n**Good?**\n\nYes\n\n**Which?**\n\n- a\n- b\n\n**Stars?**\n\n_No answer_\n\n**None?**\n\n_No answer_\n\n## Files\n\n- docs/\n- a.md\n\n## Deck\n\n- Intro',
    )
  })

  it('heads a block by its label, else its key, else its type, and never prints an object', () => {
    expect(blocksOf(block('text', 'a', { label: '', key: 'release_date' }), block('text', 'b', { label: ' ' }), block('hologram', { deep: true }, { label: 'Odd' }), block('hologram', 'plain', { label: 'Odd' }))).toBe('## Release Date\n\na\n\n## text\n\nb\n\n## Odd\n\nplain')
  })

  it('ends with the attachments by name and the comments, oldest first', () => {
    const comments: Comment[] = [
      { id: 'cm-1', author: 'Harv', created_at: '2027-01-02T10:00:00Z', updated_at: '2027-01-03T10:00:00Z', text: ' Free range ' },
      { id: 'cm-2', author: '', created_at: '2027-01-04T10:00:00Z', updated_at: '', text: 'Two dozen' },
    ]
    const text = cardToMarkdown(card({ file_attachments: [{ id: 'att-1', name: 'list.txt', mime: 'text/plain', size: 2, added_at: NOW }] }), comments)
    expect(text).toBe('# Buy eggs\n\n## Attachments\n\n- list.txt\n\n## Comments\n\n### Harv — 2027-01-03\n\nFree range\n\n### Unknown — 2027-01-04\n\nTwo dozen\n')
  })
})
