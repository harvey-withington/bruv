<script lang="ts">
  import type { Snippet } from 'svelte'
  import { focusTrap, portal } from '../../lib/actions'
  import { t } from '../../lib/i18n'
  import { layer } from '../../lib/layers'
  import { viewport } from '../../lib/viewport.svelte'
  import { MAX_WIDTH, MIN_WIDTH, type SidePanelLayout } from '../../lib/sidePanel.svelte'
  import SlideOutPanel from '../SlideOutPanel.svelte'
  import Splitter from '../Splitter.svelte'

  // What sits beside the board, at its right, as 1.0's side panel: it
  // grows out of the board's edge as it opens and shrinks back as it
  // closes. In the wide layout its left edge drags to resize it (or takes
  // the arrow keys, when focused) and the board stays usable; on a phone
  // it is the whole screen, and Escape closes it.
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
  const phone = $derived(viewport.layout === 'phone')
</script>

<!-- The slide is the outermost element, so it plays as the panel opens and closes. -->
<SlideOutPanel width={phone ? null : layout.width}>
  {#if phone}
    <aside class="screen" aria-label={label} tabindex="-1" use:portal use:focusTrap use:layer={{ onEscape: onclose }}>
      {@render children()}
    </aside>
  {:else}
    <Splitter
      label={t('workspace.panel.resize')}
      value={layout.width}
      min={MIN_WIDTH}
      max={MAX_WIDTH}
      reversed
      at="0px"
      onresize={(value) => layout.resize(value)}
      ondrag={(x) => panel && layout.resize(panel.getBoundingClientRect().right - x)}
      onkeep={() => layout.keep()}
    />
    <aside class="beside" aria-label={label} style:width="{layout.width}px" bind:this={panel}>
      {@render children()}
    </aside>
  {/if}
</SlideOutPanel>

<style>
  .beside {
    display: flex;
    flex: 1;
    flex-direction: column;
    max-width: 100%;
    min-height: 0;
    overflow: hidden;
    background: var(--bg-base);
    border-left: 1px solid var(--border-muted);
  }
  .screen {
    position: fixed;
    inset: 0;
    z-index: 900;
    background: var(--bg-base);
    outline: none;
  }
</style>
