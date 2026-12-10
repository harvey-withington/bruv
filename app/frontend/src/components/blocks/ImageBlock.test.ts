import { fireEvent, render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { VaultStore } from '../../lib/vault.svelte'
import { block } from './fixtures'
import ImageBlock from './ImageBlock.svelte'

const cat = { url: 'https://a.example/cat.png', caption: 'A *fine* cat' }

function setup(value: unknown) {
  const onchange = vi.fn()
  render(ImageBlock, { block: block('image', value), onchange })
  return { onchange }
}

const address = () => screen.getByLabelText('Image address')
const caption = () => screen.getByLabelText('Caption')

describe('ImageBlock', () => {
  it('is its form while it has no image, and needs an address to save', async () => {
    const { onchange } = setup(null)
    await userEvent.click(screen.getByRole('button', { name: 'Save' }))
    await userEvent.type(caption(), 'A cat{Enter}')
    expect(onchange).not.toHaveBeenCalled()
  })

  it('saves the address and caption, trimmed', async () => {
    const { onchange } = setup(null)
    await userEvent.type(address(), ' https://a.example/cat.png ')
    await userEvent.type(caption(), ' A cat ')
    await userEvent.click(screen.getByRole('button', { name: 'Save' }))
    expect(onchange).toHaveBeenCalledExactlyOnceWith({ value: { url: 'https://a.example/cat.png', caption: 'A cat' } })
  })

  it('saves on Enter, leaving the caption out when there is none', async () => {
    const { onchange } = setup(null)
    await userEvent.type(address(), 'https://a.example/cat.png{Enter}')
    expect(onchange).toHaveBeenCalledExactlyOnceWith({ value: { url: 'https://a.example/cat.png' } })
  })

  it('keeps what was typed when an empty form is left', async () => {
    const { onchange } = setup(null)
    await userEvent.type(address(), 'https://a.example/cat.png')
    await userEvent.tab({ shift: true })
    expect(onchange).not.toHaveBeenCalled()
    expect(address()).toHaveValue('https://a.example/cat.png')
  })

  it('shows the image with its caption as Markdown', () => {
    setup(cat)
    expect(screen.getByRole('img')).toHaveAttribute('src', cat.url)
    expect(screen.getByText('fine').tagName).toBe('EM')
  })

  it('reads the bare address older versions wrote', () => {
    setup('https://old.example/a.png')
    expect(screen.getByRole('img', { name: 'Image' })).toHaveAttribute('src', 'https://old.example/a.png')
  })

  it('opens the form on a press, filled in, and saves a change', async () => {
    const { onchange } = setup(cat)
    await userEvent.click(screen.getByRole('img'))
    expect(address()).toHaveValue(cat.url)
    expect(address()).toHaveFocus()
    await userEvent.clear(caption())
    await userEvent.type(caption(), 'Tabby{Enter}')
    expect(onchange).toHaveBeenCalledExactlyOnceWith({ value: { url: cat.url, caption: 'Tabby' } })
  })

  it('saves nothing when nothing changed', async () => {
    const { onchange } = setup(cat)
    await userEvent.click(screen.getByRole('img'))
    await userEvent.keyboard('{Enter}')
    expect(onchange).not.toHaveBeenCalled()
    expect(screen.getByRole('img')).toBeInTheDocument()
  })

  it('cancels on Escape, and lets the key go no further', async () => {
    const { onchange } = setup(cat)
    await userEvent.click(screen.getByRole('img'))
    await userEvent.type(caption(), ' indeed')
    expect(await fireEvent.keyDown(caption(), { key: 'Escape' })).toBe(false)
    expect(onchange).not.toHaveBeenCalled()
    expect(screen.getByRole('img')).toBeInTheDocument()
  })

  it('saves a changed image when the form is left, but not on moving between its fields', async () => {
    const { onchange } = setup(cat)
    await userEvent.click(screen.getByRole('img'))
    await userEvent.tab()
    expect(caption()).toHaveFocus()
    expect(onchange).not.toHaveBeenCalled()
    await userEvent.clear(caption())
    // Something else in the window: jsdom counts a press on the bare page as the window losing focus.
    const elsewhere = document.body.appendChild(document.createElement('button'))
    await userEvent.click(elsewhere)
    expect(onchange).toHaveBeenCalledExactlyOnceWith({ value: { url: cat.url } })
    elsewhere.remove()
  })

  it('keeps the form open while the window loses focus (the file picker opening)', async () => {
    const { onchange } = setup(cat)
    await userEvent.click(screen.getByRole('img'))
    const away = vi.spyOn(document, 'hasFocus').mockReturnValue(false)
    await fireEvent.focusOut(address())
    away.mockRestore()
    expect(onchange).not.toHaveBeenCalled()
    expect(address()).toBeInTheDocument()
  })

  it('uploads an image as one of the card attachments and shows it, with the caption typed', async () => {
    const attachFiles = vi.fn(async () => ['attachment:card-1/att-9'])
    const host = { vault: { attachFiles, stage: { mediaUrl: () => 'blob:up' } } as unknown as VaultStore, cardId: 'card-1', cardTitle: 'Cats', categoryIds: [] }
    const onchange = vi.fn()
    render(ImageBlock, { block: block('image', null), onchange, host })
    await userEvent.type(caption(), 'Tabby')
    const file = new File(['x'], 'cat.png', { type: 'image/png' })
    await userEvent.upload(screen.getByLabelText('Drop an image here or click to upload'), file)
    await waitFor(() => expect(onchange).toHaveBeenCalledExactlyOnceWith({ value: { url: 'attachment:card-1/att-9', caption: 'Tabby' } }))
    expect(attachFiles).toHaveBeenCalledWith([file])
  })

  it("shows an attachment of the card from the address it is fetched at, as 1.0", () => {
    const mediaUrl = vi.fn(() => 'blob:the-cat')
    const host = { vault: { stage: { mediaUrl } } as unknown as VaultStore, cardId: 'card-1', cardTitle: 'Cats', categoryIds: [] }
    render(ImageBlock, { block: block('image', { url: 'att-1' }), onchange: vi.fn(), host })
    expect(mediaUrl).toHaveBeenCalledWith('attachment:card-1/att-1')
    expect(screen.getByRole('img')).toHaveAttribute('src', 'blob:the-cat')
  })
})
