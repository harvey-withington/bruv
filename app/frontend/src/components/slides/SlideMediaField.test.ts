import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { HOST } from '../../lib/slides/fixtures'
import { attachmentChoices, mediaName } from '../../lib/slides/draft.svelte'
import SlideMediaField from './SlideMediaField.svelte'

function setup(value: string, multiple = true, withAttachments = true) {
  const onchange = vi.fn<(value: string) => void>()
  const choices = withAttachments ? attachmentChoices(multiple ? 'image' : 'video', HOST) : []
  render(SlideMediaField, { label: 'Pictures', value, multiple, choices, nameOf: (item: string) => mediaName(item, HOST), onchange })
  return { onchange }
}

describe('SlideMediaField', () => {
  it('lists each picture, an attachment by its file name, and takes one off', async () => {
    const { onchange } = setup('https://img.test/a.jpg\nattachment:c1/a1')
    expect(screen.getByText('https://img.test/a.jpg')).toBeInTheDocument()
    expect(screen.getByText('logo.png')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Remove https://img.test/a.jpg' }))
    expect(onchange).toHaveBeenCalledExactlyOnceWith('attachment:c1/a1')
  })

  it('adds pictures by address, several at once when several lines are pasted', async () => {
    const { onchange } = setup('https://img.test/a.jpg')
    await userEvent.click(screen.getByRole('textbox', { name: 'Address for Pictures' }))
    await userEvent.paste('https://img.test/b.jpg\nhttps://img.test/c.jpg')
    await userEvent.click(screen.getByRole('button', { name: 'Add' }))
    expect(onchange).toHaveBeenCalledExactlyOnceWith('https://img.test/a.jpg\nhttps://img.test/b.jpg\nhttps://img.test/c.jpg')
  })

  it('adds one of the card’s attachments, and offers only those not yet on the slide', async () => {
    const { onchange } = setup('')
    const attachments = screen.getByRole('combobox', { name: 'Attachment for Pictures' })
    expect(attachments).toHaveDisplayValue("Add from the card's attachments…")
    await userEvent.selectOptions(attachments, 'logo.png')
    expect(onchange).toHaveBeenCalledExactlyOnceWith('attachment:c1/a1')
  })

  it('keeps the attachments list visible but off when there is nothing to offer, and says why', () => {
    setup('attachment:c1/a1')
    const attachments = screen.getByRole('combobox', { name: 'Attachment for Pictures' })
    expect(attachments).toBeDisabled()
    expect(attachments).toHaveDisplayValue('No image is attached to the card')
  })

  it('holds one video: another replaces it', async () => {
    const { onchange } = setup('https://v.test/a.mp4', false)
    await userEvent.type(screen.getByRole('textbox', { name: 'Address for Pictures' }), 'https://v.test/b.mp4')
    await userEvent.click(screen.getByRole('button', { name: 'Replace' }))
    expect(onchange).toHaveBeenLastCalledWith('https://v.test/b.mp4')
    await userEvent.selectOptions(screen.getByRole('combobox', { name: 'Attachment for Pictures' }), 'intro.mp4')
    expect(onchange).toHaveBeenLastCalledWith('attachment:c1/a2')
  })
})
