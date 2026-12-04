import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { CapturePreview } from '../../lib/api/contract.gen'
import { image, preview, video } from '../../lib/capture/fixtures'
import { defaultChoices, type ImageMode, type VideoChoice } from '../../lib/capture/options'
import CaptureMediaOptions from './CaptureMediaOptions.svelte'

function setup(found: CapturePreview, patch: { imageMode?: ImageMode } = {}) {
  const onvideo = vi.fn<(choice: VideoChoice) => void>()
  const onimages = vi.fn<(mode: ImageMode) => void>()
  const choices = defaultChoices(found)
  render(CaptureMediaOptions, { preview: found, video: choices.video, imageMode: patch.imageMode ?? choices.imageMode, onvideo, onimages })
  return { onvideo, onimages }
}

describe('CaptureMediaOptions', () => {
  it('offers every quality with its size, the biggest included, starting on the vault’s', async () => {
    const { onvideo } = setup(preview({ media: [video()] }))
    expect(screen.getByRole('radio', { name: '720p · 40.0 MB' })).toBeChecked()
    await userEvent.click(screen.getByRole('radio', { name: '1080p · 3.5 GB' }))
    expect(onvideo).toHaveBeenLastCalledWith({ kind: 'variant', id: '1080' })
    await userEvent.click(screen.getByRole('radio', { name: /Link to the video/ }))
    expect(onvideo).toHaveBeenLastCalledWith({ kind: 'link' })
    await userEvent.click(screen.getByRole('radio', { name: 'Leave the video out' }))
    expect(onvideo).toHaveBeenLastCalledWith({ kind: 'skip' })
    expect(screen.queryByRole('group', { name: 'Pictures' })).toBeNull()
  })

  it('offers to store a video that has no qualities to pick from, and says what the vault would do', () => {
    setup(preview({ media: [video({ variants: [], defaultVariantId: undefined, estBytes: 0, note: 'Plays only in YouTube’s own player.' })] }))
    expect(screen.getByRole('radio', { name: 'Store the video' })).toBeChecked()
    expect(screen.getByText('Plays only in YouTube’s own player.')).toBeInTheDocument()
  })

  it('asks about a gallery as a gallery', async () => {
    const { onimages } = setup(preview({ media: [image('a'), image('b'), image('c')] }))
    expect(screen.getByRole('radio', { name: 'Store all 3 pictures' })).toBeChecked()
    await userEvent.click(screen.getByRole('radio', { name: 'Store the first picture only' }))
    expect(onimages).toHaveBeenCalledExactlyOnceWith('first')
    expect(screen.queryByRole('group', { name: 'Video' })).toBeNull()
  })

  it('has no "first" to offer for a lone picture', () => {
    setup(preview({ media: [image('a')] }), { imageMode: 'first' })
    expect(screen.getByRole('radio', { name: 'Store the picture' })).toBeChecked()
    expect(screen.queryByRole('radio', { name: 'Store the first picture only' })).toBeNull()
  })
})
