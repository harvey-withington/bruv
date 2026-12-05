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
  /* 1.0's breadcrumb. */
  .crumbs {
    display: flex;
    flex: none;
    align-items: center;
    gap: 0.3rem;
    min-width: 0;
    overflow: hidden;
    color: var(--text-muted);
    font-size: 0.8rem;
    white-space: nowrap;
  }
  .crumbs span {
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .sep {
    flex: none;
    color: var(--text-faint);
  }
  .current {
    color: var(--text-strong);
    font-weight: 500;
  }
  /* A phone's top bar has room for where you are, not for how you got there. */
  @media (max-width: 600px) {
    .crumbs {
      flex: 0 1 auto;
    }
    .crumbs span:not(.current) {
      display: none;
    }
  }
</style>
