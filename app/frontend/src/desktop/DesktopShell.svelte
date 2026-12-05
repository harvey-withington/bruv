<script lang="ts">
  import type { Snippet } from 'svelte'
  import { t } from '../lib/i18n'
  import type { SidebarSlot } from '../lib/shell'
  import { MAX_WIDTH, MIN_WIDTH, RAIL_WIDTH, sidebarLayout } from '../lib/sidebarLayout.svelte'

  // The wide layout: the sidebar always beside the content. Its edge drags
  // to resize it (or takes the arrow keys, when focused), and it folds
  // down to a rail of icons.
  interface Props {
    sidebar: Snippet<[SidebarSlot]>
    /** What the top bar says about the content. */
    header: Snippet
    children: Snippet
  }
  let { sidebar, header, children }: Props = $props()

  const KEY_STEP = 16
  let dragging = $state(false)
  const width = $derived(sidebarLayout.collapsed ? RAIL_WIDTH : sidebarLayout.width)

  function onpointerdown(event: PointerEvent & { currentTarget: HTMLElement }): void {
    event.preventDefault() // the slider's own drag would jump to where its track says
    event.currentTarget.focus()
    event.currentTarget.setPointerCapture(event.pointerId)
    dragging = true
  }

  function onpointermove(event: PointerEvent): void {
    if (dragging) sidebarLayout.resize(event.clientX)
  }

  function onpointerup(): void {
    if (!dragging) return
    dragging = false
    sidebarLayout.keep()
  }

</script>

<div class="shell" class:dragging style:--sidebar-width="{width}px">
  <aside>{@render sidebar({ navigated: () => {}, collapsed: sidebarLayout.collapsed, ontogglecollapse: () => sidebarLayout.toggle() })}</aside>
  {#if !sidebarLayout.collapsed}
    <!-- A slider is what a splitter is: it has a value, limits, and takes the arrow keys. Dragging is done here, since the strip is thinner than a slider's track. -->
    <input
      class="splitter"
      type="range"
      aria-label={t('nav.resize')}
      aria-orientation="vertical"
      min={MIN_WIDTH}
      max={MAX_WIDTH}
      step={KEY_STEP}
      value={sidebarLayout.width}
      oninput={(event) => sidebarLayout.resize(event.currentTarget.valueAsNumber)}
      onchange={() => sidebarLayout.keep()}
      {onpointerdown}
      {onpointermove}
      {onpointerup}
      onpointercancel={onpointerup}
    />
  {/if}
  <div class="content">
    <header>{@render header()}</header>
    <main>{@render children()}</main>
  </div>
</div>

<style>
  .shell {
    position: relative;
    display: grid;
    grid-template-columns: var(--sidebar-width) 1fr;
    height: 100%;
  }
  .shell.dragging {
    cursor: col-resize;
    user-select: none;
  }
  aside {
    min-width: 0;
    min-height: 0;
    border-right: 1px solid var(--border-muted);
  }
  .splitter {
    position: absolute;
    top: 0;
    bottom: 0;
    left: calc(var(--sidebar-width) - 4px);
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
  .content {
    display: grid;
    grid-template-rows: auto 1fr;
    min-width: 0;
    min-height: 0;
  }
  /* 1.0's top bar. */
  header {
    display: flex;
    align-items: center;
    gap: 1rem;
    min-height: var(--topbar-height);
    padding: 0.5rem 1rem;
    background: var(--bg-base);
    border-bottom: 1px solid var(--border-muted);
  }
  main {
    min-height: 0;
    overflow: auto;
  }
</style>
