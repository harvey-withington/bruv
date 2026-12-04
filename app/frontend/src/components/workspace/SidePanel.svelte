<script lang="ts">
  import type { Snippet } from 'svelte'
  import { focusTrap, portal } from '../../lib/actions'
  import { t } from '../../lib/i18n'
  import { layer } from '../../lib/layers'
  import { viewport } from '../../lib/viewport.svelte'
  import { MAX_WIDTH, MIN_WIDTH, type SidePanelLayout } from '../../lib/sidePanel.svelte'

  // What sits beside the board, at its right. In the wide layout its left
  // edge drags to resize it (or takes the arrow keys, when focused) and
  // the board stays usable; on a phone it is the whole screen, and Escape
  // closes it.
  interface Props {
    /** What the panel is, for assistive tech. */
    label: string
    /** Where its width is kept. */
    layout: SidePanelLayout
    onclose: () => void
    children: Snippet
  }
  let { label, layout, onclose, children }: Props = $props()

  const KEY_STEP = 16
  let dragging = $state(false)
  let panel = $state<HTMLElement | null>(null)

  function onpointerdown(event: PointerEvent & { currentTarget: HTMLElement }): void {
    event.preventDefault() // the slider's own drag would jump to where its track says
    event.currentTarget.focus()
    event.currentTarget.setPointerCapture(event.pointerId)
    dragging = true
  }

  function onpointermove(event: PointerEvent): void {
    if (dragging && panel) layout.resize(panel.getBoundingClientRect().right - event.clientX)
  }

  function onpointerup(): void {
    if (!dragging) return
    dragging = false
    layout.keep()
  }
</script>

{#if viewport.layout === 'phone'}
  <aside class="screen" aria-label={label} tabindex="-1" use:portal use:focusTrap use:layer={{ onEscape: onclose }}>
    {@render children()}
  </aside>
{:else}
  <aside class="beside" class:dragging aria-label={label} style:width="{layout.width}px" bind:this={panel}>
    <!-- A slider is what a splitter is: it has a value, limits, and takes the arrow keys. -->
    <input
      class="splitter"
      type="range"
      aria-label={t('workspace.panel.resize')}
      aria-orientation="vertical"
      min={MIN_WIDTH}
      max={MAX_WIDTH}
      step={KEY_STEP}
      value={layout.width}
      oninput={(event) => layout.resize(event.currentTarget.valueAsNumber)}
      onchange={() => layout.keep()}
      {onpointerdown}
      {onpointermove}
      {onpointerup}
      onpointercancel={onpointerup}
    />
    {@render children()}
  </aside>
{/if}

<style>
  .beside {
    position: relative;
    flex: none;
    min-height: 0;
    max-width: 70%;
    background: var(--bg-surface);
    border-left: 1px solid var(--border);
  }
  .beside.dragging {
    cursor: col-resize;
    user-select: none;
  }
  .splitter {
    position: absolute;
    top: 0;
    bottom: 0;
    left: -4px;
    z-index: 1;
    width: 7px;
    height: 100%;
    margin: 0;
    padding: 0;
    appearance: none;
    background: none;
    border: none;
    cursor: col-resize;
    touch-action: none;
    /* Dragging left makes the panel wider: the track runs the other way. */
    direction: rtl;
  }
  .splitter::-webkit-slider-thumb {
    appearance: none;
  }
  .splitter::-moz-range-thumb {
    visibility: hidden;
  }
  .splitter:hover,
  .splitter:focus-visible,
  .dragging .splitter {
    background: linear-gradient(to right, transparent 3px, var(--accent) 3px, var(--accent) 4px, transparent 4px);
    outline: none;
  }
  .screen {
    position: fixed;
    inset: 0;
    z-index: 900;
    background: var(--bg-surface);
    outline: none;
  }
</style>
