// An image as an icon: a file is checked and decoded, placed by the user
// in a square frame (pan and scale), and what the frame shows is baked to
// a small PNG data: URL that is stored as the icon value itself
// (lib/iconValue.ts). No file is kept.
//
// The placing is plain arithmetic and tested as such. Decoding and
// drawing need a real browser; they sit behind loadImageFile,
// loadImageUrl and bakeIcon, which a component test stubs.

/** The stored image's side: sharp at the largest size an icon is drawn, small as base64. */
export const ICON_RASTER_SIZE = 64
/** The side of the frame the user places the image in, in CSS pixels. */
export const EDITOR_FRAME = 180
/** Anything bigger is not an icon. */
export const MAX_UPLOAD_BYTES = 1024 * 1024
export const ACCEPTED_IMAGE_TYPES: readonly string[] = ['image/png', 'image/jpeg', 'image/webp', 'image/gif', 'image/svg+xml']

export const MIN_SCALE = 0.2
export const MAX_SCALE = 3

/** Why an image was turned away; each has a string `icon.image_error.<failure>`. */
export type ImageFailure = 'too_large' | 'unsupported' | 'failed'

export class ImageIconError extends Error {
  constructor(readonly failure: ImageFailure) {
    super(failure)
  }
}

/** The failure to tell the user about, whatever was thrown. */
export function failureOf(error: unknown): ImageFailure {
  return error instanceof ImageIconError ? error.failure : 'failed'
}

/** A decoded image, at its own size. */
export interface LoadedImage {
  src: string
  width: number
  height: number
  /** What a canvas draws from. */
  element: CanvasImageSource
}

/** How the image sits in the frame. */
export interface ImageView {
  /** 1 fits the whole image in the frame; more zooms in. */
  scale: number
  /** How far the image's centre is from the frame's, in frame pixels. */
  offsetX: number
  offsetY: number
}

export const CENTRED: ImageView = { scale: 1, offsetX: 0, offsetY: 0 }

export interface Box {
  left: number
  top: number
  width: number
  height: number
}

/** Why a file cannot be an icon, or null when it can be tried. */
export function checkImageFile(file: { size: number; type: string }): ImageFailure | null {
  if (!ACCEPTED_IMAGE_TYPES.includes(file.type)) return 'unsupported'
  if (file.size > MAX_UPLOAD_BYTES) return 'too_large'
  return null
}

/**
 * Where the image lies in a square frame of side `frame`, in the frame's
 * own pixels. The editor shows this and bakeIcon draws it, so what is
 * seen is what is stored.
 */
export function placeImage(image: { width: number; height: number }, view: ImageView, frame: number): Box {
  const fit = Math.min(frame / image.width, frame / image.height)
  const width = image.width * fit * view.scale
  const height = image.height * fit * view.scale
  return { left: frame / 2 + view.offsetX - width / 2, top: frame / 2 + view.offsetY - height / 2, width, height }
}

/** What a frame of side `frame` shows, as a PNG data: URL of ICON_RASTER_SIZE square. */
export function bakeIcon(image: LoadedImage, view: ImageView, frame: number = EDITOR_FRAME): string {
  const canvas = document.createElement('canvas')
  canvas.width = ICON_RASTER_SIZE
  canvas.height = ICON_RASTER_SIZE
  const context = canvas.getContext('2d')
  if (!context) throw new ImageIconError('failed')
  const box = placeImage(image, view, frame)
  const toCanvas = ICON_RASTER_SIZE / frame
  context.imageSmoothingEnabled = true
  context.imageSmoothingQuality = 'high'
  context.drawImage(image.element, box.left * toCanvas, box.top * toCanvas, box.width * toCanvas, box.height * toCanvas)
  return canvas.toDataURL('image/png')
}

/** Decodes an image from a URL (a data: URL, for a stored icon). */
export function loadImageUrl(src: string): Promise<LoadedImage> {
  return new Promise((resolve, reject) => {
    const element = new Image()
    element.onload = () => {
      // An SVG with no size of its own decodes to nothing that can be placed.
      if (element.naturalWidth > 0 && element.naturalHeight > 0) resolve({ src, width: element.naturalWidth, height: element.naturalHeight, element })
      else reject(new ImageIconError('failed'))
    }
    element.onerror = () => reject(new ImageIconError('failed'))
    element.src = src
  })
}

/** Checks and decodes a file the user chose, dropped or pasted. Rejects with an ImageIconError. */
export async function loadImageFile(file: File): Promise<LoadedImage> {
  const failure = checkImageFile(file)
  if (failure) throw new ImageIconError(failure)
  return loadImageUrl(await readAsDataUrl(file))
}

function readAsDataUrl(file: File): Promise<string> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader()
    reader.onload = () => (typeof reader.result === 'string' ? resolve(reader.result) : reject(new ImageIconError('failed')))
    reader.onerror = () => reject(new ImageIconError('failed'))
    reader.readAsDataURL(file)
  })
}
