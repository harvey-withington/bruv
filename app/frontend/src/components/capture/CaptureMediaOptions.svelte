<script lang="ts">
  import type { CapturePreview } from '../../lib/api/contract.gen'
  import { imagesOf, sizeText, videoOf, type ImageMode, type VideoChoice } from '../../lib/capture/options'
  import { t } from '../../lib/i18n'
  import RadioRows, { type RadioRow } from '../RadioRows.svelte'

  // What to keep of a post's media: every video quality the platform
  // offers with its size, the biggest included, and what to do with the
  // pictures. BRUV selects what the vault's preferences say; the user decides.
  interface Props {
    preview: CapturePreview
    video: VideoChoice | null
    imageMode: ImageMode | null
    onvideo: (choice: VideoChoice) => void
    onimages: (mode: ImageMode) => void
    disabled?: boolean
  }
  let { preview, video, imageMode, onvideo, onimages, disabled = false }: Props = $props()

  const item = $derived(videoOf(preview))
  const images = $derived(imagesOf(preview))

  const VARIANT = 'v:'
  const videoValue = $derived(!video ? '' : video.kind === 'variant' ? VARIANT + video.id : video.kind)

  function sized(label: string, bytes: number | undefined): string {
    const size = sizeText(bytes)
    return size ? t('capture.video.sized', { label, size }) : label
  }

  const videoRows = $derived.by((): RadioRow[] => {
    if (!item) return []
    const qualities = item.variants ?? []
    // No qualities from the platform: it is still store or don't, with nothing to pick between.
    const stored = qualities.length > 0 ? qualities.map((variant) => ({ value: VARIANT + variant.id, label: sized(variant.label, variant.estBytes) })) : [{ value: VARIANT, label: sized(t('capture.video.store'), item.estBytes) }]
    return [...stored, { value: 'link', label: t('capture.video.link'), hint: t('capture.video.link_hint') }, { value: 'skip', label: t('capture.video.skip') }]
  })

  function chooseVideo(value: string): void {
    if (value === 'link' || value === 'skip') onvideo({ kind: value })
    else onvideo({ kind: 'variant', id: value.slice(VARIANT.length) })
  }

  // A lone picture has no "first" to tell from "all".
  const imageValue = $derived(!imageMode || (imageMode === 'first' && images.length === 1) ? 'all' : imageMode)

  const imageRows = $derived.by((): RadioRow[] => {
    const stored = images.length > 1 ? [{ value: 'all', label: t('capture.images.all', { count: images.length }) }, { value: 'first', label: t('capture.images.first') }] : [{ value: 'all', label: t('capture.images.store') }]
    return [...stored, { value: 'link', label: t('capture.images.link'), hint: t('capture.images.link_hint') }, { value: 'skip', label: t('capture.images.skip') }]
  })
</script>

{#if item}
  <RadioRows legend={t('capture.video.title')} rows={videoRows} value={videoValue} onchange={chooseVideo} {disabled} />
  {#if item.note}<p class="form-hint">{item.note}</p>{/if}
{/if}
{#if images.length > 0}
  <RadioRows legend={t('capture.images.title')} rows={imageRows} value={imageValue} onchange={(value) => onimages(value as ImageMode)} {disabled} />
{/if}
