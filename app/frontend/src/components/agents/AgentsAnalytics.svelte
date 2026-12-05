<script lang="ts">
  import type { AgentRunEntry, AgentStats } from '../../lib/api/contract.gen'
  import { dailyCounts, fineCost, shortTokens, usageByAgent } from '../../lib/agents/runs'
  import { t } from '../../lib/i18n'

  // 1.0's analytics under the agent table: runs and tokens a day over the
  // last fortnight, tokens by agent (a row opens its card) and cost by
  // model. Each bar says its numbers in its tooltip.
  interface Props {
    runs: readonly AgentRunEntry[]
    stats: AgentStats | null
    onopen: (cardId: string) => void
    /** Today, for the charts' last day. */
    now?: number
  }
  let { runs, stats, onopen, now = Date.now() }: Props = $props()

  const DAYS = 14
  const days = $derived(dailyCounts(runs, DAYS, now))
  const mostRuns = $derived(Math.max(1, ...days.map((day) => day.succeeded + day.failed)))
  const mostTokens = $derived(Math.max(1, ...days.map((day) => day.tokens)))
  const usage = $derived(usageByAgent(runs))
  const heaviest = $derived(Math.max(1, ...usage.map((row) => row.tokens)))
  const costs = $derived([...(stats?.cost_by_model ?? [])].sort((a, b) => b.cost_usd - a.cost_usd))
  const dearest = $derived(Math.max(1, ...costs.map((cost) => cost.cost_usd)))
  const share = (part: number, whole: number): string => `${(part / whole) * 100}%`
</script>

