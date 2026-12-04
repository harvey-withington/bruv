<script lang="ts">
  import { t } from '../lib/i18n'
  import type { ProjectPath } from '../lib/vault.svelte'

  interface Props {
    /** The project on show and what it sits in; null when none is. */
    path: ProjectPath | null
  }
  let { path }: Props = $props()
</script>

<nav class="crumbs" aria-label={t('breadcrumb.label')}>
  {#if path}
    <span>{path.brand.name}</span>
    <span class="sep" aria-hidden="true">›</span>
    <span>{path.stream.name}</span>
    <span class="sep" aria-hidden="true">›</span>
    <span class="current" aria-current="page">{path.project.name}</span>
  {:else}
    <span>{t('breadcrumb.none')}</span>
  {/if}
</nav>

<style>
  .crumbs {
    display: flex;
    gap: var(--space-2);
    min-width: 0;
    overflow: hidden;
    color: var(--text-muted);
    white-space: nowrap;
  }
  .crumbs span {
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .sep {
    flex: none;
  }
  .current {
    color: var(--text-primary);
    font-weight: 500;
  }
  /* A phone's top bar has room for where you are, not for how you got there. */
  @media (max-width: 600px) {
    .crumbs span:not(.current) {
      display: none;
    }
  }
</style>
