<script lang="ts">
  import { Play, Square } from 'lucide-svelte'
  import type { AgentEditor } from '../../lib/agents/agents.svelte'
  import { agentStatusLabel } from '../../lib/agents/runs'
  import { t } from '../../lib/i18n'
  import { fullTime, relativeTime } from '../../lib/relativeTime'
  import { errorMessage, showToast } from '../../lib/toast.svelte'
  import Spinner from '../Spinner.svelte'

  // What the agent is doing now and when it runs next, with Run now and
  // Stop. Both act on the agent as saved: with changes waiting, Run now
  // says to save them first.
  interface Props {
    editor: AgentEditor
  }
  let { editor }: Props = $props()

  let asking = $state(false)
  const saved = $derived(editor.agent?.config ?? null)
  const blocked = $derived.by(() => {
    if (!editor.agent?.exists || !saved?.goal.trim()) return 'agent.run_no_goal'
    if (!saved.enabled) return 'agent.run_off'
    if (editor.dirty) return 'agent.run_unsaved'
    return ''
  })

  async function run(): Promise<void> {
    asking = true
    try {
      await editor.run()
      showToast(t('agent.run_started'), 'success')
    } catch (error) {
      showToast(t('agent.error.run', { error: errorMessage(error) }), 'error')
    } finally {
      asking = false
    }
  }

  async function stop(): Promise<void> {
    asking = true
    try {
      if (await editor.stop()) showToast(t('agent.run_stopped'), 'success')
    } catch (error) {
      showToast(t('agent.error.stop', { error: errorMessage(error) }), 'error')
    } finally {
      asking = false
    }
  }
</script>

{#if saved}
  <div class="bar">
    <span class="status {editor.running ? 'running' : saved.status}" role="status">
      {#if editor.running}<Spinner size={12} />{/if}
      {agentStatusLabel(saved.status, editor.running)}
    </span>
    <span class="when">
      {#if editor.running && saved.run_started_at}
        {t('agent.running_since', { time: relativeTime(saved.run_started_at) })}
      {:else if saved.enabled && saved.next_run_at}
        <span title={fullTime(saved.next_run_at)}>{t('agent.next_run', { time: fullTime(saved.next_run_at) })}</span>
      {:else if saved.last_run_at}
        <span title={fullTime(saved.last_run_at)}>{t('agent.last_run', { time: relativeTime(saved.last_run_at) })}</span>
      {:else}
        {t('agent.never_ran')}
      {/if}
    </span>
    {#if editor.running}
      <button class="btn" disabled={asking} title={t('agent.stop_hint')} onclick={() => void stop()}><Square size={14} />{t('agent.stop')}</button>
    {:else}
      <button class="btn" disabled={asking || blocked !== ''} title={t(blocked || 'agent.run_hint')} onclick={() => void run()}><Play size={14} />{t('agent.run')}</button>
    {/if}
  </div>
  {#if blocked && !editor.running}
    <p class="form-hint">{t(blocked)}</p>
  {/if}
{/if}

<style>
  .bar {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-2) var(--space-3);
  }
  .status {
    display: inline-flex;
    align-items: center;
    gap: var(--space-1);
    padding: 0 var(--space-2);
    background: var(--bg-subtle);
    border: 1px solid var(--border);
    border-radius: var(--radius-sm);
    color: var(--text-body);
    font-size: var(--text-sm);
    font-weight: 600;
    line-height: 1.8;
  }
  .status.running {
    background: var(--info-bg);
    border-color: var(--info-border);
    color: var(--info-text);
  }
  .status.failed {
    background: var(--danger-bg);
    border-color: var(--danger-border);
    color: var(--danger-text);
  }
  .status.idle {
    background: var(--success-bg);
    border-color: var(--success-border);
    color: var(--success-text);
  }
  .when {
    flex: 1;
    min-width: 8rem;
    color: var(--text-muted);
    font-size: var(--text-sm);
  }
</style>
