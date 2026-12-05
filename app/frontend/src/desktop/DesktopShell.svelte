<script lang="ts">
  import type { Snippet } from 'svelte'
  import Splitter from '../components/Splitter.svelte'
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

  const width = $derived(sidebarLayout.collapsed ? RAIL_WIDTH : sidebarLayout.width)
</script>

<div class="shell" style:--sidebar-width="{width}px">
  <aside>{@render sidebar({ navigated: () => {}, collapsed: sidebarLayout.collapsed, ontogglecollapse: () => sidebarLayout.toggle() })}</aside>
  {#if !sidebarLayout.collapsed}
    <Splitter
      label={t('nav.resize')}
      value={sidebarLayout.width}
      min={MIN_WIDTH}
      max={MAX_WIDTH}
      at="calc(var(--sidebar-width) - 4px)"
      onresize={(value) => sidebarLayout.resize(value)}
      ondrag={(x) => sidebarLayout.resize(x)}
      onkeep={() => sidebarLayout.keep()}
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
  aside {
    min-width: 0;
    min-height: 0;
    border-right: 1px solid var(--border-muted);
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
