// What the capture tests share: a post as a preview describes it, the
// vault's preferences, and a vault whose backend answers for both.
import { vi } from 'vitest'
import type { CaptureMediaPreview, CapturePrefs, CapturePreview, CaptureResult, PendingCapture, RepoApi } from '../api/contract.gen'
import { mockBackend } from '../api/mock'
import { VaultStore } from '../vault.svelte'

export const POST = 'https://x.com/egg/status/1'

export const prefs = (patch: Partial<CapturePrefs> = {}): CapturePrefs => ({ videoMode: 'fit', videoBudgetMB: 50, imageMode: 'all', askMode: 'triggers', triggers: { videoOverMB: 50, galleryOverCount: 8, unsupportedUrl: true, blocked: true, pinMayReject: true }, ...patch })

const MB = 1024 * 1024
export const video = (patch: Partial<CaptureMediaPreview> = {}): CaptureMediaPreview => ({
  kind: 'video',
  url: 'https://video.test/720.mp4',
  variants: [
    { id: '360', label: '360p', url: 'https://video.test/360.mp4', estBytes: 8 * MB },
    { id: '720', label: '720p', url: 'https://video.test/720.mp4', estBytes: 40 * MB },
    { id: '1080', label: '1080p', url: 'https://video.test/1080.mp4', estBytes: 3.5 * 1024 * MB },
  ],
  defaultVariantId: '720',
  ...patch,
})
export const image = (name: string): CaptureMediaPreview => ({ kind: 'image', url: `https://img.test/${name}.jpg` })

export const preview = (patch: Partial<CapturePreview> = {}): CapturePreview => ({ url: POST, platform: 'twitter', supported: true, blocked: false, title: 'Egg on launch day', author: 'Good Egg', handle: '@egg', text: 'We are live.', media: [], prefs: prefs(), shouldAsk: false, askReasons: [], ...patch })

export const captured = (patch: Partial<CaptureResult> = {}): CaptureResult => ({ cardId: 'c9', slideAppended: false, platform: 'twitter', pending: false, mediaNotes: [], ...patch })

export const pendingClip = (cardId: string, patch: Partial<PendingCapture> = {}): PendingCapture => ({ cardId, title: `Clip ${cardId}`, url: `https://x.com/egg/status/${cardId}`, platform: 'twitter', ...patch })

/** A vault that previews every address as `found`, captures it, and holds the clips and preferences given. */
export function captureVault(found: CapturePreview = preview(), repo: Partial<RepoApi> = {}, start: { pending?: PendingCapture[]; prefs?: CapturePrefs } = {}) {
  const held = { pending: start.pending ?? [], prefs: start.prefs ?? prefs() }
  const getCapturePreview = vi.fn<RepoApi['getCapturePreview']>(async (url) => ({ ...found, url }))
  const createCapture = vi.fn<RepoApi['createCapture']>(async () => captured())
  const listPendingCaptures = vi.fn<RepoApi['listPendingCaptures']>(async () => held.pending)
  const updateCaptureFromSource = vi.fn<RepoApi['updateCaptureFromSource']>(async (cardId) => {
    held.pending = held.pending.filter((clip) => clip.cardId !== cardId)
    return captured({ cardId })
  })
  const getCapturePrefs = vi.fn<RepoApi['getCapturePrefs']>(async () => held.prefs)
  const updateCapturePrefs = vi.fn<RepoApi['updateCapturePrefs']>(async (next) => (held.prefs = next))
  const backend = mockBackend({ repo: { getCapturePreview, createCapture, listPendingCaptures, updateCaptureFromSource, getCapturePrefs, updateCapturePrefs, ...repo } })
  const vault = new VaultStore('r1', backend.repo('r1'))
  return { vault, backend, held, getCapturePreview, createCapture, listPendingCaptures, updateCaptureFromSource, getCapturePrefs, updateCapturePrefs }
}
