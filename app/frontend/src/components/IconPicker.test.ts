import { render, screen, waitFor, within } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { bakeIcon, CENTRED, ImageIconError, loadImageFile, loadImageUrl, type LoadedImage } from '../lib/imageIcon'
import { toasts } from '../lib/toast.svelte'
import IconPicker from './IconPicker.svelte'

// jsdom decodes and draws no images: those three are stubbed, the rest is real.
vi.mock('../lib/imageIcon', async (original) => ({ ...(await original<typeof import('../lib/imageIcon')>()), loadImageFile: vi.fn(), loadImageUrl: vi.fn(), bakeIcon: vi.fn() }))

const STORED = 'data:image/png;base64,STORED'
const BAKED = 'data:image/png;base64,BAKED'
const stored: LoadedImage = { src: STORED, width: 64, height: 64, element: document.createElement('img') }
const chosen: LoadedImage = { src: 'data:image/png;base64,CHOSEN', width: 400, height: 200, element: document.createElement('img') }

beforeEach(() => {
  vi.mocked(loadImageUrl).mockReset().mockResolvedValue(stored)
  vi.mocked(loadImageFile).mockReset().mockResolvedValue(chosen)
  vi.mocked(bakeIcon).mockReset().mockReturnValue(BAKED)
})
afterEach(() => {
  toasts.items = []
})

function setup(value = '') {
  const onapply = vi.fn()
  const onclose = vi.fn()
  render(IconPicker, { value, onapply, onclose })
  return { onapply, onclose }
}

const button = (name: string | RegExp) => screen.getByRole('button', { name })
const tab = (name: string) => screen.getByRole('tab', { name })
const icon = (name: string) => screen.getByRole('button', { name })
const searchFocused = () => waitFor(() => expect(screen.getByLabelText('Search icons…')).toHaveFocus())
const fileInput = () => document.querySelector<HTMLInputElement>('input[type="file"]')!

