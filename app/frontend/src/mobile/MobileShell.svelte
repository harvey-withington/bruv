<script lang="ts">
  import type { Snippet } from 'svelte'
  import { t } from '../lib/i18n'

  interface Props {
    children: Snippet
  }
  let { children }: Props = $props()
</script>

<div class="shell">
  <header class="topbar">
    <span class="brand">{t('app.name')}</span>
  </header>
  <main>{@render children()}</main>
</div>

<style>
  .shell {
    display: grid;
    grid-template-rows: auto 1fr;
    height: 100%;
  }
  .topbar {
    display: flex;
    align-items: center;
    min-height: var(--topbar-height);
    padding: env(safe-area-inset-top) var(--space-4) 0;
    background: var(--surface);
    border-bottom: 1px solid var(--border);
  }
  .brand {
    font-weight: 600;
  }
  main {
    min-height: 0;
    overflow: auto;
    padding-bottom: env(safe-area-inset-bottom);
  }
</style>
