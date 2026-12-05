import { beforeEach, describe, expect, it, vi } from 'vitest'
import { installChrome, installFetch } from '../testing/chrome'
import { clip, job, settings } from '../testing/fixtures'
import { buildJob, cardTitle, executeJob, jobTitle } from './clip'
import { MAX_STORABLE_MEDIA_BYTES, type CaptureChoices, type ClipMedia } from './types'

const image = (n: number): ClipMedia => ({ url: `https://cdn/img${n}.jpg`, kind: 'image' })
const video: ClipMedia = { url: 'https://cdn/v-small.mp4', kind: 'video' }

const choices = (patch: Partial<CaptureChoices> = {}): CaptureChoices => ({ title: '', includeInDeck: false, video: 'store', videoUrl: '', images: 'all', ...patch })

/** A `fetch` that serves every media address, except the ones `missing` names. */
function media(missing: string[] = [], declared: Record<string, number> = {}): string[] {
  const asked: string[] = []
  vi.stubGlobal('fetch', async (url: string): Promise<Response> => {
    asked.push(url)
    if (missing.includes(url)) return new Response(null, { status: 404 })
    const type = url.endsWith('.mp4') ? 'video/mp4' : url.endsWith('.png') ? 'image/png' : 'image/jpeg'
    const headers: Record<string, string> = { 'Content-Type': type }
    if (declared[url]) headers['Content-Length'] = String(declared[url])
    return new Response(new Blob(['abc'], { type }), { headers })
  })
  return asked
}

beforeEach(() => {
  installChrome()
})

describe('buildJob', () => {
  it('downloads every picture, the video and the avatar into the job', async () => {
    media()
    const { job: built, fallbacks } = await buildJob(clip({ media: [image(1), video, image(2)], avatarUrl: 'https://cdn/ada.png' }), true)
    expect(built.media).toEqual([
      { name: 'twitter-1.jpg', base64: 'YWJj', kind: 'image' },
      { name: 'twitter-2.mp4', base64: 'YWJj', kind: 'video' },
      { name: 'twitter-3.jpg', base64: 'YWJj', kind: 'image' },
    ])
    expect(built).toMatchObject({ includeInDeck: true, avatarName: 'twitter-avatar.png', avatarBase64: 'YWJj' })
    expect(built.linkMedia).toBeUndefined()
    expect(fallbacks).toEqual([])
  })

  it('keeps only what the user chose: the first picture, the video as a link', async () => {
    const asked = media()
    const { job: built } = await buildJob(clip({ media: [image(1), image(2), video] }), false, choices({ images: 'first', video: 'link', title: '  My title ' }))
    expect(built.media.map((file) => file.name)).toEqual(['twitter-1.jpg'])
    expect(built.linkMedia).toEqual([{ url: video.url, kind: 'video' }])
    expect(built.title).toBe('My title')
    expect(asked).toEqual(['https://cdn/img1.jpg'])
  })

  it('skips media the user chose to leave out, and links pictures when asked', async () => {
    const asked = media()
    const skipped = await buildJob(clip({ media: [image(1), video] }), false, choices({ images: 'skip', video: 'skip' }))
    expect(skipped.job.media).toEqual([])
    expect(skipped.job.linkMedia).toBeUndefined()
    const linked = await buildJob(clip({ media: [image(1)] }), false, choices({ images: 'link' }))
    expect(linked.job.linkMedia).toEqual([{ url: 'https://cdn/img1.jpg', kind: 'image' }])
    expect(asked).toEqual([])
  })

  it('takes the quality the user picked for the first video', async () => {
    const asked = media()
    await buildJob(clip({ media: [video] }), false, choices({ videoUrl: 'https://cdn/v-big.mp4' }))
    expect(asked).toEqual(['https://cdn/v-big.mp4'])
  })

  it('keeps a video that won’t download as its link, drops a picture, and says so for both', async () => {
    media([video.url, 'https://cdn/img1.jpg'])
    const { job: built, fallbacks } = await buildJob(clip({ media: [image(1), video] }), false)
    expect(built.media).toEqual([])
    expect(built.linkMedia).toEqual([{ url: video.url, kind: 'video' }])
    expect(fallbacks).toEqual([{ kind: 'image', reason: 'download_failed' }, { kind: 'video', reason: 'download_failed' }])
  })

  it('links a video the server says is too large to store, without downloading it', async () => {
    media([], { [video.url]: MAX_STORABLE_MEDIA_BYTES + 1 })
    const { job: built, fallbacks } = await buildJob(clip({ media: [video] }), false)
    expect(built.media).toEqual([])
    expect(built.linkMedia).toEqual([{ url: video.url, kind: 'video' }])
    expect(fallbacks).toEqual([{ kind: 'video', reason: 'too_large' }])
  })

  it('never fails a clip for want of its avatar', async () => {
    media(['https://cdn/ada.png'])
    const { job: built, fallbacks } = await buildJob(clip({ avatarUrl: 'https://cdn/ada.png' }), false)
    expect(built.avatarBase64).toBeUndefined()
    expect(fallbacks).toEqual([])
  })
})

describe('titles', () => {
  it('derives a title from who wrote the post and how it starts', () => {
    expect(cardTitle(clip())).toBe('@ada: Notes on the analytical engine')
    expect(cardTitle(clip({ handle: undefined, text: '' }))).toBe('Ada')
    expect(cardTitle(clip({ text: 'x'.repeat(80) }))).toBe(`@ada: ${'x'.repeat(60)}…`)
  })

  it('prefers the title the user typed', () => {
    expect(jobTitle(job({ title: ' Mine ' }))).toBe('Mine')
    expect(jobTitle(job())).toBe('@ada: Notes on the analytical engine')
  })
})

describe('executeJob', () => {
  it('sends the job and says what became of it', async () => {
    installFetch(() => ({ body: { cardId: 'c1', slideAppended: true, pending: false, pinFailed: true, pinError: 'that category takes other types' } }))
    expect(await executeJob(settings(), job())).toEqual({ cardID: 'c1', slideAppended: true, pinFailed: true })
  })
})
