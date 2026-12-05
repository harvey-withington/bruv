import { fireEvent, render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { CENTRED, ImageIconError, loadImageFile, type ImageView, type LoadedImage } from '../lib/imageIcon'
import { toasts } from '../lib/toast.svelte'
import ImageIconEditor from './ImageIconEditor.svelte'

// jsdom decodes no images: the decoding is stubbed, the rest is real.
vi.mock('../lib/imageIcon', async (original) => ({ ...(await original<typeof import('../lib/imageIcon')>()), loadImageFile: vi.fn() }))

const SRC = 'data:image/png;base64,AAAA'
const wide: LoadedImage = { src: SRC, width: 400, height: 200, element: document.createElement('img') }
const png = () => new File(['x'], 'logo.png', { type: 'image/png' })

beforeEach(() => {
  vi.mocked(loadImageFile).mockReset().mockResolvedValue(wide)
})
afterEach(() => {
  toasts.items = []
})

function setup(image: LoadedImage | null = null, view: ImageView = CENTRED, color: string | null = null) {
  const onimage = vi.fn()
  const onview = vi.fn()
  const { container } = render(ImageIconEditor, { image, view, color, onimage, onview })
  return { onimage, onview, container, fileInput: container.querySelector<HTMLInputElement>('input[type="file"]')! }
}

const dropzone = () => screen.getByRole('button', { name: /Drop an image, paste, or click to browse/ })

describe('ImageIconEditor', () => {
  it('with no image, says how to give it one and which files it takes', () => {
    const { fileInput } = setup()
    expect(dropzone()).toHaveTextContent('PNG, JPEG, WebP, GIF or SVG — up to 1 MB')
    expect(fileInput.accept).toBe('image/png,image/jpeg,image/webp,image/gif,image/svg+xml')
  })

  it('opens the file chooser from the drop zone, and loads the chosen file centred', async () => {
    const { fileInput, onimage, onview } = setup()
    const opened = vi.spyOn(fileInput, 'click')
    await userEvent.click(dropzone())
    expect(opened).toHaveBeenCalled()
    await userEvent.upload(fileInput, png())
    await waitFor(() => expect(onimage).toHaveBeenCalledExactlyOnceWith(wide))
    expect(onview).toHaveBeenCalledExactlyOnceWith(CENTRED)
  })

  it('loads a dropped file, highlighting the zone while it is dragged over', async () => {
    const { onimage } = setup()
    const file = png()
    await fireEvent.dragOver(dropzone(), { dataTransfer: { types: ['Files'], files: [file] } })
    expect(dropzone()).toHaveClass('dragover')
    await fireEvent.drop(dropzone(), { dataTransfer: { types: ['Files'], files: [file] } })
    expect(dropzone()).not.toHaveClass('dragover')
    await waitFor(() => expect(onimage).toHaveBeenCalledWith(wide))
    expect(loadImageFile).toHaveBeenCalledWith(file)
  })

  it('loads a pasted image, and leaves pasted text alone', async () => {
    const { onimage } = setup()
    const paste = (files: File[]) => fireEvent(window, Object.assign(new Event('paste', { bubbles: true, cancelable: true }), { clipboardData: { files } }))
    await paste([])
    expect(loadImageFile).not.toHaveBeenCalled()
    const file = png()
    await paste([file])
    await waitFor(() => expect(onimage).toHaveBeenCalledWith(wide))
    expect(loadImageFile).toHaveBeenCalledWith(file)
  })

  it('says it is loading while the image is decoded', async () => {
    let finish: (image: LoadedImage) => void = () => {}
    vi.mocked(loadImageFile).mockReturnValue(new Promise((resolve) => (finish = resolve)))
    const { fileInput } = setup()
    await userEvent.upload(fileInput, png())
    expect(screen.getByRole('status')).toHaveTextContent('Loading…')
    finish(wide)
    await waitFor(() => expect(screen.queryByRole('status')).not.toBeInTheDocument())
  })

  it.each([
    ['too_large', 'Image is too large (max 1 MB)'],
    ['unsupported', "That file type isn't supported"],
    ['failed', "Couldn't process that image"],
  ] as const)('tells the user when the image is turned away: %s', async (failure, message) => {
    vi.mocked(loadImageFile).mockRejectedValue(new ImageIconError(failure))
    const { fileInput, onimage } = setup()
    await userEvent.upload(fileInput, png())
    await waitFor(() => expect(toasts.items.map((toast) => [toast.kind, toast.message])).toEqual([['error', message]]))
    expect(onimage).not.toHaveBeenCalled()
  })

  it('shows the image fitted in the frame, where the view puts it', () => {
    const { container } = setup(wide, { scale: 1, offsetX: 10, offsetY: 0 })
    expect(container.querySelector('.ip-editor-frame')).toHaveStyle({ '--frame': '180px' })
    const placed = container.querySelector('img')!
    expect(placed).toHaveAttribute('src', SRC)
    expect(placed).toHaveStyle({ left: '10px', top: '45px', width: '180px', height: '90px' })
    expect(screen.getByText(/Drag to reposition/)).toBeInTheDocument()
  })

  it('shows the image as a shape in the colour when there is one', () => {
    const { container } = setup(wide, CENTRED, '#dc2626')
    expect(container.querySelector('img')).not.toBeInTheDocument()
    expect(container.querySelector('.tinted')).toHaveStyle({ width: '180px', height: '90px' })
    expect(container.querySelector('.ip-editor-frame')).toHaveStyle({ color: '#dc2626' })
  })

  it('scales with the slider, between 0.2 and 3', async () => {
    const { onview } = setup(wide, { scale: 1, offsetX: 5, offsetY: 6 })
    const slider = screen.getByLabelText<HTMLInputElement>('Scale')
    expect([slider.min, slider.max, slider.step, slider.value]).toEqual(['0.2', '3', '0.01', '1'])
    await fireEvent.input(slider, { target: { value: '2.5' } })
    expect(onview).toHaveBeenLastCalledWith({ scale: 2.5, offsetX: 5, offsetY: 6 })
  })

  it('moves the image by dragging in the frame, until the pointer is let go', async () => {
    const { onview, container } = setup(wide, { scale: 2, offsetX: 5, offsetY: 6 })
    await fireEvent.pointerDown(container.querySelector('.ip-editor-frame')!, { clientX: 100, clientY: 100, button: 0 })
    await fireEvent.pointerMove(window, { clientX: 130, clientY: 90 })
    expect(onview).toHaveBeenLastCalledWith({ scale: 2, offsetX: 35, offsetY: -4 })
    await fireEvent.pointerUp(window)
    onview.mockClear()
    await fireEvent.pointerMove(window, { clientX: 200, clientY: 200 })
    expect(onview).not.toHaveBeenCalled()
  })

  it('moves the image with the arrow keys, further with Shift', async () => {
    const { onview } = setup(wide, { scale: 2, offsetX: 5, offsetY: 6 })
    screen.getByRole('button', { name: 'Image position: drag it, or use the arrow keys' }).focus()
    await userEvent.keyboard('{ArrowLeft}')
    expect(onview).toHaveBeenLastCalledWith({ scale: 2, offsetX: 4, offsetY: 6 })
    await userEvent.keyboard('{Shift>}{ArrowDown}{/Shift}')
    expect(onview).toHaveBeenLastCalledWith({ scale: 2, offsetX: 5, offsetY: 16 })
  })

  it('resets the view, replaces the image, and clears it', async () => {
    const { onview, onimage, fileInput } = setup(wide, { scale: 2, offsetX: 5, offsetY: 6 })
    await userEvent.click(screen.getByRole('button', { name: 'Reset' }))
    expect(onview).toHaveBeenLastCalledWith(CENTRED)
    expect(onimage).not.toHaveBeenCalled()

    const opened = vi.spyOn(fileInput, 'click')
    await userEvent.click(screen.getByRole('button', { name: 'Replace' }))
    expect(opened).toHaveBeenCalled()

    await userEvent.click(screen.getByRole('button', { name: 'Clear' }))
    expect(onimage).toHaveBeenLastCalledWith(null)
  })
})