describe('IconPicker', () => {
  it('opens on the built-in icons with the search focused, and nothing to apply or remove yet', async () => {
    setup()
    await searchFocused()
    expect(screen.getByRole('dialog', { name: 'Choose an icon' })).toBeInTheDocument()
    expect(tab('Built-in icon')).toHaveAttribute('aria-selected', 'true')
    expect(tab('Custom image')).toHaveAttribute('aria-selected', 'false')
    expect(button('Apply')).toBeDisabled()
    expect(button('Remove icon')).toBeDisabled()
    expect(button('Remove icon')).toHaveAttribute('title', 'There is no icon to remove')
    expect(button('Use the default colour')).toBeDisabled()
  })

  it('applies the icon picked, then closes', async () => {
    const { onapply, onclose } = setup()
    await userEvent.click(icon('rocket'))
    expect(onapply).not.toHaveBeenCalled()
    await userEvent.click(button('Apply'))
    expect(onapply).toHaveBeenCalledExactlyOnceWith('rocket')
    expect(onclose).toHaveBeenCalledOnce()
  })

  it('applies at once on a double click', async () => {
    const { onapply, onclose } = setup('star')
    await userEvent.dblClick(icon('rocket'))
    expect(onapply).toHaveBeenCalledExactlyOnceWith('rocket')
    expect(onclose).toHaveBeenCalledOnce()
  })

  it('opens on the icon and colour it was given, and keeps the colour on another icon', async () => {
    const { onapply } = setup('c:#22c55e:star')
    expect(icon('star')).toHaveAttribute('aria-pressed', 'true')
    expect(button('Change the colour')).toBeInTheDocument()
    await userEvent.click(icon('heart'))
    await userEvent.click(button('Apply'))
    expect(onapply).toHaveBeenCalledExactlyOnceWith('c:#22c55e:heart')
  })

  it('goes back to the default colour', async () => {
    const { onapply } = setup('c:#22c55e:star')
    await userEvent.click(button('Use the default colour'))
    expect(button('Using the default colour. Pick one')).toBeInTheDocument()
    await userEvent.click(button('Apply'))
    expect(onapply).toHaveBeenCalledExactlyOnceWith('star')
  })

  it('removes the icon', async () => {
    const { onapply, onclose } = setup('star')
    await userEvent.click(button('Remove icon'))
    expect(onapply).toHaveBeenCalledExactlyOnceWith('')
    expect(onclose).toHaveBeenCalledOnce()
  })

  it('picks a colour in the colour picker, which closes on its own', async () => {
    const { onapply, onclose } = setup('star')
    await userEvent.click(button('Using the default colour. Pick one'))
    const picker = within(screen.getByRole('dialog', { name: 'Pick a colour' }))
    expect(picker.getByLabelText('Hex colour')).toHaveValue('#3b82f6')
    await userEvent.dblClick(picker.getByRole('button', { name: '#dc2626' }))
    expect(screen.queryByRole('dialog', { name: 'Pick a colour' })).not.toBeInTheDocument()
    expect(onclose).not.toHaveBeenCalled()
    await userEvent.click(button('Apply'))
    expect(onapply).toHaveBeenCalledExactlyOnceWith('c:#dc2626:star')
  })

  it('gives the keys to the colour picker while it is open: Escape and Ctrl+Enter end there', async () => {
    const { onapply, onclose } = setup('star')
    await userEvent.click(button('Using the default colour. Pick one'))
    await waitFor(() => expect(screen.getByLabelText('Hex colour')).toHaveFocus())
    await userEvent.keyboard('{Escape}')
    expect(screen.queryByRole('dialog', { name: 'Pick a colour' })).not.toBeInTheDocument()
    expect(onclose).not.toHaveBeenCalled()

    await userEvent.click(button('Using the default colour. Pick one'))
    await waitFor(() => expect(screen.getByLabelText('Hex colour')).toHaveFocus())
    await userEvent.keyboard('{Control>}{Enter}{/Control}')
    expect(screen.queryByRole('dialog', { name: 'Pick a colour' })).not.toBeInTheDocument()
    expect(onapply).not.toHaveBeenCalled()
    expect(button('Change the colour')).toBeInTheDocument()
  })

  it('applies on Ctrl+Enter, and on Enter in the search; Enter on an icon selects it', async () => {
    const { onapply } = setup()
    await searchFocused()
    await userEvent.keyboard('{Control>}{Enter}{/Control}')
    expect(onapply).not.toHaveBeenCalled()
    await userEvent.keyboard('{ArrowDown}{ArrowRight}{Enter}')
    expect(icon('folder-open')).toHaveAttribute('aria-pressed', 'true')
    expect(onapply).not.toHaveBeenCalled()
    await userEvent.keyboard('{Control>}{Enter}{/Control}')
    expect(onapply).toHaveBeenCalledExactlyOnceWith('folder-open')
  })

  it('applies the selected icon on Enter in the search field', async () => {
    const { onapply } = setup('star')
    await searchFocused()
    await userEvent.keyboard('{Enter}')
    expect(onapply).toHaveBeenCalledExactlyOnceWith('star')
  })

  it('closes on Escape and on Cancel, applying nothing', async () => {
    const { onapply, onclose } = setup('star')
    await searchFocused()
    await userEvent.keyboard('{Escape}')
    await userEvent.click(button('Cancel'))
    expect(onclose).toHaveBeenCalledTimes(2)
    expect(onapply).not.toHaveBeenCalled()
  })

  it('opens an image icon on the image tab with the stored image, and bakes it on Apply', async () => {
    const { onapply, onclose } = setup(`c:#dc2626:${STORED}`)
    expect(tab('Custom image')).toHaveAttribute('aria-selected', 'true')
    expect(loadImageUrl).toHaveBeenCalledExactlyOnceWith(STORED)
    await waitFor(() => expect(button('Apply')).toBeEnabled())
    await userEvent.click(button('Apply'))
    expect(bakeIcon).toHaveBeenCalledExactlyOnceWith(stored, CENTRED)
    expect(onapply).toHaveBeenCalledExactlyOnceWith(`c:#dc2626:${BAKED}`)
    expect(onclose).toHaveBeenCalledOnce()
  })

  it('takes a chosen image, placed as the user left it', async () => {
    const { onapply } = setup('star')
    await userEvent.click(tab('Custom image'))
    expect(button('Apply')).toBeDisabled()
    await userEvent.upload(fileInput(), new File(['x'], 'logo.png', { type: 'image/png' }))
    await waitFor(() => expect(button('Apply')).toBeEnabled())
    await userEvent.click(button('Clear'))
    expect(button('Apply')).toBeDisabled()
    await userEvent.upload(fileInput(), new File(['x'], 'logo.png', { type: 'image/png' }))
    await waitFor(() => expect(button('Apply')).toBeEnabled())
    await userEvent.click(button('Apply'))
    expect(bakeIcon).toHaveBeenCalledExactlyOnceWith(chosen, CENTRED)
    expect(onapply).toHaveBeenCalledExactlyOnceWith(BAKED)
  })

  it('applies what the tab on show holds: back on the icons, the icon', async () => {
    const { onapply } = setup('star')
    await userEvent.click(tab('Custom image'))
    await userEvent.upload(fileInput(), new File(['x'], 'logo.png', { type: 'image/png' }))
    await waitFor(() => expect(button('Apply')).toBeEnabled())
    await userEvent.click(tab('Built-in icon'))
    await userEvent.click(button('Apply'))
    expect(onapply).toHaveBeenCalledExactlyOnceWith('star')
    expect(bakeIcon).not.toHaveBeenCalled()
  })

  it('says so when the stored image cannot be shown or the image cannot be baked, and stays open', async () => {
    vi.mocked(loadImageUrl).mockRejectedValue(new ImageIconError('failed'))
    const { onapply, onclose } = setup(STORED)
    await waitFor(() => expect(toasts.items.map((toast) => toast.message)).toEqual(["Couldn't process that image"]))
    expect(button('Apply')).toBeDisabled()

    toasts.items = []
    vi.mocked(bakeIcon).mockImplementation(() => {
      throw new ImageIconError('failed')
    })
    await userEvent.upload(fileInput(), new File(['x'], 'logo.png', { type: 'image/png' }))
    await waitFor(() => expect(button('Apply')).toBeEnabled())
    await userEvent.click(button('Apply'))
    expect(toasts.items.map((toast) => toast.message)).toEqual(["Couldn't process that image"])
    expect(onapply).not.toHaveBeenCalled()
    expect(onclose).not.toHaveBeenCalled()
  })
})
