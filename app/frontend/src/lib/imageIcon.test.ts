import { afterEach, describe, expect, it, vi } from 'vitest'
import { bakeIcon, CENTRED, checkImageFile, EDITOR_FRAME, failureOf, ICON_RASTER_SIZE, ImageIconError, loadImageFile, loadImageUrl, MAX_UPLOAD_BYTES, placeImage, type LoadedImage } from './imageIcon'

afterEach(() => {
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
})

/** A stand-in for the browser's Image: decodes to the given size, or fails. */
function stubImage(width: number, height: number, fails = false): void {
  class FakeImage {
    onload: (() => void) | null = null
    onerror: (() => void) | null = null
    naturalWidth = width
    naturalHeight = height
    set src(_: string) {
      queueMicrotask(() => (fails ? this.onerror?.() : this.onload?.()))
    }
  }
  vi.stubGlobal('Image', FakeImage)
}

const png = (bytes = 4) => new File([new Uint8Array(bytes)], 'logo.png', { type: 'image/png' })

describe('checkImageFile', () => {
  it('takes PNG, JPEG, WebP, GIF and SVG up to 1 MB', () => {
    for (const type of ['image/png', 'image/jpeg', 'image/webp', 'image/gif', 'image/svg+xml']) expect(checkImageFile({ type, size: MAX_UPLOAD_BYTES })).toBeNull()
  })

  it('turns away other types, and files over 1 MB', () => {
    expect(checkImageFile({ type: 'application/pdf', size: 10 })).toBe('unsupported')
    expect(checkImageFile({ type: 'image/bmp', size: 10 })).toBe('unsupported')
    expect(checkImageFile({ type: 'image/png', size: MAX_UPLOAD_BYTES + 1 })).toBe('too_large')
  })
})

describe('placeImage', () => {
  it('fits a wide image to the frame, centred', () => {
    expect(placeImage({ width: 400, height: 200 }, CENTRED, 180)).toEqual({ left: 0, top: 45, width: 180, height: 90 })
  })

  it('fits a tall image to the frame, centred', () => {
    expect(placeImage({ width: 100, height: 200 }, CENTRED, 180)).toEqual({ left: 45, top: 0, width: 90, height: 180 })
  })

  it('scales about the centre and moves by the offset', () => {
    expect(placeImage({ width: 100, height: 100 }, { scale: 2, offsetX: 10, offsetY: -20 }, 180)).toEqual({ left: -80, top: -110, width: 360, height: 360 })
  })
})

describe('bakeIcon', () => {
  const image: LoadedImage = { src: 'data:image/png;base64,AAAA', width: 400, height: 200, element: document.createElement('img') }

  it('draws what the frame shows onto a 64 pixel square and returns it as a PNG', () => {
    const drawImage = vi.fn()
    const context = { drawImage } as unknown as CanvasRenderingContext2D
    vi.spyOn(HTMLCanvasElement.prototype, 'getContext').mockReturnValue(context as never)
    const toDataURL = vi.spyOn(HTMLCanvasElement.prototype, 'toDataURL').mockReturnValue('data:image/png;base64,BAKED')

    expect(bakeIcon(image, { scale: 1, offsetX: 45, offsetY: 0 })).toBe('data:image/png;base64,BAKED')
    expect(toDataURL).toHaveBeenCalledWith('image/png')
    const [drawn, ...box] = drawImage.mock.lastCall!
    expect(drawn).toBe(image.element)
    // In the 180 frame the image is at 45,45 and 180 by 90; the canvas is 64/180 of that.
    const ratio = ICON_RASTER_SIZE / EDITOR_FRAME
    expect(box).toEqual([45 * ratio, 45 * ratio, 180 * ratio, 90 * ratio])
  })

  it('fails as an image error where there is no canvas', () => {
    vi.spyOn(HTMLCanvasElement.prototype, 'getContext').mockReturnValue(null)
    expect(() => bakeIcon(image, CENTRED)).toThrow(ImageIconError)
  })
})

describe('loading', () => {
  it('decodes a URL to an image with its own size', async () => {
    stubImage(128, 64)
    expect(await loadImageUrl('data:image/png;base64,AAAA')).toMatchObject({ src: 'data:image/png;base64,AAAA', width: 128, height: 64 })
  })

  it('fails for an image that does not decode, or decodes to no size', async () => {
    stubImage(10, 10, true)
    await expect(loadImageUrl('data:nope')).rejects.toMatchObject({ failure: 'failed' })
    stubImage(0, 0)
    await expect(loadImageUrl('data:image/svg+xml,')).rejects.toMatchObject({ failure: 'failed' })
  })

  it('reads a file into a data: URL and decodes it', async () => {
    stubImage(32, 32)
    const image = await loadImageFile(png())
    expect(image.src).toMatch(/^data:image\/png;base64,/)
    expect(image.width).toBe(32)
  })

  it('turns a file away before reading it', async () => {
    await expect(loadImageFile(new File(['x'], 'notes.txt', { type: 'text/plain' }))).rejects.toMatchObject({ failure: 'unsupported' })
    await expect(loadImageFile(png(MAX_UPLOAD_BYTES + 1))).rejects.toMatchObject({ failure: 'too_large' })
  })
})

describe('failureOf', () => {
  it('names the failure of an image error, and calls anything else a plain failure', () => {
    expect(failureOf(new ImageIconError('too_large'))).toBe('too_large')
    expect(failureOf(new Error('boom'))).toBe('failed')
    expect(failureOf('boom')).toBe('failed')
  })
})
