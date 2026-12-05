<script lang="ts">
  import { Menu } from 'lucide-svelte'
  import type { Snippet } from 'svelte'
  import { focusTrap } from '../lib/actions'
  import { t } from '../lib/i18n'
  import { layer } from '../lib/layers'
  import type { SidebarSlot } from '../lib/shell'
  import UpdateNotice from '../components/UpdateNotice.svelte'

  // The phone layout: the content fills the screen; the sidebar is a
  // drawer opened from the top bar. Every action has a fixed place in the
  // top bar: nothing floats over the content. A newer BRUV is said under
  // the top bar, where it is seen without opening the drawer.
  interface Props {
    sidebar: Snippet<[SidebarSlot]>
    /** What the top bar says about the content. */
    header: Snippet
    children: Snippet
  }
  let { sidebar, header, children }: Props = $props()

  let open = $state(false)
  const close = () => (open = false)
</script>

<div class="shell">
  <header>
    <button class="icon-btn" aria-expanded={open} title={t('nav.open')} aria-label={t('nav.open')} onclick={() => (open = true)}><Menu size={20} /></button>
    {@render header()}
  </header>
  <div><UpdateNotice /></div>
  <main>{@render children()}</main>
</div>

{#if open}
  <div class="overlay">
    <button class="backdrop" tabindex="-1" aria-label={t('common.close')} onclick={close}></button>
    <aside aria-label={t('nav.label')} tabindex="-1" use:focusTrap use:layer={{ onEscape: close }}>
      {@render sidebar({ navigated: close, collapsed: false })}
    </aside>
  </div>
{/if}

<style>
  .shell {
    display: grid;
    grid-template-rows: auto auto 1fr;
    height: 100%;
  }
  header {
    display: flex;
    /* What doesn't fit beside the place takes a row of its own (the search does). */
    flex-wrap: wrap;
    align-items: center;
    gap: 0 var(--space-2);
    min-height: var(--topbar-height);
    padding: 0 var(--space-2);
    background: var(--bg-surface);
    border-bottom: 1px solid var(--border);
  }
  main {
    min-height: 0;
    overflow: auto;
  }
  .overlay {
    position: fixed;
    inset: 0;
    z-index: 900;
    display: flex;
  }
  .backdrop {
    position: absolute;
    inset: 0;
    background: var(--bg-overlay);
    border: none;
  }
  aside {
    position: relative;
    width: min(86vw, 320px);
    height: 100%;
    box-shadow: 0 0 24px var(--shadow-lg);
  }
</style>
