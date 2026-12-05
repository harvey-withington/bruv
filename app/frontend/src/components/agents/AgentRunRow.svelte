<script lang="ts">
  import { CircleCheck, CircleX, Clock, Square, TriangleAlert } from 'lucide-svelte'
  import type { AgentRun } from '../../lib/api/contract.gen'
  import { agentTime, fineCost, runDuration, runError, runStatusLabel } from '../../lib/agents/runs'
  import { t } from '../../lib/i18n'
  import { fullTime } from '../../lib/relativeTime'

  // One run on a card's Runs tab, as 1.0 listed it: how it went, when, how
  // long, its tools and tokens, and what it said, on a line. Opened, it
  // shows the summary, the error, the tokens and the tools it used; the
  // model and cost are 2.0's, after them.
  interface Props {
    run: AgentRun
    open: boolean
    ontoggle: () => void
  }
  let { run, open, ontoggle }: Props = $props()

  const RUN_ICONS = { success: CircleCheck, failure: CircleX, timeout: TriangleAlert, cancelled: Square }
  const Icon = $derived(RUN_ICONS[run.status as keyof typeof RUN_ICONS] ?? Clock)
  const colour = $derived(run.status === 'success' ? 'var(--success)' : run.status === 'failure' ? 'var(--danger)' : 'var(--text-muted)')
  const error = $derived(runError(run.error))
  const tools = $derived(run.tool_calls ?? [])
</script>

<li>
  <button class="run-row" class:expanded={open} aria-expanded={open} onclick={ontoggle}>
    <span class="run-icon" style:color={colour} title={runStatusLabel(run.status)}><Icon size={14} /></span>
    <span class="run-time" title={fullTime(run.started_at)}>{agentTime(run.started_at)}</span>
    <span class="run-duration">{runDuration(run) || '—'}</span>
    <span class="run-badge">{t('agent.run.tool_count', { count: tools.length })}</span>
    {#if run.tokens_used}<span class="run-badge accent">{t('agent.run.tokens_short', { count: run.tokens_used.toLocaleString() })}</span>{/if}
    <span class="run-preview">{error || run.summary || t('agent.run.no_summary')}</span>
  </button>
  {#if open}
    <div class="run-detail">
      {#if run.summary}
        <div class="detail-field">
          <span class="detail-label">{t('agent.run.summary')}</span>
          <p class="detail-value">{run.summary}</p>
        </div>
      {/if}
      {#if run.error}
        <div class="detail-field detail-error">
          <span class="detail-label">{t('agent.run.error')}</span>
          <p class="detail-value">{error}</p>
        </div>
      {/if}
      {#if run.tokens_used}
        <div class="detail-field">
          <span class="detail-label">{t('agent.run.tokens')}</span>
          <span class="detail-value">{run.tokens_used.toLocaleString()}</span>
        </div>
      {/if}
      {#if tools.length}
        <div class="detail-field">
          <span class="detail-label">{t('agent.run.tools_used')}</span>
          <span class="detail-value tools-list">{tools.map((call) => call.tool).join(', ')}</span>
        </div>
      {/if}
      {#if run.model_used}
        <div class="detail-field">
          <span class="detail-label">{t('agent.run.model')}</span>
          <span class="detail-value">{run.model_used}</span>
        </div>
      {/if}
      {#if run.cost_usd}
        <div class="detail-field">
          <span class="detail-label">{t('agent.run.cost')}</span>
          <span class="detail-value">{fineCost(run.cost_usd)}</span>
        </div>
      {/if}
    </div>
  {/if}
</li>

<style>
  .run-row {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    padding: 0.45rem 0.6rem;
    width: 100%;
    background: none;
    border: none;
    border-bottom: 1px solid var(--border-muted);
    color: var(--text-body);
    cursor: pointer;
    font-size: 0.8rem;
    text-align: left;
    transition: background var(--duration-fast);
  }
  .run-row:hover {
    background: var(--bg-hover);
  }
  li:first-child .run-row {
    border-top: 1px solid var(--border-muted);
  }
  .run-icon {
    display: flex;
    flex-shrink: 0;
  }
  .run-time {
    font-size: 0.75rem;
    color: var(--text-muted);
    flex-shrink: 0;
    min-width: 4rem;
  }
  .run-duration {
    font-size: 0.7rem;
    color: var(--text-faint);
    flex-shrink: 0;
    min-width: 3rem;
  }
  .run-badge {
    font-size: 0.65rem;
    padding: 0.05rem 0.35rem;
    border-radius: 3px;
    background: var(--bg-elevated);
    border: 1px solid var(--border-muted);
    color: var(--text-muted);
    flex-shrink: 0;
    white-space: nowrap;
  }
  .run-badge.accent {
    background: color-mix(in srgb, var(--accent) 10%, var(--bg-elevated));
  }
  .run-preview {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    font-size: 0.75rem;
    color: var(--text-secondary);
  }
  .run-detail {
    padding: 0.6rem 1rem;
    background: var(--bg-elevated);
    border-bottom: 1px solid var(--border-muted);
    display: flex;
    flex-direction: column;
    gap: 0.4rem;
  }
  .detail-field {
    display: flex;
    flex-direction: column;
    gap: 0.1rem;
  }
  .detail-label {
    font-size: 0.65rem;
    font-weight: 600;
    text-transform: uppercase;
    letter-spacing: 0.04em;
    color: var(--text-faint);
  }
  .detail-value {
    font-size: 0.8rem;
    color: var(--text-body);
    margin: 0;
    line-height: 1.4;
  }
  .detail-error .detail-value {
    color: var(--danger);
  }
  .tools-list {
    font-family: monospace;
    font-size: 0.75rem;
  }
</style>
