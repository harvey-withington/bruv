<script lang="ts" module>
  import type { Icon as IconType } from 'lucide-svelte'
  import type { SideTab } from '../../lib/sidePanel.svelte'

  export interface SidePanelTab {
    id: SideTab
    label: string
    icon: typeof IconType
  }
</script>

<script lang="ts">
  import { X } from 'lucide-svelte'
  import type { Snippet } from 'svelte'
  import { focusTrap, portal } from '../../lib/actions'
  import { t } from '../../lib/i18n'
  import { layer } from '../../lib/layers'
  import { MAX_WIDTH, MIN_WIDTH, sidePanel } from '../../lib/sidePanel.svelte'
  import { viewport } from '../../lib/viewport.svelte'
  import SlideOutPanel from '../SlideOutPanel.svelte'
  import Splitter from '../Splitter.svelte'

  // 1.0's side panel beside the board: one panel with a tab bar along its
  // foot (the project chat, the Workspace, and Close at its end). It grows
  // out of the board's edge as it opens and shrinks back as it closes. In
  // the wide layout its left edge drags to resize it (or takes the arrow
  // keys, when focused) and the board stays usable; on a phone it is the
  // whole screen, and Escape closes it. The tab in front, whether it is
  // open and its width are `sidePanel`'s, kept on the device.
  interface Props {
    tabs: SidePanelTab[]
    /** Rendered once with the tab in front, so each tab's content can stay mounted (hidden) and keep its state. */
    children: Snippet<[SideTab]>
  }
  let { tabs, children }: Props = $props()

  let panel = $state<HTMLElement | null>(null)
  const phone = $derived(viewport.layout === 'phone')
  const label = $derived(tabs.find((tab) => tab.id === sidePanel.tab)?.label ?? '')
  const close = () => sidePanel.close()
</script>

{#snippet body()}
  <div class="content">{@render children(sidePanel.tab)}</div>
  <div class="tabbar" role="tablist">
    {#each tabs as tab (tab.id)}
      <button role="tab" class="tab" class:active={sidePanel.tab === tab.id} aria-selected={sidePanel.tab === tab.id} onclick={() => sidePanel.show(tab.id)}>
        <tab.icon size={13} />
        <span>{tab.label}</span>
      </button>
    {/each}
    <button class="close" title={t('common.close')} aria-label={t('common.close')} onclick={close}><X size={14} /></button>
  </div>
{/snippet}

<!-- The slide is the outermost element, so it plays as the panel opens and closes. -->
<SlideOutPanel width={phone ? null : sidePanel.width}>
  {#if phone}
    <aside class="screen" aria-label={label} tabindex="-1" use:portal use:focusTrap use:layer={{ onEscape: close }}>
      {@render body()}
    </aside>
  {:else}
    <Splitter
      label={t('workspace.panel.resize')}
      value={sidePanel.width}
      min={MIN_WIDTH}
      max={MAX_WIDTH}
      reversed
      at="0px"
      onresize={(value) => sidePanel.resize(value)}
      ondrag={(x) => panel && sidePanel.resize(panel.getBoundingClientRect().right - x)}
      onkeep={() => sidePanel.keep()}
    />
    <aside class="beside" aria-label={label} style:width="{sidePanel.width}px" bind:this={panel}>
      {@render body()}
    </aside>
  {/if}
</SlideOutPanel>

<style>
  .beside,
  .screen {
    display: flex;
    flex-direction: column;
    min-height: 0;
    overflow: hidden;
    background: var(--bg-base);
  }
  .beside {
    flex: 1;
    max-width: 100%;
    border-left: 1px solid var(--border-muted);
  }
  .screen {
    position: fixed;
    inset: 0;
    z-index: 900;
    outline: none;
  }
  .content {
    display: flex;
    flex: 1;
    flex-direction: column;
    min-height: 0;
    overflow: hidden;
  }
  /* 1.0's VS Code-style tab bar along the panel's foot. */
  .tabbar {
    display: flex;
    flex-shrink: 0;
    align-items: stretch;
    background: var(--bg-base);
    border-top: 1px solid var(--border-muted);
  }
  .tab {
    display: flex;
    align-items: center;
    gap: 0.35rem;
    padding: 0.4rem 0.75rem;
    background: none;
    border: none;
    border-top: 2px solid transparent;
    color: var(--text-muted);
    font-size: 0.72rem;
    font-weight: 500;
    cursor: pointer;
    transition:
      color 0.12s,
      border-color 0.12s;
  }
  .tab:hover,
  .tab:focus-visible {
    color: var(--text-primary);
  }
  .tab.active {
    border-top-color: var(--accent);
    color: var(--accent);
  }
  .close {
    display: flex;
    align-items: center;
    margin-left: auto;
    padding: 0.4rem 0.6rem;
    background: none;
    border: none;
    color: var(--text-faint);
    cursor: pointer;
    transition: color 0.12s;
  }
  .close:hover,
  .close:focus-visible {
    color: var(--text-primary);
  }
  @media (pointer: coarse) {
    .tab,
    .close {
      padding: 0.7rem 0.9rem;
    }
  }
</style>
