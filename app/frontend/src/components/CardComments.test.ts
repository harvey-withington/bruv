import { render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { confirmState } from '../lib/confirm.svelte'
import CardComments from './CardComments.svelte'
import { comment, openVault } from './cardFixtures'

async function setup(repo: Parameters<typeof openVault>[1] = {}) {
  const opened = await openVault({}, { listCardComments: async () => [comment('m1', 'First **thought**')], ...repo })
  render(CardComments, { vault: opened.vault })
  return opened
}

beforeEach(() => confirmState.answer(false))

describe('CardComments', () => {
  it('shows each comment with who wrote it, as Markdown', async () => {
    await setup()
    expect(screen.getByText('You')).toBeInTheDocument()
    expect(screen.getByText('thought').tagName).toBe('STRONG')
  })

  it('says so when there are none', async () => {
    await setup({ listCardComments: async () => [] })
    expect(screen.getByText('No comments yet.')).toBeInTheDocument()
  })

  it('posts a comment on Enter and shows it', async () => {
    const createCardComment = vi.fn(async (_id: string, draft: { text: string }) => comment('m2', draft.text))
    await setup({ createCardComment })
    await userEvent.type(screen.getByLabelText('New comment'), 'Second{Enter}')
    expect(createCardComment).toHaveBeenCalledWith('c1', { text: 'Second' })
    expect(await screen.findByText('Second')).toBeInTheDocument()
    expect(screen.getByLabelText('New comment')).toHaveValue('')
  })

  it('edits a comment in place: Enter saves', async () => {
    const updateCardComment = vi.fn(async (_id: string, commentId: string, text: string) => comment(commentId, text, { updated_at: '2027-01-02T00:00:00Z' }))
    await setup({ updateCardComment })
    await userEvent.click(screen.getByRole('button', { name: 'Edit' }))
    await userEvent.keyboard(' again{Enter}')
    expect(updateCardComment).toHaveBeenCalledWith('c1', 'm1', 'First **thought** again')
    expect(await screen.findByText('(edited)')).toBeInTheDocument()
  })

  it('offers Save and Cancel under the edit box, and Cancel keeps the comment as it was', async () => {
    const updateCardComment = vi.fn(async (_id: string, commentId: string, text: string) => comment(commentId, text))
    await setup({ updateCardComment })
    await userEvent.click(screen.getByRole('button', { name: 'Edit' }))
    expect(screen.queryByRole('button', { name: 'Edit' })).toBeNull()
    await userEvent.keyboard(' scrapped')
    await userEvent.click(screen.getByRole('button', { name: 'Cancel' }))
    expect(updateCardComment).not.toHaveBeenCalled()
    expect(screen.getByText('thought').tagName).toBe('STRONG')
    await userEvent.click(screen.getByRole('button', { name: 'Edit' }))
    await userEvent.keyboard(' kept')
    await userEvent.click(screen.getByRole('button', { name: 'Save' }))
    expect(updateCardComment).toHaveBeenCalledWith('c1', 'm1', 'First **thought** kept')
  })

  it('posts with Post, whose tooltip names the keys', async () => {
    const createCardComment = vi.fn(async (_id: string, draft: { text: string }) => comment('m2', draft.text))
    await setup({ createCardComment })
    expect(screen.getByPlaceholderText('Add a comment…')).toBeInTheDocument()
    const post = screen.getByRole('button', { name: 'Post' })
    expect(post).toHaveAttribute('title', 'Ctrl+Enter to post')
    expect(post).toBeDisabled()
    await userEvent.type(screen.getByLabelText('New comment'), 'Third')
    await userEvent.click(post)
    expect(createCardComment).toHaveBeenCalledWith('c1', { text: 'Third' })
  })

  it('asks before deleting a comment', async () => {
    const deleteCardComment = vi.fn(async () => {})
    await setup({ deleteCardComment })
    await userEvent.click(screen.getByRole('button', { name: 'Delete' }))
    expect(confirmState.pending?.title).toBe('Delete this comment?')
    confirmState.answer(true)
    await waitFor(() => expect(deleteCardComment).toHaveBeenCalledWith('c1', 'm1'))
    await waitFor(() => expect(screen.queryByText('thought')).toBeNull())
  })

  it('shows a comment made elsewhere when the vault says comments changed', async () => {
    let stored = [comment('m1', 'First')]
    const { backend } = await setup({ listCardComments: async () => stored })
    stored = [...stored, comment('m9', 'From the phone')]
    backend.feed.emit('comments.changed', { card_id: 'c1' })
    expect(await screen.findByText('From the phone')).toBeInTheDocument()
  })
})
