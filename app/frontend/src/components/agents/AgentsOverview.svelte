<script lang="ts">
  import { CircleCheck, CircleX, Clock, Play, Square, Timer, TriangleAlert } from 'lucide-svelte'
  import type { Agents } from '../../lib/agents/agents.svelte'
  import { agentStatusLabel, agentTime, truncate } from '../../lib/agents/runs'
  import type { AgentStatus, AgentSummary } from '../../lib/api/contract.gen'
  import { t } from '../../lib/i18n'
  import { errorMessage, showToast } from '../../lib/toast.svelte'

  // 1.0's agent table on the Agents page: every agent in the vault, the
  // running ones first, then those switched on; how each last did and
  // when it runs next. A row opens its card; its button runs or cancels it.
  interface Props {
    agents: Agents
    onopen: (cardId: string) => void
  }
  let { agents, onopen }: Props = $props()

  const rows = $derived(
    [...agents.list.items].sort((a, b) => {
      if (a.running !== b.running) return a.running ? -1 : 1
      if (a.config.enabled !== b.config.enabled) return a.config.enabled ? -1 : 1
      return a.card_title.localeCompare(b.card_title)
    }),
  )

  const STATUS_COLOURS: Record<string, string> = { idle: 'var(--success)', running: 'var(--info)', failed: 'var(--danger)' }
  const statusColour = (status: string): string => STATUS_COLOURS[status] ?? 'var(--text-muted)'
  const shownStatus = (agent: AgentSummary): AgentStatus => (!agent.config.enabled ? 'disabled' : agent.running ? 'running' : agent.config.status)
  const runColour = (status: string): string => statusColour(status === 'success' ? 'idle' : status === 'failure' ? 'failed' : 'disabled')
  const RUN_ICONS = { success: CircleCheck, failure: CircleX, timeout: TriangleAlert }
  const runIcon = (status: string) => RUN_ICONS[status as keyof typeof RUN_ICONS] ?? Clock

  async function trigger(event: Event, cardId: string): Promise<void> {
    event.stopPropagation()
    try {
      await agents.run(cardId)
      showToast(t('agents.triggered'), 'success')
    } catch (error) {
      showToast(t('agents.error.run', { error: errorMessage(error) }), 'error')
    }
  }

  async function cancel(event: Event, cardId: string): Promise<void> {
    event.stopPropagation()
    try {
      await agents.stop(cardId)
      showToast(t('agents.cancelled'), 'info')
    } catch (error) {
      showToast(t('agents.error.stop', { error: errorMessage(error) }), 'error')
    }
  }

  function onkeydown(event: KeyboardEvent, cardId: string): void {
    if (event.target !== event.currentTarget || (event.key !== 'Enter' && event.key !== ' ')) return
    event.preventDefault()
    onopen(cardId)
  }
</script>

