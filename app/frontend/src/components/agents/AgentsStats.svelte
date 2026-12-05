<script lang="ts">
  import type { AgentStats } from '../../lib/api/contract.gen'
  import { shortTokens, successRate } from '../../lib/agents/runs'
  import { t } from '../../lib/i18n'

  // 1.0's stats bar along the top of the Agents page: agents on, runs,
  // how many succeeded, tokens and what they cost. Zeros until the
  // figures are read.
  interface Props {
    stats: AgentStats | null
  }
  let { stats }: Props = $props()

  const figures = $derived(stats ?? { agents: 0, enabled: 0, runs: 0, succeeded: 0, tokens: 0, cost_usd: 0, cost_today: 0, cost_week: 0 })
  const usd = (amount: number): string => `$${amount.toFixed(2)}`
</script>

<div class="stats-bar">
  <div class="stat-card">
    <div class="stat-value">{figures.enabled}<span class="stat-secondary">/ {figures.agents}</span></div>
    <div class="stat-label">{t('agents.stat.active')}</div>
  </div>
  <div class="stat-card">
    <div class="stat-value">{figures.runs}</div>
    <div class="stat-label">{t('agents.stat.runs')}</div>
  </div>
  <div class="stat-card">
    <div class="stat-value">{successRate(figures.succeeded, figures.runs)}<span class="stat-unit">%</span></div>
    <div class="stat-label">{t('agents.stat.success_rate')}</div>
  </div>
  <div class="stat-card">
    <div class="stat-value">{shortTokens(figures.tokens)}</div>
    <div class="stat-label">{t('agents.stat.tokens')}</div>
  </div>
  <div class="stat-card">
    <div class="stat-value">{usd(figures.cost_usd)}</div>
    <div class="stat-label">{t('agents.stat.cost')}</div>
    <div class="stat-sub">{t('agents.stat.cost_recent', { today: usd(figures.cost_today), week: usd(figures.cost_week) })}</div>
  </div>
</div>

<style>
  .stats-bar {
    display: flex;
    gap: 0.6rem;
    flex-shrink: 0;
  }
  .stat-card {
    flex: 1;
    padding: 0.6rem 0.75rem;
    border: 1px solid var(--border-muted);
    border-radius: 8px;
    background: var(--bg-elevated);
  }
  .stat-value {
    font-size: 1.4rem;
    font-weight: 700;
    color: var(--text-strong);
    line-height: 1.2;
  }
  .stat-secondary,
  .stat-unit {
    font-size: 0.85rem;
    font-weight: 400;
    color: var(--text-muted);
  }
  .stat-label {
    font-size: 0.65rem;
    font-weight: 600;
    text-transform: uppercase;
    letter-spacing: 0.04em;
    color: var(--text-faint);
    margin-top: 0.15rem;
  }
  .stat-sub {
    font-size: 0.62rem;
    color: var(--text-muted);
    margin-top: 0.1rem;
  }
</style>
