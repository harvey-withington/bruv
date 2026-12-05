<script lang="ts">
  import type { AgentRunEntry, AgentStats } from '../../lib/api/contract.gen'
  import { costText, dailyCounts, usageByAgent } from '../../lib/agents/runs'
  import { t } from '../../lib/i18n'

  // What the agents have used, from the runs each still holds: runs and
  // tokens a day over the last fortnight, and tokens by agent and cost by
  // model. Every bar says its numbers in its tooltip and to a screen
  // reader, so the colours only repeat what is written.
  interface Props {
    runs: readonly AgentRunEntry[]
    stats: AgentStats | null
    /** Today, for the charts' last day. */
    now?: number
  }
  let { runs, stats, now = Date.now() }: Props = $props()

  const DAYS = 14
  const days = $derived(dailyCounts(runs, DAYS, now))
  const mostRuns = $derived(Math.max(1, ...days.map((day) => day.succeeded + day.failed)))
  const mostTokens = $derived(Math.max(1, ...days.map((day) => day.tokens)))
  const usage = $derived(usageByAgent(runs))
  const heaviest = $derived(Math.max(1, ...usage.map((row) => row.tokens)))
  const costs = $derived(stats?.cost_by_model ?? [])
  const share = (part: number, whole: number): string => `${Math.round((part / whole) * 100)}%`
</script>

{#if runs.length === 0}
  <p class="empty-note">{t('agents.no_runs')}</p>
{:else}
  <section>
    <h4>{t('agents.chart.runs', { days: DAYS })}</h4>
    <ol class="chart" aria-label={t('agents.chart.runs', { days: DAYS })}>
      {#each days as day (day.day)}
        {@const label = t('agents.chart.runs_day', { day: day.day, succeeded: day.succeeded, failed: day.failed })}
        <li title={label} aria-label={label}>
          <span class="bar failed" style:height={share(day.failed, mostRuns)}></span>
          <span class="bar succeeded" style:height={share(day.succeeded, mostRuns)}></span>
        </li>
      {/each}
    </ol>
    <p class="form-hint">{t('agents.chart.runs_legend')}</p>
  </section>

  <section>
    <h4>{t('agents.chart.tokens', { days: DAYS })}</h4>
    <ol class="chart" aria-label={t('agents.chart.tokens', { days: DAYS })}>
      {#each days as day (day.day)}
        {@const label = t('agents.chart.tokens_day', { day: day.day, count: day.tokens.toLocaleString() })}
        <li title={label} aria-label={label}>
          <span class="bar tokens" style:height={share(day.tokens, mostTokens)}></span>
        </li>
      {/each}
    </ol>
  </section>

  <section>
    <h4>{t('agents.chart.by_agent')}</h4>
    {#if usage.length === 0}
      <p class="empty-note">{t('agents.chart.no_tokens')}</p>
    {:else}
      <ul class="rows" aria-label={t('agents.chart.by_agent')}>
        {#each usage as row (row.cardId)}
          <li>
            <span class="who">{row.title}</span>
            <span class="track"><span class="fill" style:width={share(row.tokens, heaviest)}></span></span>
            <span class="amount">{t('agents.chart.agent_usage', { tokens: row.tokens.toLocaleString(), runs: row.runs })}</span>
          </li>
        {/each}
      </ul>
    {/if}
  </section>

  {#if costs.length > 0}
    <section>
      <h4>{t('agents.chart.by_model')}</h4>
      <ul class="rows" aria-label={t('agents.chart.by_model')}>
        {#each costs as cost (cost.model)}
          <li>
            <span class="who">{cost.model}</span>
            <span class="amount">{costText(cost.cost_usd)}</span>
          </li>
        {/each}
      </ul>
    </section>
  {/if}
{/if}

<style>
  section {
    margin-bottom: var(--space-4);
  }
  h4 {
    margin: 0 0 var(--space-2);
    font-size: var(--text-md);
  }
  .chart {
    display: flex;
    align-items: stretch;
    gap: var(--space-1);
    height: 7rem;
    margin: 0;
    padding: 0;
    border-bottom: 1px solid var(--border);
    list-style: none;
  }
  .chart li {
    flex: 1;
    display: flex;
    flex-direction: column;
    justify-content: flex-end;
  }
  .bar {
    display: block;
    min-height: 0;
  }
  .bar.succeeded {
    background: var(--success);
  }
  .bar.failed {
    background: var(--danger);
  }
  .bar.tokens {
    background: var(--accent);
  }
  .rows {
    display: grid;
    gap: var(--space-1);
    margin: 0;
    padding: 0;
    list-style: none;
  }
  .rows li {
    display: flex;
    align-items: center;
    gap: var(--space-3);
  }
  .who {
    flex: none;
    width: 12rem;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .track {
    flex: 1;
    height: var(--space-2);
    background: var(--bg-subtle);
    border-radius: var(--radius-sm);
  }
  .fill {
    display: block;
    height: 100%;
    background: var(--accent);
    border-radius: var(--radius-sm);
  }
  .amount {
    flex: none;
    color: var(--text-muted);
    font-size: var(--text-sm);
  }
</style>
