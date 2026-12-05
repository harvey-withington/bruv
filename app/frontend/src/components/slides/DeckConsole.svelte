<script lang="ts">
  import { ChevronDown, ChevronLeft, ChevronRight, ChevronUp, ExternalLink, Link2, Maximize2, Minimize2, MonitorPlay, Pause, Play, Square } from 'lucide-svelte'
  import type { Snippet } from 'svelte'
  import type { DeckLiveState } from '../../lib/api/contract.gen'
  import { t } from '../../lib/i18n'
  import { controlsFor, currentIndex, goTo, isPlaying, step, toggleImageFull, toggleVideo, toggleVideoFull } from '../../lib/slides/console'
  import type { DeckSlide } from '../../lib/slides/deck'
  import { pictureCount } from '../../lib/slides/resolve'
  import { errorMessage, showToast } from '../../lib/toast.svelte'
  import type { VaultStore } from '../../lib/vault.svelte'

  // The presenter's console for a deck, 1.0's toolbar: authoring and
  // Present on the left, which slide is up in the middle, what the slide
  // that is up can be told to do on the right. Every press is a command
  // to the server, which tells every device and the output page; nothing
  // here is written to the card.
  interface Props {
    vault: VaultStore
    cardId: string
    blockId: string
    slides: readonly DeckSlide[]
    /** The deck's own buttons (Add slide), before Present. */
    children?: Snippet
  }
  let { vault, cardId, blockId, slides, children }: Props = $props()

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

<div class="deck-actions" role="group" aria-label={t('slide.controls.title')}>
  <div class="actions-left">
    {@render children?.()}
    <button class="present-btn" class:live={presenting} disabled={none || busy} aria-pressed={presenting} title={t(none ? 'slide.controls.no_slides' : presenting ? 'slide.present.stop_hint' : 'slide.present.start_hint')} onclick={() => void attempt('slide.error.present', () => stage.setPresenting(cardId, !presenting))}>
      {#if presenting}<Square size={12} /> {t('slide.present.stop')}{:else}<Play size={13} /> {t('slide.present.start')}{/if}
    </button>
  </div>

  <div class="nav-group" title={t('slide.controls.position_hint')}>
    <button class="icon-btn" disabled={at === 0 || none} aria-label={t('slide.controls.previous')} onclick={() => show(at - 1)}><ChevronLeft size={14} /></button>
    <span class="nav-pos" aria-live="polite">{t('slide.controls.position', { at: none ? 0 : at + 1, count: slides.length })}</span>
    <button class="icon-btn" disabled={at >= slides.length - 1} aria-label={t('slide.controls.next')} onclick={() => show(at + 1)}><ChevronRight size={14} /></button>
  </div>

  <div class="actions-right">
    {#if controls.within}
      {@const up = t(`slide.controls.${controls.within}_up`, { count: pictures })}
      {@const down = t(`slide.controls.${controls.within}_down`, { count: pictures })}
      <button class="icon-btn media" title={up} aria-label={up} onclick={() => controls.within && send(step(live, controls.within, -1))}><ChevronUp size={14} /></button>
      <button class="icon-btn media" title={down} aria-label={down} onclick={() => controls.within && send(step(live, controls.within, 1))}><ChevronDown size={14} /></button>
    {/if}
    {#if controls.image}
      {@const label = t(live.imageFull ? 'slide.controls.image_shrink' : 'slide.controls.image_enlarge')}
      <button class="icon-btn media" aria-pressed={live.imageFull === true} title={label} aria-label={label} onclick={() => send(toggleImageFull(live))}>{#if live.imageFull}<Minimize2 size={13} />{:else}<Maximize2 size={13} />{/if}</button>
    {/if}
    {#if controls.video}
      {@const play = t(isPlaying(live) ? 'slide.controls.video_pause' : 'slide.controls.video_play')}
      {@const size = t(live.videoFull ? 'slide.controls.video_shrink' : 'slide.controls.video_enlarge')}
      <button class="icon-btn media" aria-pressed={isPlaying(live)} title={play} aria-label={play} onclick={() => send(toggleVideo(live))}>{#if isPlaying(live)}<Pause size={13} />{:else}<MonitorPlay size={14} />{/if}</button>
      <button class="icon-btn media" aria-pressed={live.videoFull === true} title={size} aria-label={size} onclick={() => send(toggleVideoFull(live))}>{#if live.videoFull}<Minimize2 size={13} />{:else}<Maximize2 size={13} />{/if}</button>
    {/if}
    <button class="icon-btn" disabled={none || busy} title={t(none ? 'slide.controls.no_slides' : 'slide.output.open')} aria-label={t('slide.output.open')} onclick={() => void open()}><ExternalLink size={14} /></button>
    <button class="icon-btn" disabled={none || busy} title={t(none ? 'slide.controls.no_slides' : 'slide.output.copy')} aria-label={t('slide.output.copy')} onclick={() => void copy()}><Link2 size={14} /></button>
  </div>
</div>

<style>
  .deck-actions {
    display: grid;
    grid-template-columns: 1fr auto 1fr;
    align-items: center;
    gap: 6px;
  }
  .actions-left {
    display: flex;
    align-items: center;
    justify-content: flex-start;
    gap: 6px;
  }
  .actions-right {
    display: flex;
    align-items: center;
    justify-content: flex-end;
    gap: var(--space-1);
  }
  /* 1.0's outlined text buttons: Add slide (passed in) and Present. */
  .actions-left :global(.deck-btn),
  .present-btn {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    padding: var(--space-1) 10px;
    background: transparent;
    border: 1px solid var(--border);
    border-radius: var(--radius);
    color: var(--text-muted);
    font-size: var(--text-sm);
    cursor: pointer;
  }
  .actions-left :global(.deck-btn:hover) {
    background: var(--bg-hover);
    color: var(--text-primary);
  }
  .present-btn {
    border-color: color-mix(in srgb, var(--accent) 45%, transparent);
    color: var(--accent);
  }
  .present-btn:hover:not(:disabled) {
    background: color-mix(in srgb, var(--accent) 12%, transparent);
  }
  .present-btn:disabled {
    opacity: 0.6;
    cursor: default;
  }
  /* On air: the running-agent shimmer, so nothing on the card can miss it. */
  .present-btn.live {
    background: var(--agent-running-gradient);
    background-size: 300% 300%;
    border-color: transparent;
    box-shadow: var(--agent-running-glow);
    color: var(--on-color);
    animation: present-live 2s ease infinite;
  }
  @keyframes present-live {
    0% { background-position: 0% 50%; }
    50% { background-position: 100% 50%; }
    100% { background-position: 0% 50%; }
  }
  .icon-btn {
    width: auto;
    height: auto;
    padding: 3px;
  }
  .nav-group {
    display: inline-flex;
    align-items: center;
    gap: 2px;
  }
  .nav-group .icon-btn:disabled {
    opacity: 0.35;
  }
  .nav-pos {
    min-width: 3.2em;
    color: var(--text-muted);
    font-size: 11px;
    font-variant-numeric: tabular-nums;
    text-align: center;
  }
  .media {
    color: var(--accent);
  }
  .media[aria-pressed='true'] {
    color: var(--warning-text);
  }
</style>
