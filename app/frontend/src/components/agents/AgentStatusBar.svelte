<script lang="ts">
  import { Play, Square } from 'lucide-svelte'
  import type { AgentEditor } from '../../lib/agents/agents.svelte'
  import { untilNextRun } from '../../lib/agents/config'
  import { agentStatusLabel } from '../../lib/agents/runs'
  import type { AgentStatus } from '../../lib/api/contract.gen'
  import { t } from '../../lib/i18n'
  import { fullTime, relativeTime } from '../../lib/relativeTime'
  import { errorMessage, showToast } from '../../lib/toast.svelte'

  // 1.0's Agent tab header: Enable Agent (saved as it is ticked), the
  // status, Run Now or Cancel, when it next runs, and Save while there
  // are changes. Run Now acts on the agent as saved: with changes
  // waiting, it says to save them first.
  interface Props {
    editor: AgentEditor
  }
  let { editor }: Props = $props()

  let asking = $state(false)
  const saved = $derived(editor.agent?.config ?? null)
  const status = $derived<AgentStatus>(editor.running ? 'running' : saved?.enabled ? (saved.status === 'disabled' ? 'idle' : saved.status) : 'disabled')
  const blocked = $derived.by(() => {
    if (!editor.agent?.exists || !saved?.goal.trim()) return 'agent.run_no_goal'
    if (!saved.enabled) return 'agent.run_off'
    if (editor.dirty) return 'agent.run_unsaved'
    return ''
  })
  const next = $derived(saved?.enabled && saved.next_run_at ? untilNextRun(saved.next_run_at) : null)

  async function save(): Promise<void> {
    try {
      await editor.save()
      showToast(t('agent.saved'), 'success')
    } catch (error) {
      showToast(t('agent.error.save', { error: errorMessage(error) }), 'error')
    }
  }

  async function enable(on: boolean): Promise<void> {
    editor.draft.enabled = on
    await save()
  }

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
      if (await editor.stop()) showToast(t('agent.run_stopped'), 'info')
    } catch (error) {
      showToast(t('agent.error.stop', { error: errorMessage(error) }), 'error')
    } finally {
      asking = false
    }
  }
</script>

{#if saved}
  <div class="agent-header">
    <label class="toggle-row">
      <input type="checkbox" checked={editor.draft.enabled} disabled={editor.saving} onchange={(event) => void enable(event.currentTarget.checked)} />
      <span class="toggle-label">{t('agent.enable')}</span>
    </label>
    <span class="status-badge {status}" role="status">{agentStatusLabel(status, false)}</span>
    <div class="agent-actions-row">
      {#if editor.running}
        <button class="cancel-btn" disabled={asking} onclick={() => void stop()}><Square size={12} />{t('agent.cancel')}</button>
        {#if saved.run_started_at}
          <span class="next-run-text" title={fullTime(saved.run_started_at)}>{t('agent.running_since', { time: relativeTime(saved.run_started_at) })}</span>
        {/if}
      {:else}
        <button class="run-now-btn" disabled={asking || blocked !== ''} title={blocked ? t(blocked) : undefined} onclick={() => void run()}><Play size={14} />{t('agent.run_now')}</button>
        {#if next && saved.next_run_at}
          <span class="next-run-text" title={fullTime(saved.next_run_at)}>{next.overdue ? t('agent.run_overdue') : t('agent.next_run', { time: next.time })}</span>
        {/if}
      {/if}
      {#if editor.dirty}
        <button class="revert-btn" disabled={editor.saving} onclick={() => editor.revert()}>{t('agent.revert')}</button>
        <button class="save-btn" disabled={editor.saving} onclick={() => void save()}>{t('common.save')}</button>
      {/if}
    </div>
  </div>
  {#if blocked && !editor.running}
    <p class="blocked">{t(blocked)}</p>
  {/if}
{/if}

<style>
  .agent-header {
    display: flex;
    align-items: center;
    gap: 0.75rem;
    padding: 0.5rem 0.75rem;
    background: var(--bg-elevated);
    border: 1px solid var(--border-muted);
    border-radius: 6px;
  }
  .toggle-row {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    cursor: pointer;
  }
  .toggle-label {
    font-size: 0.85rem;
    font-weight: 500;
  }
  .status-badge {
    padding: 0.1rem 0.45rem;
    background: var(--text-muted);
    border-radius: 999px;
    color: var(--on-color);
    font-size: 0.65rem;
    font-weight: 600;
    letter-spacing: 0.03em;
    text-transform: uppercase;
  }
  .status-badge.idle {
    background: var(--success);
  }
  .status-badge.failed {
    background: var(--danger);
  }
  .status-badge.running {
    background: var(--agent-running-gradient);
    background-size: 300% 300%;
    animation: agent-neon 2s ease infinite;
    box-shadow: var(--agent-running-glow-sm);
  }
  .agent-actions-row {
    display: flex;
    align-items: center;
    gap: 0.6rem;
    margin-left: auto;
  }
  .run-now-btn,
  .cancel-btn,
  .save-btn,
  .revert-btn {
    display: flex;
    align-items: center;
    gap: 0.25rem;
    padding: 0.2rem 0.55rem;
    border: none;
    border-radius: 5px;
    font-size: 0.73rem;
    font-weight: 500;
    cursor: pointer;
    transition: filter var(--duration-fast);
  }
  .run-now-btn,
  .save-btn {
    background: var(--accent);
    color: var(--on-color);
  }
  .save-btn {
    padding: 0.2rem 0.75rem;
  }
  .revert-btn {
    background: var(--bg-surface);
    border: 1px solid var(--border-muted);
    color: var(--text-body);
  }
  .cancel-btn {
    background: var(--agent-running-gradient);
    background-size: 300% 300%;
    animation: agent-neon 2s ease infinite;
    box-shadow: var(--agent-running-glow);
    color: var(--on-color);
  }
  .run-now-btn:hover,
  .cancel-btn:hover,
  .save-btn:hover {
    filter: brightness(1.15);
  }
  button:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }
  .next-run-text {
    color: var(--text-muted);
    font-size: 0.73rem;
  }
  .blocked {
    margin: 0;
    color: var(--text-muted);
    font-size: 0.73rem;
  }
</style>
