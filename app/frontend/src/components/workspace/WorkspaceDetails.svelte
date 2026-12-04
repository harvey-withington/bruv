<script lang="ts">
  import { TriangleAlert } from 'lucide-svelte'
  import type { Workspace, WorkspaceOverview } from '../../lib/api/contract.gen'
  import { t } from '../../lib/i18n'
  import { fullTime, relativeTime } from '../../lib/relativeTime'
  import { adapterName } from '../../lib/workspace/workspaces.svelte'

  // What BRUV knows of a workspace's folder: where it is, what kind of
  // folder it found there, and the index it made of it, with anything
  // the index had to leave out.
  interface Props {
    workspace: Workspace
    /** The index's summary; null when the folder has not been indexed yet. */
    index: WorkspaceOverview | null
  }
  let { workspace, index }: Props = $props()

  const facts = $derived(Object.entries(index?.details ?? {}).sort(([a], [b]) => a.localeCompare(b)))
</script>

<dl>
  <dt>{t('workspace.details.folder')}</dt>
  <dd class="path" title={workspace.origin.url}>{workspace.origin.url}</dd>
  <dt>{t('workspace.details.adapter')}</dt>
  <dd>{adapterName(workspace.adapter)}</dd>
  {#each facts as [name, value] (name)}
    <dt>{name}</dt>
    <dd>{value}</dd>
  {/each}
</dl>

{#if index}
  <p class="summary">{index.summary}</p>
  <p class="form-hint" title={fullTime(index.generated_at)}>{t('workspace.details.indexed', { count: index.entries, when: relativeTime(index.generated_at) })}</p>
  {#each index.warnings as warning (warning)}
    <p class="form-warning"><TriangleAlert size={14} /><span>{warning}</span></p>
  {/each}
{:else}
  <p class="empty-note">{t('workspace.details.no_index')}</p>
{/if}

<style>
  dl {
    display: grid;
    grid-template-columns: auto 1fr;
    gap: var(--space-1) var(--space-3);
    margin: 0 0 var(--space-2);
    font-size: var(--text-sm);
  }
  dt {
    color: var(--text-muted);
  }
  dd {
    min-width: 0;
    margin: 0;
    overflow-wrap: anywhere;
  }
  .path {
    font-family: var(--font-mono);
  }
  .summary {
    margin: 0 0 var(--space-1);
  }
  .form-warning {
    display: flex;
    align-items: flex-start;
    gap: var(--space-2);
    margin-top: var(--space-2);
  }
</style>