{#if rows.length === 0}
  <div class="empty-state">
    <Timer size={32} strokeWidth={1} />
    <p>{t('agents.empty')}</p>
  </div>
{:else}
  <div class="agent-table" role="table" aria-label={t('agents.tab.overview')}>
    <div class="table-header" role="row">
      <span class="col-status" role="columnheader">{t('agents.col.status')}</span>
      <span role="columnheader">{t('agents.col.card')}</span>
      <span role="columnheader">{t('agents.col.schedule')}</span>
      <span role="columnheader">{t('agents.col.last_run')}</span>
      <span role="columnheader">{t('agents.col.next_run')}</span>
      <span role="columnheader">{t('agents.col.tokens_used')}</span>
      <span role="columnheader"></span>
    </div>
    {#each rows as agent (agent.card_id)}
      {@const last = agent.last_run}
      {@const RunIcon = runIcon(last?.status ?? '')}
      <div class="table-row" class:disabled={!agent.config.enabled} class:running={agent.running} role="row" tabindex="0" onclick={() => onopen(agent.card_id)} onkeydown={(event) => onkeydown(event, agent.card_id)}>
        <span class="col-status" role="cell">
          <span class="status-dot" style:background={statusColour(shownStatus(agent))}></span>
          <span class="status-text">{agentStatusLabel(shownStatus(agent), false)}</span>
        </span>
        <span class="col-title" role="cell">
          <span class="agent-title">{agent.card_title}</span>
          {#if agent.config.goal}<span class="agent-goal">{truncate(agent.config.goal, 60)}</span>{/if}
        </span>
        <span class="col-schedule" role="cell">
          {agent.config.schedule || '-'}
          {#if agent.config.one_shot}<span class="schedule-badge badge-oneshot">{t('agents.badge.one_shot')}</span>{/if}
          {#if agent.config.start_date || agent.config.end_date}<span class="schedule-badge badge-dated">{t('agents.badge.dated')}</span>{/if}
        </span>
        <span class="col-run" role="cell">
          {#if last}<span class="run-status-icon" style:color={runColour(last.status)}><RunIcon size={12} /></span>{/if}
          <span>{agentTime(last?.started_at)}</span>
        </span>
        <span class="col-run" role="cell">{agentTime(agent.config.next_run_at)}</span>
        <span class="col-tokens" role="cell">{last?.tokens_used ? last.tokens_used.toLocaleString() : '-'}</span>
        <span class="col-actions" role="cell">
          {#if agent.running}
            <button class="action-btn action-cancel" title={t('agents.cancel')} aria-label={t('agents.cancel')} onclick={(event) => void cancel(event, agent.card_id)}><Square size={12} /></button>
          {:else if agent.config.enabled}
            <button class="action-btn action-run" title={t('agents.run_now')} aria-label={t('agents.run_now')} onclick={(event) => void trigger(event, agent.card_id)}><Play size={12} /></button>
          {/if}
        </span>
      </div>
      {#if last?.error}<div class="row-error">{truncate(last.error, 120)}</div>{/if}
    {/each}
  </div>
{/if}

<style>
  .empty-state {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 0.5rem;
    padding: 3rem;
    color: var(--text-muted);
    text-align: center;
  }
  .table-header,
  .table-row {
    display: grid;
    grid-template-columns: 100px 1fr 90px 100px 90px 80px 50px;
    gap: 0.5rem;
  }
  .table-header {
    padding: 0.4rem 0.5rem;
    font-size: 0.65rem;
    font-weight: 600;
    text-transform: uppercase;
    letter-spacing: 0.04em;
    color: var(--text-faint);
    border-bottom: 1px solid var(--border-muted);
    position: sticky;
    top: 0;
    background: var(--bg-base);
    z-index: 1;
  }
  .table-row {
    padding: 0.5rem 0.5rem;
    border-bottom: 1px solid var(--border-muted);
    font-size: 0.78rem;
    color: var(--text-body);
    cursor: pointer;
    transition: background 0.1s;
    align-items: center;
  }
  .table-row:hover {
    background: var(--bg-subtle-hover);
  }
  .table-row.disabled {
    opacity: 0.5;
  }
  .col-status {
    display: flex;
    align-items: center;
    gap: 0.35rem;
  }
  .status-dot {
    width: 8px;
    height: 8px;
    border-radius: 50%;
    flex-shrink: 0;
  }
  .status-text {
    font-size: 0.7rem;
    text-transform: capitalize;
  }
  .table-row.running .status-dot {
    background: var(--agent-running-gradient) !important;
    background-size: 300% 300%;
    animation: agent-neon 2s ease infinite;
    box-shadow: var(--agent-running-glow-sm);
  }
  .col-title {
    display: flex;
    flex-direction: column;
    gap: 0.1rem;
    min-width: 0;
  }
  .agent-title {
    font-weight: 500;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .agent-goal {
    font-size: 0.68rem;
    color: var(--text-muted);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .col-schedule {
    font-size: 0.72rem;
    color: var(--text-muted);
    font-family: monospace;
    display: flex;
    align-items: center;
    gap: 0.25rem;
    flex-wrap: wrap;
  }
  .schedule-badge {
    font-size: 0.55rem;
    font-weight: 700;
    padding: 0.05rem 0.3rem;
    border-radius: 999px;
    line-height: 1.3;
    font-family: sans-serif;
  }
  .badge-oneshot {
    background: color-mix(in srgb, var(--accent) 15%, var(--bg-elevated));
    color: var(--accent);
    border: 1px solid var(--accent);
  }
  .badge-dated {
    background: var(--success-bg);
    color: var(--success-text);
    border: 1px solid var(--success-border);
    font-size: 0.6rem;
  }
  .col-run {
    display: flex;
    align-items: center;
    gap: 0.25rem;
    font-size: 0.72rem;
    color: var(--text-muted);
  }
  .run-status-icon {
    display: flex;
    align-items: center;
    flex-shrink: 0;
  }
  .col-tokens {
    font-size: 0.72rem;
    color: var(--text-muted);
    font-family: monospace;
  }
  .col-actions {
    display: flex;
    justify-content: flex-end;
  }
  .action-btn {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 24px;
    height: 24px;
    border: none;
    border-radius: 4px;
    cursor: pointer;
    transition: filter 0.1s;
  }
  .action-run {
    background: var(--accent);
    color: var(--on-color);
  }
  .action-cancel {
    background: var(--agent-running-gradient);
    background-size: 300% 300%;
    animation: agent-neon 2s ease infinite;
    color: var(--on-color);
    box-shadow: var(--agent-running-glow);
  }
  .action-btn:hover {
    filter: brightness(1.15);
  }
  .row-error {
    padding: 0.15rem 0.5rem 0.4rem 0.5rem;
    font-size: 0.68rem;
    color: var(--danger);
    border-bottom: 1px solid var(--border-muted);
    padding-left: calc(0.5rem + 100px + 0.5rem);
  }
</style>
