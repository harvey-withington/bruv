<script lang="ts">
  import { ChevronDown, ChevronLeft, ChevronRight, ChevronUp, ExternalLink, Link2, Maximize2, Minimize2, MonitorPlay, Pause, Play, Square } from 'lucide-svelte'
  import type { DeckLiveState } from '../../lib/api/contract.gen'
  import { t } from '../../lib/i18n'
  import { controlsFor, currentIndex, goTo, isPlaying, step, toggleImageFull, toggleVideo, toggleVideoFull } from '../../lib/slides/console'
  import type { DeckSlide } from '../../lib/slides/deck'
  import { pictureCount } from '../../lib/slides/resolve'
  import { errorMessage, showToast } from '../../lib/toast.svelte'
  import type { VaultStore } from '../../lib/vault.svelte'

  // The presenter's console for a deck: the output on or off, which
  // slide is up, and what the slide that is up can be told to do. Every
  // press is a command to the server, which tells every device and the
  // output page; nothing here is written to the card.
  interface Props {
    vault: VaultStore
    cardId: string
    blockId: string
    slides: readonly DeckSlide[]
  }
  let { vault, cardId, blockId, slides }: Props = $props()

  const stage = $derived(vault.stage)
  const live = $derived(stage.live(cardId, blockId))
  const at = $derived(currentIndex(live, slides.length))
  const current = $derived(slides[at])
  const pictures = $derived(pictureCount(current, current?.cardId ? stage.card(current.cardId) : undefined))
  const controls = $derived(controlsFor(current, pictures))
  const presenting = $derived(stage.presenting(cardId))
  const none = $derived(slides.length === 0)
  let busy = $state(false)

  /** Runs something the console asked for, showing a failure as a toast. */
  async function attempt(failKey: string, work: () => Promise<void>): Promise<void> {
    busy = true
    try {
      await work()
    } catch (error) {
      showToast(t(failKey, { error: errorMessage(error) }), 'error')
    } finally {
      busy = false
    }
  }

  const send = (next: DeckLiveState) => void attempt('slide.error.command', () => stage.send(cardId, blockId, next))
  const show = (index: number) => index >= 0 && index < slides.length && index !== at && send(goTo(live, index))

  const open = () => attempt('slide.error.output', async () => void window.open(await stage.outputUrl(cardId), '_blank', 'noopener'))
  const copy = () =>
    attempt('slide.error.copy', async () => {
      await navigator.clipboard.writeText(await stage.outputUrl(cardId))
      showToast(t('slide.output.copied'), 'success')
    })
</script>

<div class="console" role="group" aria-label={t('slide.controls.title')}>
  <button class="btn present" class:live={presenting} disabled={none || busy} aria-pressed={presenting} title={t(none ? 'slide.controls.no_slides' : presenting ? 'slide.present.stop_hint' : 'slide.present.start_hint')} onclick={() => void attempt('slide.error.present', () => stage.setPresenting(cardId, !presenting))}>
    {#if presenting}<Square size={12} />{t('slide.present.stop')}{:else}<Play size={13} />{t('slide.present.start')}{/if}
  </button>

  <span class="transport">
    <button class="icon-btn small" disabled={at === 0 || none} title={t('slide.controls.previous')} aria-label={t('slide.controls.previous')} onclick={() => show(at - 1)}><ChevronLeft size={14} /></button>
    <span class="position" aria-live="polite">{t('slide.controls.position', { at: none ? 0 : at + 1, count: slides.length })}</span>
    <button class="icon-btn small" disabled={at >= slides.length - 1} title={t('slide.controls.next')} aria-label={t('slide.controls.next')} onclick={() => show(at + 1)}><ChevronRight size={14} /></button>
  </span>

  <span class="tools">
    {#if controls.within}
      {@const up = t(`slide.controls.${controls.within}_up`)}
      {@const down = t(`slide.controls.${controls.within}_down`)}
      <button class="icon-btn small" title={up} aria-label={up} onclick={() => controls.within && send(step(live, controls.within, -1))}><ChevronUp size={14} /></button>
      <button class="icon-btn small" title={down} aria-label={down} onclick={() => controls.within && send(step(live, controls.within, 1))}><ChevronDown size={14} /></button>
    {/if}
    {#if controls.image}
      {@const label = t(live.imageFull ? 'slide.controls.image_shrink' : 'slide.controls.image_enlarge')}
      <button class="icon-btn small" aria-pressed={live.imageFull === true} title={label} aria-label={label} onclick={() => send(toggleImageFull(live))}>{#if live.imageFull}<Minimize2 size={13} />{:else}<Maximize2 size={13} />{/if}</button>
    {/if}
    {#if controls.video}
      {@const play = t(isPlaying(live) ? 'slide.controls.video_pause' : 'slide.controls.video_play')}
      {@const size = t(live.videoFull ? 'slide.controls.video_shrink' : 'slide.controls.video_enlarge')}
      <button class="icon-btn small" aria-pressed={isPlaying(live)} title={play} aria-label={play} onclick={() => send(toggleVideo(live))}>{#if isPlaying(live)}<Pause size={13} />{:else}<MonitorPlay size={14} />{/if}</button>
      <button class="icon-btn small" aria-pressed={live.videoFull === true} title={size} aria-label={size} onclick={() => send(toggleVideoFull(live))}>{#if live.videoFull}<Minimize2 size={13} />{:else}<Maximize2 size={13} />{/if}</button>
    {/if}
    <button class="icon-btn small" disabled={none || busy} title={t(none ? 'slide.controls.no_slides' : 'slide.output.open')} aria-label={t('slide.output.open')} onclick={() => void open()}><ExternalLink size={14} /></button>
    <button class="icon-btn small" disabled={none || busy} title={t(none ? 'slide.controls.no_slides' : 'slide.output.copy')} aria-label={t('slide.output.copy')} onclick={() => void copy()}><Link2 size={14} /></button>
  </span>
</div>

<style>
  .console {
    display: flex;
    flex: 1;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-2);
    min-width: 0;
  }
  .present.live {
    background: var(--danger-bg);
    border-color: var(--danger-border);
    color: var(--danger-text);
  }
  .transport,
  .tools {
    display: inline-flex;
    align-items: center;
    gap: var(--space-1);
  }
  .transport {
    margin: 0 auto;
  }
  .position {
    min-width: 3.5em;
    color: var(--text-muted);
    font-size: var(--text-sm);
    font-variant-numeric: tabular-nums;
    text-align: center;
  }
  .icon-btn[aria-pressed='true'] {
    color: var(--accent);
  }
</style>
