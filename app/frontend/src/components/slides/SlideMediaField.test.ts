import { fireEvent, render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { HOST } from '../../lib/slides/fixtures'
import { attachmentChoices, mediaName } from '../../lib/slides/draft.svelte'
import SlideMediaField from './SlideMediaField.svelte'

function setup(value: string, multiple = true, withAttachments = true) {
  const onchange = vi.fn<(value: string) => void>()
  const choices = withAttachments ? attachmentChoices(multiple ? 'image' : 'video', HOST) : []
  render(SlideMediaField, { label: 'Media', value, multiple, choices, nameOf: (item: string) => mediaName(item, HOST), onchange })
  return { onchange }
}

const addresses = () => screen.getAllByRole('textbox', { name: 'Address for Media' })

describe('SlideMediaField', () => {
  it('gives each address a row and an attachment a chip by its file name, and takes one off', async () => {
    const { onchange } = setup('https://img.test/a.jpg\nattachment:c1/a1')
    expect(addresses().map((input) => (input as HTMLInputElement).value)).toEqual(['https://img.test/a.jpg'])
    expect(screen.getByText('logo.png')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Remove https://img.test/a.jpg' }))
    expect(onchange).toHaveBeenCalledExactlyOnceWith('attachment:c1/a1')
  })

  it('adds a row for another address, and makes a row of each line pasted', async () => {
    const { onchange } = setup('https://img.test/a.jpg')
    await userEvent.click(screen.getByRole('button', { name: 'Add URL' }))
    expect(addresses()).toHaveLength(2)
    await userEvent.type(addresses()[1]!, 'https://img.test/b.jpg')
    expect(onchange).toHaveBeenLastCalledWith('https://img.test/a.jpg\nhttps://img.test/b.jpg')
    await fireEvent.paste(addresses()[1]!, { clipboardData: { getData: () => 'https://img.test/c.jpg\nhttps://img.test/d.jpg' } })
    expect(onchange).toHaveBeenLastCalledWith('https://img.test/a.jpg\nhttps://img.test/b.jpg\nhttps://img.test/c.jpg\nhttps://img.test/d.jpg')
  })

  it('picks one of the card’s attachments', async () => {
    const { onchange } = setup('')
    expect(screen.getByPlaceholderText('Image/video URL or attachment ID…')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Pick an attachment…' }))
    await userEvent.click(screen.getByRole('button', { name: 'logo.png' }))
    expect(onchange).toHaveBeenCalledExactlyOnceWith('attachment:c1/a1')
  })

  it('says how to add media when the card has no attachment to pick', () => {
    setup('', true, false)
    expect(screen.queryByRole('button', { name: 'Pick an attachment…' })).toBeNull()
    expect(screen.getByText('Paste a URL, or an attachment ID from this card (a picker is coming).')).toBeInTheDocument()
  })

  it('holds one video: an attachment picked replaces it, and there is no Add URL', async () => {
    const { onchange } = setup('https://v.test/a.mp4', false)
    expect(screen.queryByRole('button', { name: 'Add URL' })).toBeNull()
    await userEvent.click(screen.getByRole('button', { name: 'Pick an attachment…' }))
    await userEvent.click(screen.getByRole('button', { name: 'intro.mp4' }))
    expect(onchange).toHaveBeenLastCalledWith('attachment:c1/a2')
  })
})
