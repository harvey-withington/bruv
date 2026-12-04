import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { CardEdit, RepoApi } from '../lib/api/contract.gen'
import * as bytes from '../lib/api/bytes'
import * as download from '../lib/download'
import { toasts } from '../lib/toast.svelte'
import { withEdit } from '../lib/vault.svelte'
import { card, comment, NOW, openVault } from './cardFixtures'
import CardShareMenu from './CardShareMenu.svelte'

const full = card({ title: 'Buy: eggs', tags: ['food'], file_attachments: [{ id: 'att-1', name: 'list.txt', mime: 'text/plain', size: 2, added_at: NOW }] })
const cardFile = (patch: Record<string, unknown> = {}) => JSON.stringify({ format: 'bruv-card', version: 1, card: { title: 'Theirs', ...patch }, attachments: [], comments: [] })

async function setup(repo: Partial<RepoApi> = {}) {
  const opened = await openVault({ card: full }, { listCardComments: async () => [comment('m1', 'Free range')], getCardAttachmentURL: async () => '/files/att-1', ...repo })
  const saved = vi.spyOn(download, 'downloadText').mockImplementation(() => undefined)
  render(CardShareMenu, { vault: opened.vault })
  return { ...opened, saved }
}

async function pick(item: string): Promise<void> {
  await userEvent.click(screen.getByRole('button', { name: 'Share' }))
  await userEvent.click(screen.getByRole('menuitem', { name: item }))
}

const messages = () => toasts.items.map((toast) => toast.message)

beforeEach(() => {
  toasts.items = []
  vi.restoreAllMocks()
})

