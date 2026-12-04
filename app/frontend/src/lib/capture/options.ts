// What the user chose for one capture, and what of it is sent.
//
// Capture never decides in silence: which video quality, whether a
// gallery is stored whole, where the card is filed. The choices start
// from the vault's preferences applied to the post in hand, and only
// what the post actually has is sent.
import type { CaptureMediaPreview, CaptureOptions, CapturePreview, CaptureResult } from '../api/contract.gen'
import { formatSize } from '../files'
import { t } from '../i18n'

export const VIDEO_MODES = ['fit', 'best', 'smallest', 'link', 'skip'] as const
export const IMAGE_MODES = ['all', 'first', 'link', 'skip'] as const
export const ASK_MODES = ['always', 'triggers', 'never'] as const
export type ImageMode = (typeof IMAGE_MODES)[number]

/** Files the card wherever the deck's own card is filed. */
export const WITH_DECK = '__deck__'

/**
 * What to do with the post's video. A variant with no id means "store
 * it, as the platform gives it": the post offered no qualities to pick from.
 */
export type VideoChoice = { kind: 'variant'; id: string } | { kind: 'link' } | { kind: 'skip' }

export interface CaptureChoices {
  title: string
  /** null when the post has no video. */
  video: VideoChoice | null
  /** null when the post has no pictures. */
  imageMode: ImageMode | null
}

/** A slide deck a capture can add its post to. */
export interface DeckTarget {
  cardId: string
  blockId: string
  /** The deck's card, by name. */
  title: string
}

/** Where a capture goes. */
export interface CaptureTarget {
  /** "" leaves the card unfiled. */
  categoryId: string
  deck: DeckTarget | null
}

export const videoOf = (preview: CapturePreview): CaptureMediaPreview | null => preview.media.find((media) => media.kind === 'video') ?? null
export const imagesOf = (preview: CapturePreview): CaptureMediaPreview[] => preview.media.filter((media) => media.kind === 'image')

const isImageMode = (mode: string | undefined): mode is ImageMode => (IMAGE_MODES as readonly string[]).includes(mode ?? '')

function defaultVideo(video: CaptureMediaPreview, mode: string | undefined): VideoChoice {
  if (mode === 'skip' || mode === 'link') return { kind: mode }
  if (!video.variants?.length) return { kind: 'variant', id: '' }
  // No default among the qualities on offer means none fits the budget: that is a link, not "the biggest anyway".
  return video.defaultVariantId ? { kind: 'variant', id: video.defaultVariantId } : { kind: 'link' }
}

/** The vault's preferences applied to this post: what the dialog opens on. */
export function defaultChoices(preview: CapturePreview): CaptureChoices {
  const video = videoOf(preview)
  return {
    title: preview.title,
    video: video ? defaultVideo(video, preview.prefs.videoMode) : null,
    imageMode: imagesOf(preview).length === 0 ? null : isImageMode(preview.prefs.imageMode) ? preview.prefs.imageMode : 'all',
  }
}

/** The target alone as options: what a capture nobody was asked about sends. */
export function targetOptions(target: CaptureTarget): CaptureOptions {
  return { includeInDeck: target.deck !== null, deckCardID: target.deck?.cardId ?? '', deckBlockID: target.deck?.blockId ?? '', categoryID: target.categoryId }
}

/**
 * The choices as the options the server takes. The title goes only when
 * it was changed, and a mode only for media the post has; what is left
 * out falls back to the vault's preferences.
 */
export function captureOptions(target: CaptureTarget, choices: CaptureChoices, preview: CapturePreview): CaptureOptions {
  const options = targetOptions(target)
  const title = choices.title.trim()
  if (title && title !== preview.title.trim()) options.title = title
  if (choices.video?.kind === 'variant') {
    // A quality the user picked must win over a preference of link or skip, so "store it" is said outright.
    options.videoMode = 'fit'
    if (choices.video.id) options.videoVariantId = choices.video.id
  } else if (choices.video) {
    options.videoMode = choices.video.kind
  }
  if (choices.imageMode) options.imageMode = choices.imageMode
  return options
}

const PLATFORMS = ['twitter', 'reddit', 'truthsocial', 'youtube']

/** A platform by the name people know it by; its id when BRUV has no name for it. */
export const platformName = (id: string): string => (PLATFORMS.includes(id) ? t(`capture.platform.${id}`) : id)

/** A size as a person reads it; nothing when it isn't known. */
export const sizeText = (bytes: number | undefined): string => (bytes && bytes > 0 ? formatSize(bytes) : '')

const REASONS = ['unsupported', 'blocked', 'video_large', 'gallery_large']

/** Why the vault wants the user asked about this post, a sentence for each reason it knows. */
export function askReasons(preview: CapturePreview): string[] {
  return [...new Set(preview.askReasons)].filter((reason) => REASONS.includes(reason)).map((reason) => t(`capture.why.${reason}`))
}

/**
 * What the user must hear after a capture: each a case where BRUV did
 * something other than what was asked.
 */
export function captureWarnings(result: CaptureResult, options: CaptureOptions): string[] {
  const warnings: string[] = []
  if (result.pinFailed) warnings.push(t('capture.warning.unfiled', { error: result.pinError ?? '' }))
  warnings.push(...result.mediaNotes)
  if (!result.pending && options.includeInDeck && !result.slideAppended) warnings.push(t('capture.warning.no_slide'))
  return warnings
}

export interface SharedPost {
  title: string
  text: string
  url: string
}

/**
 * What another app shared, with the address found. Several apps put the
 * link in the text ("Check this out https://…"), so with no address
 * given the first one in the text is lifted out of it.
 */
export function sharedPost(title: string, text: string, url: string): SharedPost {
  if (url.trim()) return { title, text, url: url.trim() }
  const found = /https?:\/\/\S+/.exec(text)
  if (!found) return { title, text, url: '' }
  return { title, text: text.replace(found[0], '').replace(/\s{2,}/g, ' ').trim(), url: found[0].replace(/[)\].,!?'"]+$/, '') }
}

/** What was shared, read from the address the installed app was opened at; null when it wasn't a share. */
export function sharedFromLocation(location: Pick<Location, 'pathname' | 'search'>): SharedPost | null {
  if (location.pathname !== '/share') return null
  const params = new URLSearchParams(location.search)
  const shared = sharedPost(params.get('title') ?? '', params.get('text') ?? '', params.get('url') ?? '')
  return shared.url || shared.text || shared.title ? shared : null
}

/** A plain card's description for a share BRUV can't capture: the address, then what came with it. */
export function linkDescription(shared: SharedPost): string {
  return [shared.url, shared.text].filter((part, at, parts) => part && parts.indexOf(part) === at).join('\n\n')
}
