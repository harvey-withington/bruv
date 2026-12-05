// The generic clip pipeline, 100% platform-blind. Takes a ClipResult
// (whatever plugin produced it), downloads the media the user asked for,
// and hands the lot to BRUV, which makes the card: its type, blocks,
// attachments and tag, where it is filed and, when asked, its slide.
//
// Media is downloaded to base64 AT CAPTURE TIME (before queueing) so CDN
// URLs can't rot while a job waits offline: attachments are the durable
// home, never remote links.

import {
  MAX_STORABLE_MEDIA_BYTES,
  type CaptureChoices,
  type ClipJob,
  type ClipMediaKind,
  type ClipResult,
  type ClipperSettings,
  type MediaFallback,
} from './types'
import { createCapture } from './bruv'

function newID(prefix: string): string {
  return `${prefix}-${crypto.randomUUID().slice(0, 8)}`
}

function extFromMime(mime: string, kind: ClipMediaKind): string {
  if (mime.includes('png')) return 'png'
  if (mime.includes('gif')) return 'gif'
  if (mime.includes('webp')) return 'webp'
  if (mime.includes('mp4')) return 'mp4'
  if (mime.includes('webm')) return 'webm'
  return kind === 'video' ? 'mp4' : 'jpg'
}

// Encodes in 3-byte-aligned chunks and joins the pieces, so there is no
// whole-file binary string alongside the result (half the peak memory of
// the old approach). Callers cap sizes at MAX_STORABLE_MEDIA_BYTES first.
async function toBase64(blob: Blob): Promise<string> {
  const buf = new Uint8Array(await blob.arrayBuffer())
  const CHUNK = 3 * 0x4000
  const parts: string[] = []
  for (let i = 0; i < buf.length; i += CHUNK) {
    parts.push(btoa(String.fromCharCode(...buf.subarray(i, i + CHUNK))))
  }
  return parts.join('')
}

class TooLargeError extends Error {}

// downloadMedia fetches one file for storage, refusing anything over the
// storable cap BEFORE buffering it when the server states its size.
async function downloadMedia(url: string): Promise<Blob> {
  const res = await fetch(url)
  if (!res.ok) throw new Error(`HTTP ${res.status}`)
  const declared = Number(res.headers.get('content-length') ?? 0)
  if (declared > MAX_STORABLE_MEDIA_BYTES) {
    void res.body?.cancel()
    throw new TooLargeError()
  }
  const blob = await res.blob()
  if (blob.size > MAX_STORABLE_MEDIA_BYTES) throw new TooLargeError()
  return blob
}

export type BuiltJob = {
  job: ClipJob
  // Media the user asked to STORE that ended up as a platform link — the
  // caller tells the user, never silently.
  fallbacks: MediaFallback[]
}

// buildJob fetches the media the user asked for (plus the avatar) into the
// job so it is fully self-contained. Individual failures drop that item
// (or keep a video as its link), never the clip — and every such downgrade
// is returned in `fallbacks` for the caller to report.
//
// `choices` carries the user's capture-time decisions (or the vault
// defaults when the dialog wasn't shown). Absent = store everything, which
// is what the extension did before capture options existed — and what a
// job queued by an older build still expects. Downloading stays HERE, in
// the logged-in browser: that authenticated context is the extension's
// whole reason to exist, so "store the 3.5 GB rung" means store it.
export async function buildJob(
  clip: ClipResult,
  includeInDeck: boolean,
  choices?: CaptureChoices,
): Promise<BuiltJob> {
  const imageChoice = choices?.images ?? 'all'
  const videoChoice = choices?.video ?? 'store'
  const media: ClipJob['media'] = []
  const linkMedia: NonNullable<ClipJob['linkMedia']> = []
  const fallbacks: MediaFallback[] = []
  let n = 0
  let images = 0
  let videos = 0

  for (const m of clip.media) {
    const isVideo = m.kind === 'video'
    // A chosen rung replaces the plugin's own pick — but only for the FIRST
    // video, since a ladder describes one video and nothing we capture
    // serves two. Counters advance only for items that HAVE a URL, so an
    // unresolved entry can't make "first image only" skip a real one.
    const url = isVideo && videos === 0 && choices?.videoUrl ? choices.videoUrl : m.url
    if (!url) continue
    if (isVideo) videos++
    else images++

    if (isVideo) {
      if (videoChoice === 'skip') continue
      if (videoChoice === 'link') {
        linkMedia.push({ url, kind: 'video' })
        continue
      }
    } else {
      if (imageChoice === 'skip') continue
      if (imageChoice === 'first' && images > 1) continue
      if (imageChoice === 'link') {
        linkMedia.push({ url, kind: 'image' })
        continue
      }
    }

    try {
      const blob = await downloadMedia(url)
      n++
      media.push({
        name: `${clip.platform}-${n}.${extFromMime(blob.type, m.kind)}`,
        base64: await toBase64(blob),
        kind: m.kind,
      })
    } catch (err) {
      // A video that won't download (or is too big to store) is kept as a
      // platform link rather than vanishing (the same rule the server
      // applies) — the slide still plays, it just depends on the
      // platform's CDN. An unreachable image is dropped; text + link still
      // carry the clip. Either way the user is told.
      const reason = err instanceof TooLargeError || err instanceof RangeError ? 'too_large' : 'download_failed'
      fallbacks.push({ kind: m.kind, reason })
      if (isVideo) linkMedia.push({ url, kind: 'video' })
    }
  }

  let avatarBase64: string | undefined
  let avatarName: string | undefined
  if (clip.avatarUrl) {
    try {
      const blob = await downloadMedia(clip.avatarUrl)
      avatarBase64 = await toBase64(blob)
      avatarName = `${clip.platform}-avatar.${extFromMime(blob.type, 'image')}`
    } catch { /* avatar is decoration — never blocks a clip */ }
  }

  const job: ClipJob = {
    id: newID('job'),
    createdAt: new Date().toISOString(),
    clip,
    includeInDeck,
    media,
    linkMedia: linkMedia.length > 0 ? linkMedia : undefined,
    title: choices?.title?.trim() || undefined,
    avatarBase64,
    avatarName,
  }
  return { job, fallbacks }
}

// jobTitle is the title the job's card gets: the user's own, else derived.
export function jobTitle(job: ClipJob): string {
  return job.title?.trim() || cardTitle(job.clip)
}

// cardTitle is the derived title — the capture dialog pre-fills its title
// field with it (and the user's edit wins, via ClipJob.title).
export function cardTitle(clip: ClipResult): string {
  const who = clip.handle || clip.author || clip.platform
  const text = clip.text.replace(/\s+/g, ' ').trim()
  return text ? `${who}: ${text.slice(0, 60)}${text.length > 60 ? '…' : ''}` : who
}

export type ClipOutcome = { cardID: string; slideAppended: boolean; pinFailed: boolean }

// executeJob sends one job to BRUV. The server makes the card and
// everything on it in one step, and once only for a job, so a job that
// fails, or whose answer is lost, can simply be sent again.
export async function executeJob(s: ClipperSettings, job: ClipJob): Promise<ClipOutcome> {
  const result = await createCapture(s, job)
  return { cardID: result.cardId, slideAppended: result.slideAppended, pinFailed: result.pinFailed === true }
}
