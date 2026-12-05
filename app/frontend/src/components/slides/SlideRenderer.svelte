<script lang="ts">
  import { untrack } from 'svelte'
  import type { Card, TemplatePrefs } from '../../lib/api/contract.gen'
  import type { DeckSlide, DeckTheme } from '../../lib/slides/deck'
  import { STAGE_HEIGHT, STAGE_WIDTH, fitContent, scaleToFrame } from '../../lib/slides/fit'
  import { platformGlyph, postParts, slideItems, slideTemplate } from '../../lib/slides/resolve'
  import SlideMedia from './SlideMedia.svelte'
  import SlidePostCard from './SlidePostCard.svelte'

  // A slide as the output shows it, in whatever frame it is given. One
  // renderer for every template: the template says which fields are
  // shown and the role each plays, and this draws the roles. The output
  // page (remote/present.html) draws the same roles the same way.
  interface Props {
    slide: DeckSlide
    /** The card the slide is bound to, once it has been read. */
    card?: Card
    theme?: DeckTheme
    prefs?: TemplatePrefs
    /** An address to show a media value with; undefined while it has none. */
    mediaUrl: (value: string) => string | undefined
    /** Told when the slide has more on it than fits, or stops having. */
    onoverflow?: (overflowing: boolean) => void
  }
  let { slide, card, theme, prefs, mediaUrl, onoverflow }: Props = $props()

  const shown = $derived(slideTemplate(slide, card, prefs))
  const items = $derived(slideItems(slide, shown, card))
  const scroll = $derived(slide.overflow === 'scroll')

  let picture = $state(0)
  $effect(() => {
    void slide.id
    untrack(() => (picture = 0))
  })

  // The deck's theme first, then the template's skin; app.css holds what is left.
  const look = $derived(
    Object.entries({
      '--slide-bg': theme?.transparent ? 'transparent' : theme?.backgroundColor,
      '--slide-fg': theme?.textColor,
      '--slide-accent': theme?.accentColor,
      '--slide-font': theme?.fontFamily,
      '--slide-enter-ms': `${shown.durationMs}ms`,
      '--card-bg': shown.card?.background,
      '--card-border': shown.card?.border,
      '--card-fg': shown.card?.text,
      '--card-muted': shown.card?.muted,
      '--card-accent': shown.card?.accent,
      '--card-font': shown.card?.font,
    })
      .filter(([, value]) => value)
      .map(([name, value]) => `${name}:${value}`)
      .join(';'),
  )
</script>

