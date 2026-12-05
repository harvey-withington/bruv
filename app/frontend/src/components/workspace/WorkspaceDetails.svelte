<script lang="ts">
  import { TriangleAlert } from 'lucide-svelte'
  import type { Workspace, WorkspaceOverview } from '../../lib/api/contract.gen'
  import { t } from '../../lib/i18n'
  import { fullTime, relativeTime } from '../../lib/relativeTime'

  // 1.0's Details: a card with the index's summary and the folder, and
  // under it anything the index had to leave out. What else the index
  // found, and when it was made, sit in the card below the folder.
  interface Props {
    workspace: Workspace
    /** The index's summary; null when the folder has not been indexed yet. */
    index: WorkspaceOverview | null
  }
  let { workspace, index }: Props = $props()

  const facts = $derived(Object.entries(index?.details ?? {}).sort(([a], [b]) => a.localeCompare(b)))
</script>

<div class="meta-card">
  {#if index?.summary}
    <p class="summary">{index.summary}</p>
  {/if}
  {#if workspace.origin.url}
    <p class="origin" title={workspace.origin.url}>{workspace.origin.url}</p>
  {/if}
  {#if facts.length > 0}
    <dl>
      {#each facts as [name, value] (name)}
        <dt>{name}</dt>
        <dd>{value}</dd>
      {/each}
    </dl>
  {/if}
  {#if index}
    <p class="indexed" title={fullTime(index.generated_at)}>{t('workspace.details.indexed', { count: index.entries, when: relativeTime(index.generated_at) })}</p>
  {:else}
    <p class="indexed">{t('workspace.details.no_index')}</p>
  {/if}
</div>
{#each index?.warnings ?? [] as warning (warning)}
  <p class="warning"><TriangleAlert size={12} /> {warning}</p>
{/each}

<style>
  .meta-card {
    display: flex;
    flex-direction: column;
    gap: 0.35rem;
    padding: 0.55rem 0.65rem;
    background: var(--bg-elevated);
    border: 1px solid var(--border);
    border-radius: 8px;
  }
  p {
    margin: 0;
  }
  .summary {
    color: var(--text-body);
    font-size: 0.8rem;
    line-height: 1.45;
  }
  .origin {
    overflow: hidden;
    color: var(--text-muted);
    font-family: var(--font-mono);
    font-size: 0.7rem;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  dl {
    display: grid;
    grid-template-columns: auto 1fr;
    gap: 0.15rem 0.6rem;
    margin: 0;
    font-size: 0.72rem;
  }
  dt {
    color: var(--text-muted);
  }
  dd {
    min-width: 0;
    margin: 0;
    color: var(--text-body);
    overflow-wrap: anywhere;
  }
  .indexed {
    color: var(--text-faint);
    font-size: 0.7rem;
  }
  .warning {
    display: flex;
    align-items: center;
    gap: 0.3rem;
    color: var(--warning);
    font-size: 0.72rem;
  }
</style>