describe('CardShareMenu', () => {
  it('offers its four ways to share, in order, and closes on Escape', async () => {
    await setup()
    const button = screen.getByRole('button', { name: 'Share' })
    expect(button).toHaveAttribute('title', 'Copy or export this card')
    await userEvent.click(button)
    expect(screen.getAllByRole('menuitem').map((item) => item.textContent?.trim())).toEqual(['Copy as Markdown', 'Save as Markdown file…', 'Save as BRUV card (JSON)…', 'Merge a BRUV card into this one…'])
    await userEvent.keyboard('{Escape}')
    expect(screen.queryByRole('menu')).toBeNull()
  })

  it('copies the card as Markdown, comments included', async () => {
    await setup()
    const writeText = vi.fn(async (_text: string) => undefined)
    Object.defineProperty(navigator, 'clipboard', { value: { writeText }, configurable: true })
    await pick('Copy as Markdown')
    await vi.waitFor(() => expect(messages()).toEqual(['Card copied as Markdown.']))
    expect(writeText.mock.calls[0]![0]).toContain('# Buy: eggs')
    expect(writeText.mock.calls[0]![0]).toContain('### You — 2027-01-01\n\nFree range')
    expect(screen.queryByRole('menu')).toBeNull()
  })

  it('says so when the clipboard refuses', async () => {
    await setup()
    Object.defineProperty(navigator, 'clipboard', { value: { writeText: async () => Promise.reject(new Error('not allowed')) }, configurable: true })
    await pick('Copy as Markdown')
    await vi.waitFor(() => expect(messages()).toEqual(["Couldn't copy to the clipboard: not allowed"]))
  })

  it('saves the Markdown under the card\'s title, made safe for a file name', async () => {
    const { saved } = await setup()
    await pick('Save as Markdown file…')
    expect(saved).toHaveBeenCalledWith('Buy- eggs.md', expect.stringContaining('## Attachments\n\n- list.txt'), 'text/markdown;charset=utf-8')
    expect(messages()).toEqual(['Card saved as Markdown.'])
  })

  it('saves the card file with its attachments embedded, busy until it is done', async () => {
    let finish = (_data: string): void => undefined
    const read = vi.spyOn(bytes, 'fetchBase64').mockReturnValue(new Promise((resolve) => (finish = resolve)))
    const { saved } = await setup()
    await pick('Save as BRUV card (JSON)…')
    const button = screen.getByRole('button', { name: 'Share' })
    await vi.waitFor(() => expect(read).toHaveBeenCalledWith('/files/att-1'))
    expect(button).toBeDisabled()
    expect(button).toHaveAttribute('title', 'Exporting card…')
    finish('aGk=')
    await vi.waitFor(() => expect(messages()).toEqual(['Card saved as BRUV JSON.']))
    const [name, text] = saved.mock.calls[0]!
    expect(name).toBe('Buy- eggs.bruv-card.json')
    expect(JSON.parse(text)).toMatchObject({ format: 'bruv-card', version: 1, card: { title: 'Buy: eggs', tags: ['food'] }, attachments: [{ id: 'att-1', name: 'list.txt', data: 'aGk=' }], comments: [{ author: 'You', text: 'Free range' }] })
    expect(text).toContain('\n  "version": 1,')
    expect(button).toBeEnabled()
  })

  it('says so when an attachment cannot be read, and saves nothing', async () => {
    vi.spyOn(bytes, 'fetchBase64').mockRejectedValue(new Error('404 Not Found'))
    const { saved } = await setup()
    await pick('Save as BRUV card (JSON)…')
    await vi.waitFor(() => expect(messages()).toEqual(["Couldn't export this card: 404 Not Found"]))
    expect(saved).not.toHaveBeenCalled()
    expect(screen.getByRole('button', { name: 'Share' })).toBeEnabled()
  })

  it('merges a picked card file into the card and says what changed', async () => {
    vi.spyOn(download, 'pickTextFile').mockResolvedValue(cardFile({ tags: ['urgent'], blocks: [{ id: 'x1', type: 'list', label: 'Steps', value: [{ id: 'li-1', text: 'One' }] }] }))
    const updateCard = vi.fn(async (_id: string, edit: CardEdit) => withEdit(full, edit))
    const { vault } = await setup({ updateCard })
    await pick('Merge a BRUV card into this one…')
    await vi.waitFor(() => expect(messages()).toEqual(['Merged: 1 blocks updated, 0 kept as copies, 0 items added.']))
    expect(vault.card?.card.tags).toEqual(['food', 'urgent'])
    expect(vault.card?.card.blocks.map((block) => block.label)).toEqual(['Steps'])
    expect(vault.card?.card.title).toBe('Buy: eggs')
  })

  it('says there was nothing new when the card has it all', async () => {
    vi.spyOn(download, 'pickTextFile').mockResolvedValue(cardFile({ tags: ['food'] }))
    const updateCard = vi.fn()
    await setup({ updateCard })
    await pick('Merge a BRUV card into this one…')
    await vi.waitFor(() => expect(messages()).toEqual(['Nothing new to merge — this card already has everything in that file.']))
    expect(updateCard).not.toHaveBeenCalled()
  })

  it('says a merge was partial when a comment could not be added', async () => {
    vi.spyOn(download, 'pickTextFile').mockResolvedValue(JSON.stringify({ format: 'bruv-card', version: 1, card: { title: 'T', tags: ['urgent'] }, comments: [{ author: 'Ada', created_at: NOW, text: 'Hi' }] }))
    await setup({ updateCard: async (_id, edit) => withEdit(full, edit), createCardComment: async () => Promise.reject(new Error('no')) })
    await pick('Merge a BRUV card into this one…')
    await vi.waitFor(() => expect(messages()).toContain("Merged, but some attachments or comments couldn't be added."))
    expect(messages()).toContain('Merged: 0 blocks updated, 0 kept as copies, 0 items added.')
  })

  it('refuses a file that is not a card file, and a Trello card, saying why', async () => {
    const picked = vi.spyOn(download, 'pickTextFile').mockResolvedValue('{"format":"bruv-card","version":9}')
    const updateCard = vi.fn()
    await setup({ updateCard })
    await pick('Merge a BRUV card into this one…')
    await vi.waitFor(() => expect(messages()).toEqual(['That card file was made by a newer version of BRUV.']))
    picked.mockResolvedValue(JSON.stringify({ id: 'a', idBoard: 'b', idList: 'c' }))
    await pick('Merge a BRUV card into this one…')
    await vi.waitFor(() => expect(messages().at(-1)).toBe("A Trello export can't be merged into a card."))
    expect(updateCard).not.toHaveBeenCalled()
  })

  it('does nothing when no file is picked', async () => {
    vi.spyOn(download, 'pickTextFile').mockResolvedValue(null)
    await setup()
    await pick('Merge a BRUV card into this one…')
    expect(messages()).toEqual([])
    expect(screen.getByRole('button', { name: 'Share' })).toBeEnabled()
  })
})
