<script lang="ts">
  import type { Snippet } from 'svelte'
  import { focusTrap, portal } from '../../lib/actions'
  import { t } from '../../lib/i18n'
  import { layer } from '../../lib/layers'
  import { viewport } from '../../lib/viewport.svelte'
  import { MAX_WIDTH, MIN_WIDTH, type SidePanelLayout } from '../../lib/sidePanel.svelte'
  import Splitter from '../Splitter.svelte'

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

  let panel = $state<HTMLElement | null>(null)
</script>

{#if viewport.layout === 'phone'}
  <aside class="screen" aria-label={label} tabindex="-1" use:portal use:focusTrap use:layer={{ onEscape: onclose }}>
    {@render children()}
  </aside>
{:else}
  <aside class="beside" aria-label={label} style:width="{layout.width}px" bind:this={panel}>
    <Splitter
      label={t('workspace.panel.resize')}
      value={layout.width}
      min={MIN_WIDTH}
      max={MAX_WIDTH}
      reversed
      onresize={(value) => layout.resize(value)}
      ondrag={(x) => panel && layout.resize(panel.getBoundingClientRect().right - x)}
      onkeep={() => layout.keep()}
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
  .screen {
    position: fixed;
    inset: 0;
    z-index: 900;
    background: var(--bg-surface);
    outline: none;
  }
</style>
