<script lang="ts">
  import type { Snippet } from 'svelte'
  import { t } from '../lib/i18n'

  interface Props {
    children: Snippet
  }
  let { children }: Props = $props()
</script>

<div class="shell">
  <nav class="sidebar" aria-label={t('app.name')}>
    <span class="brand">{t('app.name')}</span>
  </nav>
  <main>{@render children()}</main>
</div>

<style>
  .shell {
    display: grid;
    grid-template-columns: var(--sidebar-width) 1fr;
    height: 100%;
  }
  .sidebar {
    padding: var(--space-4);
    background: var(--bg-surface);
    border-right: 1px solid var(--border);
  }
  .brand {
    font-weight: 600;
  }
  main {
    min-width: 0;
    overflow: auto;
  }
</style>
