<script lang="ts">
  import { Trash2 } from 'lucide-svelte'
  import type { AgentEditor } from '../../lib/agents/agents.svelte'
  import { agentTime } from '../../lib/agents/runs'
  import { askConfirm } from '../../lib/confirm.svelte'
  import { t } from '../../lib/i18n'
  import { errorMessage, showToast } from '../../lib/toast.svelte'
  import AgentRunRow from './AgentRunRow.svelte'

  // 1.0's Runs tab on a card: a line while the agent runs, how many runs
  // went which way, and the runs, the latest first; one opens to its
  // detail. The history can be cleared (the Agent tab exports it).
  interface Props {
    editor: AgentEditor
  }
  let { editor }: Props = $props()

  const runs = $derived(editor.agent?.runs ?? [])
  const startedAt = $derived(editor.agent?.config.run_started_at ?? null)
  const succeeded = $derived(runs.filter((run) => run.status === 'success').length)
  const failed = $derived(runs.filter((run) => run.status === 'failure' || run.status === 'cancelled').length)
  let expanded = $state<string | null>(null)

  async function clear(): Promise<void> {
    if (!(await askConfirm({ message: t('agent.runs.clear_confirm') }))) return
    try {
      await editor.clearHistory()
      expanded = null
      showToast(t('agent.runs.cleared'), 'success')
    } catch (error) {
      showToast(t('agent.runs.error.clear', { error: errorMessage(error) }), 'error')
    }
  }
</script>

<div class="runs-tab">
  {#if editor.running}
    <div class="run-live" role="status">
      <span class="agent-running-dot"></span>
      <span class="run-live-label">{t('agent.run.running')}</span>
      {#if startedAt}<span class="run-time">{t('agent.run.since', { time: agentTime(startedAt) })}</span>{/if}
    </div>
  {/if}
  {#if runs.length > 0}
    <div class="runs-header">
      <span class="runs-summary">
        {t('agent.runs.total', { count: runs.length })} — <span class="stat-ok">{succeeded}</span>
        {t('agent.runs.succeeded')} / <span class="stat-fail">{failed}</span>
        {t('agent.runs.failed')}
      </span>
      <button class="clear-btn" title={t('agent.runs.clear')} onclick={() => void clear()}><Trash2 size={12} /><span>{t('agent.runs.clear')}</span></button>
    </div>
  {/if}

  {#if runs.length === 0 && !editor.running}
    <p class="runs-empty">{t('agent.runs.empty')}</p>
  {:else}
    <ul class="runs-list" aria-label={t('agent.runs.list')}>
      {#each runs as run (run.id)}
        <AgentRunRow {run} open={expanded === run.id} ontoggle={() => (expanded = expanded === run.id ? null : run.id)} />
      {/each}
    </ul>
  {/if}
</div>

<style>
  .runs-tab {
    padding: 1rem 1.25rem;
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
  }
  .runs-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding-bottom: 0.5rem;
    border-bottom: 1px solid var(--border-muted);
  }
  .runs-summary {
    font-size: 0.8rem;
    color: var(--text-muted);
  }
  .stat-ok {
    color: var(--success);
    font-weight: 500;
  }
  .stat-fail {
    color: var(--danger);
    font-weight: 500;
  }
  .clear-btn {
    display: flex;
    align-items: center;
    gap: 0.3rem;
    padding: 0.2rem 0.5rem;
    border-radius: 4px;
    border: 1px solid var(--border-muted);
    background: none;
    color: var(--text-muted);
    font-size: 0.7rem;
    cursor: pointer;
  }
  .clear-btn:hover {
    color: var(--danger);
    border-color: var(--danger);
  }
  .runs-empty {
    padding: 2rem;
    text-align: center;
    color: var(--text-muted);
    font-size: 0.85rem;
    font-style: italic;
  }
  .runs-list {
    display: flex;
    flex-direction: column;
    margin: 0;
    padding: 0;
    list-style: none;
  }
  .run-live {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    padding: 0.45rem 0.6rem;
    border-radius: 6px;
    background: color-mix(in srgb, var(--accent) 8%, var(--bg-elevated));
    border: 1px solid var(--border-muted);
    font-size: 0.8rem;
  }
  .run-live-label {
    color: var(--text-strong);
    font-weight: 500;
  }
  .run-time {
    font-size: 0.75rem;
    color: var(--text-muted);
  }
</style>
