<script lang="ts">
  import { CircleCheck, CircleX, Clock, TriangleAlert } from 'lucide-svelte'
  import { agentTime, fineCost, runSecondsText, runStatusLabel } from '../../lib/agents/runs'
  import type { AgentRunEntry } from '../../lib/api/contract.gen'
  import { t } from '../../lib/i18n'

  // 1.0's Run History on the Agents page: the latest runs of every agent,
  // a row each. A row opens its card.
  interface Props {
    runs: readonly AgentRunEntry[]
    onopen: (cardId: string) => void
  }
  let { runs, onopen }: Props = $props()

  const RUN_ICONS = { success: CircleCheck, failure: CircleX, timeout: TriangleAlert }
  const runIcon = (status: string) => RUN_ICONS[status as keyof typeof RUN_ICONS] ?? Clock
  const runColour = (status: string): string => (status === 'success' ? 'var(--success)' : status === 'failure' ? 'var(--danger)' : 'var(--text-muted)')

  function onkeydown(event: KeyboardEvent, cardId: string): void {
    if (event.key !== 'Enter' && event.key !== ' ') return
    event.preventDefault()
    onopen(cardId)
  }
</script>

{#if runs.length === 0}
  <div class="empty-state">
    <Clock size={32} strokeWidth={1} />
    <p>{t('agents.no_runs')}</p>
  </div>
{:else}
  <div class="run-history" role="table" aria-label={t('agents.tab.history')}>
    <div class="run-header" role="row">
      <span role="columnheader"></span>
      <span role="columnheader">{t('agents.col.card')}</span>
      <span role="columnheader">{t('agents.col.time')}</span>
      <span role="columnheader">{t('agents.col.duration')}</span>
      <span role="columnheader">{t('agents.col.tools')}</span>
      <span role="columnheader">{t('agents.col.tokens')}</span>
      <span role="columnheader">{t('agents.col.cost')}</span>
      <span role="columnheader">{t('agents.col.summary')}</span>
    </div>
    {#each runs as run (`${run.card_id}:${run.id}`)}
      {@const RunIcon = runIcon(run.status)}
      <div class="run-row" role="row" tabindex="0" onclick={() => onopen(run.card_id)} onkeydown={(event) => onkeydown(event, run.card_id)}>
        <span class="rh-status" role="cell" style:color={runColour(run.status)} title={runStatusLabel(run.status)}><RunIcon size={13} /></span>
        <span class="rh-card" role="cell">{run.card_title}</span>
        <span class="rh-time" role="cell">{agentTime(run.started_at)}</span>
        <span class="rh-duration" role="cell">{runSecondsText(run)}</span>
        <span class="rh-tools" role="cell">{run.tool_calls?.length ?? 0}</span>
        <span class="rh-tokens" role="cell">{run.tokens_used ? run.tokens_used.toLocaleString() : '-'}</span>
        <span class="rh-cost" role="cell">{fineCost(run.cost_usd)}{#if run.model_used}{' '}<span class="rh-model">{run.model_used}</span>{/if}</span>
        <span class="rh-summary" role="cell">{run.error || run.summary || ''}</span>
      </div>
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
  .run-history {
    display: flex;
    flex-direction: column;
  }
  .run-header,
  .run-row {
    display: grid;
    grid-template-columns: 24px 1fr 90px 65px 55px 85px 90px 2fr;
    gap: 0.5rem;
    padding: 0.4rem 0.5rem;
    align-items: center;
  }
  .run-header {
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
  .run-row {
    font-size: 0.78rem;
    color: var(--text-body);
    border-bottom: 1px solid var(--border-muted);
    cursor: pointer;
    transition: background 0.1s;
  }
  .run-row:hover {
    background: var(--bg-subtle-hover);
  }
  .rh-status {
    display: flex;
    align-items: center;
    justify-content: center;
  }
  .rh-card {
    font-weight: 500;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    min-width: 0;
  }
  .rh-time {
    font-size: 0.72rem;
    color: var(--text-muted);
    white-space: nowrap;
  }
  .rh-duration {
    font-size: 0.72rem;
    color: var(--text-faint);
    font-family: monospace;
    white-space: nowrap;
  }
  .rh-tools {
    font-size: 0.72rem;
    color: var(--text-faint);
    white-space: nowrap;
  }
  .rh-tokens {
    font-size: 0.72rem;
    color: var(--text-muted);
    font-family: monospace;
    white-space: nowrap;
  }
  .rh-cost {
    font-size: 0.72rem;
    color: var(--text-muted);
    font-family: monospace;
    white-space: nowrap;
    min-width: 5.5rem;
    flex-shrink: 0;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .rh-model {
    font-size: 0.6rem;
    color: var(--text-faint);
    font-family: sans-serif;
  }
  .rh-summary {
    font-size: 0.72rem;
    color: var(--text-muted);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    min-width: 0;
  }
</style>