<div class="frame" style="aspect-ratio:{STAGE_WIDTH}/{STAGE_HEIGHT};{look}">
  <div class="stage" class:scroll style="width:{STAGE_WIDTH}px;height:{STAGE_HEIGHT}px" use:scaleToFrame use:fitContent={{ scroll, watch: [items, picture], onoverflow }}>
    {#key slide.id}
      <div class="content enter-{shown.entrance}">
        <div class="fit">
          {#if items.length === 0}
            <p class="nothing">—</p>
          {:else if shown.layout === 'post-card'}
            <SlidePostCard parts={postParts(items)} glyph={platformGlyph(slide.values.platform)} {mediaUrl} {picture} onadvance={() => picture++} />
          {:else}
            {#each items as item, at (at)}
              {#if item.role === 'heading'}
                <p class="heading" data-fit-text>{item.value}</p>
              {:else if item.role === 'subheading'}
                <p class="subheading" data-fit-text>{item.value}</p>
              {:else if item.role === 'body'}
                <p class="body" data-fit-text>{item.value}</p>
              {:else if item.role === 'quote'}
                <div class="quotemark" aria-hidden="true">&ldquo;</div>
                <blockquote class="quote" data-fit-text>{item.value}</blockquote>
              {:else if item.role === 'attribution'}
                <p class="attribution" data-fit-text>— {item.value}</p>
              {:else if item.role === 'media'}
                <SlideMedia {item} {mediaUrl} {picture} onadvance={() => picture++} />
              {:else if item.role === 'caption'}
                <p class="caption">{item.value}</p>
              {:else if item.role === 'avatar'}
                {@const avatar = mediaUrl(item.value)}
                {#if avatar}<img class="avatar" src={avatar} alt="" />{/if}
              {:else if item.role === 'meta'}
                <p class="meta" data-fit-text>{item.value}</p>
              {/if}
            {/each}
          {/if}
        </div>
      </div>
    {/key}
  </div>
</div>

<style>
  .frame {
    --card-bg: var(--slide-card-bg);
    --card-border: var(--slide-card-border);
    --card-fg: var(--slide-card-fg);
    --card-muted: var(--slide-card-muted);
    --card-accent: currentColor;
    --card-font: var(--slide-font);
    position: relative;
    width: 100%;
    overflow: hidden;
    background: var(--slide-bg);
    border-radius: var(--radius-sm);
  }
  .stage {
    position: absolute;
    top: 0;
    left: 0;
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 48px;
    overflow: hidden;
    background: var(--slide-bg);
    color: var(--slide-fg);
    font-family: var(--slide-font);
    font-size: 16px;
    line-height: normal;
    transform-origin: top left;
  }
  /* A slide that scrolls is shown whole from its top; the output pages through it. */
  .stage.scroll {
    align-items: flex-start;
    overflow-y: auto;
    scrollbar-width: thin;
    scrollbar-color: color-mix(in srgb, var(--slide-fg) 30%, transparent) transparent;
  }
  .content {
    width: 100%;
    max-width: 960px;
    text-align: center;
  }
  .fit {
    width: 100%;
  }
  p,
  blockquote {
    margin: 0;
    overflow-wrap: anywhere;
  }
  .heading {
    font-size: 48px;
    font-weight: 300;
    line-height: 1.25;
    white-space: pre-line;
  }
  .subheading {
    margin-top: 10px;
    font-size: 26px;
    font-weight: 300;
    opacity: 0.7;
  }
  .body {
    margin-top: 16px;
    font-size: 22px;
    line-height: 1.5;
    opacity: 0.85;
  }
  .quotemark {
    margin-bottom: 24px;
    color: var(--slide-accent);
    font-size: 80px;
    line-height: 0.5;
    opacity: 0.3;
  }
  .quote {
    font-size: 48px;
    font-style: italic;
    font-weight: 300;
    line-height: 1.3;
  }
  .attribution {
    margin-top: 24px;
    font-size: 20px;
    opacity: 0.7;
  }
  .caption {
    margin-top: 16px;
    font-size: 22px;
  }
  .meta {
    margin-top: 6px;
    font-size: 18px;
    opacity: 0.55;
  }
  .avatar {
    width: 72px;
    height: 72px;
    border-radius: 50%;
    box-shadow: 0 8px 24px var(--slide-shadow);
    object-fit: cover;
  }
  .nothing {
    font-size: 32px;
    opacity: 0.4;
  }

  .enter-fadeIn {
    animation: slide-fade var(--slide-enter-ms, 500ms) ease-out;
  }
  .enter-zoomIn {
    animation: slide-zoom var(--slide-enter-ms, 500ms) ease-out;
  }
  .enter-slideInLeft {
    animation: slide-left var(--slide-enter-ms, 500ms) ease-out;
  }
  .enter-slideInRight {
    animation: slide-right var(--slide-enter-ms, 500ms) ease-out;
  }
  .enter-slideInUp {
    animation: slide-up var(--slide-enter-ms, 500ms) ease-out;
  }
  @keyframes slide-fade {
    from {
      opacity: 0;
    }
  }
  @keyframes slide-zoom {
    from {
      opacity: 0;
      transform: scale(0.92);
    }
  }
  @keyframes slide-left {
    from {
      opacity: 0;
      transform: translateX(-40px);
    }
  }
  @keyframes slide-right {
    from {
      opacity: 0;
      transform: translateX(40px);
    }
  }
  @keyframes slide-up {
    from {
      opacity: 0;
      transform: translateY(40px);
    }
  }
  @media (prefers-reduced-motion: reduce) {
    .content {
      animation: none;
    }
  }
</style>
