<script lang="ts">
  import { embedUrl, splitMedia } from '../../lib/slides/deck'
  import type { SlideItem } from '../../lib/slides/resolve'
  import { t } from '../../lib/i18n'

  // A slide's picture, gallery or video. A gallery shows one picture at
  // a time and the picture itself steps to the next; a video rests on
  // its first frame, as on the output, where the presenter starts it.
  interface Props {
    item: SlideItem
    /** An address to show a media value with; undefined while it has none. */
    mediaUrl: (value: string) => string | undefined
    /** Which picture of a gallery is up. */
    picture: number
    onadvance: () => void
    /** Inside a post card, where media runs the card's width. */
    carded?: boolean
  }
  let { item, mediaUrl, picture, onadvance, carded = false }: Props = $props()

  const embed = $derived(embedUrl(item.value))
  const values = $derived(splitMedia(item.value))
  const gallery = $derived(item.type === 'image' && values.length > 1)
  const at = $derived(gallery ? picture % values.length : 0)
  const src = $derived(mediaUrl(values[at] ?? item.value))
</script>

{#if embed}
  <iframe class="media embed" class:carded src={embed} title={t('slide.embedded_video')} allow="autoplay; encrypted-media; picture-in-picture" allowfullscreen></iframe>
{:else if gallery}
  <button class="gallery" type="button" title={t('slide.next_picture')} aria-label={t('slide.next_picture')} onclick={onadvance}>
    {#if src}<img class="media" class:carded {src} alt="" />{/if}
    <span class="count">{at + 1}/{values.length}</span>
  </button>
{:else if src && item.type === 'video'}
  <video class="media" class:carded {src} playsinline preload="auto" muted><track kind="captions" /></video>
{:else if src}
  <img class="media" class:carded {src} alt="" />
{:else if !carded}
  <div class="missing">{item.value}</div>
{/if}

<style>
  .media {
    max-width: 100%;
    max-height: 500px;
    border-radius: 8px;
    box-shadow: 0 20px 50px var(--slide-shadow);
  }
  .media.carded {
    width: 100%;
    max-height: 430px;
    margin-top: 16px;
    object-fit: contain;
    background: var(--slide-card-bg);
    border: 1px solid var(--card-border);
    border-radius: 12px;
    box-shadow: none;
  }
  .embed {
    width: 100%;
    aspect-ratio: 16 / 9;
    border: 0;
  }
  .gallery {
    position: relative;
    display: block;
    width: 100%;
    padding: 0;
    background: none;
    border: 0;
    color: inherit;
    font: inherit;
    cursor: pointer;
  }
  .count {
    position: absolute;
    top: 10px;
    right: 10px;
    padding: 2px 9px;
    background: var(--slide-scrim);
    border-radius: 999px;
    color: var(--slide-fg);
    font-size: 12px;
    font-weight: 600;
    pointer-events: none;
  }
  .missing {
    padding: 48px;
    border: 1px dashed color-mix(in srgb, var(--slide-fg) 30%, transparent);
    border-radius: 8px;
    font-size: 19px;
    opacity: 0.5;
    overflow-wrap: anywhere;
  }
</style>