<div class="analytics-grid">
  <div class="chart-card">
    <h3 class="chart-title">{t('agents.chart.runs')}</h3>
    <div class="bar-chart">
      {#each days as day (day.day)}
        <div class="bar-col" title={t('agents.chart.runs_day', { day: day.day, succeeded: day.succeeded, failed: day.failed })}>
          <div class="bar-stack">
            {#if day.failed > 0}<div class="bar bar-failed" style:height={share(day.failed, mostRuns)}></div>{/if}
            {#if day.succeeded > 0}<div class="bar bar-success" style:height={share(day.succeeded, mostRuns)}></div>{/if}
          </div>
          <span class="bar-label">{day.day.slice(8)}</span>
        </div>
      {/each}
    </div>
    <div class="chart-legend">
      <span class="legend-item"><span class="legend-dot legend-success"></span> {t('agents.chart.success')}</span>
      <span class="legend-item"><span class="legend-dot legend-failed"></span> {t('agents.chart.failure')}</span>
    </div>
  </div>

  <div class="chart-card">
    <h3 class="chart-title">{t('agents.chart.tokens')}</h3>
    <div class="bar-chart">
      {#each days as day (day.day)}
        <div class="bar-col" title={t('agents.chart.tokens_day', { day: day.day, count: day.tokens.toLocaleString() })}>
          <div class="bar-stack">
            {#if day.tokens > 0}<div class="bar bar-tokens" style:height={share(day.tokens, mostTokens)}></div>{/if}
          </div>
          <span class="bar-label">{day.day.slice(8)}</span>
        </div>
      {/each}
    </div>
  </div>

  <div class="chart-card chart-card-wide">
    <h3 class="chart-title">{t('agents.chart.by_agent')}</h3>
    {#if usage.length === 0}
      <p class="chart-empty">{t('agents.chart.no_tokens')}</p>
    {:else}
      <div class="breakdown-list">
        {#each usage as row (row.cardId)}
          <button class="breakdown-row" onclick={() => onopen(row.cardId)}>
            <span class="breakdown-title">{row.title}</span>
            <span class="breakdown-runs">{t('agents.chart.agent_runs', { count: row.runs })}</span>
            <span class="breakdown-bar-wrap"><span class="breakdown-bar" style:width={share(row.tokens, heaviest)}></span></span>
            <span class="breakdown-tokens">{shortTokens(row.tokens)}</span>
          </button>
        {/each}
      </div>
    {/if}
  </div>

  <div class="chart-card chart-card-wide">
    <h3 class="chart-title">{t('agents.chart.by_model')}</h3>
    {#if costs.length === 0}
      <p class="chart-empty">{t('agents.chart.no_tokens')}</p>
    {:else}
      <div class="breakdown-list">
        {#each costs as cost (cost.model)}
          <div class="breakdown-row">
            <span class="breakdown-title">{cost.model}</span>
            <span class="breakdown-bar-wrap"><span class="breakdown-bar breakdown-bar-cost" style:width={share(cost.cost_usd, dearest)}></span></span>
            <span class="breakdown-tokens">{fineCost(cost.cost_usd)}</span>
          </div>
        {/each}
      </div>
    {/if}
  </div>
</div>

<style>
  .analytics-grid {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 0.75rem;
  }
  .chart-card {
    border: 1px solid var(--border-muted);
    border-radius: 8px;
    padding: 0.75rem;
    background: var(--bg-elevated);
  }
  .chart-card-wide {
    grid-column: 1 / -1;
  }
  .chart-title {
    margin: 0 0 0.6rem 0;
    font-size: 0.72rem;
    font-weight: 600;
    text-transform: uppercase;
    letter-spacing: 0.04em;
    color: var(--text-faint);
  }
  .chart-empty {
    font-size: 0.8rem;
    color: var(--text-muted);
    text-align: center;
    padding: 1rem;
  }
  .bar-chart {
    display: flex;
    align-items: flex-end;
    gap: 3px;
    height: 120px;
    padding-bottom: 1.2rem;
    position: relative;
  }
  .bar-col {
    flex: 1;
    display: flex;
    flex-direction: column;
    align-items: center;
    height: 100%;
    position: relative;
  }
  .bar-stack {
    flex: 1;
    width: 100%;
    display: flex;
    flex-direction: column;
    justify-content: flex-end;
    gap: 1px;
  }
  .bar {
    width: 100%;
    border-radius: 2px 2px 0 0;
    min-height: 1px;
    transition: height 0.3s ease;
  }
  .bar-success {
    background: var(--success);
  }
  .bar-failed {
    background: var(--danger);
  }
  .bar-tokens {
    background: var(--accent);
    opacity: 0.7;
  }
  .bar-label {
    position: absolute;
    bottom: 0;
    font-size: 0.55rem;
    color: var(--text-faint);
  }
  .chart-legend {
    display: flex;
    gap: 0.75rem;
    margin-top: 0.4rem;
    justify-content: center;
  }
  .legend-item {
    display: flex;
    align-items: center;
    gap: 0.25rem;
    font-size: 0.65rem;
    color: var(--text-muted);
  }
  .legend-dot {
    width: 8px;
    height: 8px;
    border-radius: 2px;
  }
  .legend-success {
    background: var(--success);
  }
  .legend-failed {
    background: var(--danger);
  }
  .breakdown-list {
    display: flex;
    flex-direction: column;
    gap: 0.3rem;
  }
  .breakdown-row {
    display: grid;
    grid-template-columns: 1fr 70px 1fr 70px;
    gap: 0.5rem;
    align-items: center;
    padding: 0.3rem 0.25rem;
    border-radius: 4px;
    cursor: pointer;
    transition: background 0.1s;
  }
  button.breakdown-row {
    width: 100%;
    background: none;
    border: none;
    color: inherit;
    font: inherit;
    text-align: left;
  }
  .breakdown-row:hover {
    background: var(--bg-subtle-hover);
  }
  .breakdown-title {
    font-size: 0.78rem;
    font-weight: 500;
    color: var(--text-body);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .breakdown-runs {
    font-size: 0.68rem;
    color: var(--text-faint);
    text-align: right;
  }
  .breakdown-bar-wrap {
    height: 6px;
    background: var(--bg-surface);
    border-radius: 3px;
    overflow: hidden;
  }
  .breakdown-bar {
    display: block;
    height: 100%;
    background: var(--accent);
    border-radius: 3px;
    transition: width 0.3s ease;
  }
  .breakdown-bar-cost {
    background: var(--success);
  }
  .breakdown-tokens {
    font-size: 0.75rem;
    font-weight: 600;
    color: var(--text-body);
    text-align: right;
    font-family: monospace;
  }
</style>
