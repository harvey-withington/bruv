<script lang="ts">
  import type { PostParts } from '../../lib/slides/resolve'
  import SlideMedia from './SlideMedia.svelte'

  // A post laid out as a post: who wrote it and the platform's mark, the
  // text, the media, then the date. The skin (colours, font) is the
  // template's, given by the renderer as custom properties.
  interface Props {
    parts: PostParts
    /** The platform's mark as a 24-unit path; null for none. */
    glyph: string | null
    mediaUrl: (value: string) => string | undefined
    picture: number
    onadvance: () => void
  }
  let { parts, glyph, mediaUrl, picture, onadvance }: Props = $props()

  const avatar = $derived(parts.avatar ? mediaUrl(parts.avatar.value) : undefined)
</script>

<div class="card">
  <div class="header">
    {#if avatar}<img class="avatar" src={avatar} alt="" />{/if}
    <div class="who">
      {#if parts.name}<span class="name">{parts.name.value}</span>{/if}
      {#if parts.handle}<span class="handle">{parts.handle.value}</span>{/if}
    </div>
    {#if glyph}
      <svg class="glyph" viewBox="0 0 24 24" aria-hidden="true"><path fill="currentColor" d={glyph} /></svg>
    {/if}
  </div>
  {#each parts.body as item, at (at)}
    <p class="text" data-fit-text>{item.value}</p>
  {/each}
  {#each parts.media as item, at (at)}
    <SlideMedia {item} {mediaUrl} {picture} {onadvance} carded />
  {/each}
  {#each parts.footer as item, at (at)}
    <p class="footer">{item.value}</p>
  {/each}
</div>

<style>
  .card {
    max-width: 672px;
    margin: 0 auto;
    padding: 26px 29px;
    background: var(--card-bg);
    border: 1px solid var(--card-border);
    border-radius: 16px;
    box-shadow: 0 20px 60px var(--slide-shadow);
    color: var(--card-fg);
    font-family: var(--card-font);
    text-align: left;
  }
  .header {
    display: flex;
    align-items: center;
    gap: 12px;
  }
  .avatar {
    flex: none;
    width: 48px;
    height: 48px;
    border-radius: 50%;
    object-fit: cover;
  }
  .who {
    display: flex;
    flex-direction: column;
    min-width: 0;
  }
  .name {
    font-size: 17px;
    font-weight: 700;
    overflow-wrap: anywhere;
  }
  .handle {
    color: var(--card-muted);
    font-size: 15px;
    overflow-wrap: anywhere;
  }
  .glyph {
    flex: none;
    width: 26px;
    height: 26px;
    margin-left: auto;
    color: var(--card-accent);
  }
  .text {
    margin: 16px 0 0;
    font-size: 28px;
    line-height: 1.4;
    overflow-wrap: anywhere;
    white-space: pre-wrap;
  }
  .footer {
    margin: 16px 0 0;
    color: var(--card-muted);
    font-size: 15px;
  }
</style>
