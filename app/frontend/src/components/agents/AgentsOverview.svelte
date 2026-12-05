<script lang="ts">
  import type { Agents } from '../../lib/agents/agents.svelte'
  import { agentStatusLabel, costText, successRate } from '../../lib/agents/runs'
  import { t } from '../../lib/i18n'
  import { fullTime, relativeTime } from '../../lib/relativeTime'
  import { errorMessage, showToast } from '../../lib/toast.svelte'
  import Toggle from '../Toggle.svelte'

  // The vault's agents at a glance: the totals, the switch that holds
  // every scheduled run back, and each agent with how it last did.
  interface Props {
    agents: Agents
    onopen: (cardId: string) => void
  }
  let { agents, onopen }: Props = $props()

  const stats = $derived(agents.stats)
  const rate = $derived(stats ? successRate(stats.succeeded, stats.failed) : null)
  const scheduler = $derived(agents.scheduler)

  async function pause(paused: boolean): Promise<void> {
    try {
      await agents.setPaused(paused)
    } catch (error) {
      showToast(t('agents.error.pause', { error: errorMessage(error) }), 'error')
    }
  }
</script>

{#if stats}
  <dl class="stats">
    <div>
      <dt>{t('agents.stat.active')}</dt>
      <dd>{t('agents.stat.active_of', { enabled: stats.enabled, total: stats.agents })}</dd>
    </div>
    <div>
      <dt>{t('agents.stat.runs')}</dt>
      <dd>{stats.runs.toLocaleString()}</dd>
    </div>
    <div>
      <dt>{t('agents.stat.success_rate')}</dt>
      <dd>{rate === null ? t('agents.stat.none') : t('agents.stat.percent', { percent: rate })}</dd>
    </div>
    <div>
      <dt>{t('agents.stat.tokens')}</dt>
      <dd>{stats.tokens.toLocaleString()}</dd>
    </div>
    <div>
      <dt>{t('agents.stat.cost')}</dt>
      <dd>{costText(stats.cost_usd)}</dd>
      <dd class="sub">{t('agents.stat.cost_recent', { today: costText(stats.cost_today), week: costText(stats.cost_week) })}</dd>
    </div>
  </dl>
{/if}

<div class="scheduler">
  <Toggle checked={scheduler?.paused ?? false} disabled={!scheduler} label={t('agents.pause')} text={t('agents.pause')} onchange={(paused) => void pause(paused)} />
  <span class="form-hint">{scheduler?.paused ? t('agents.paused_hint') : t('agents.pause_hint')}</span>
  {#if scheduler && scheduler.running > 0}
    <span class="running" role="status">{t('agents.running', { count: scheduler.running })}</span>
  {/if}
</div>

{#if agents.list.items.length === 0}
  <p class="empty-note">{t('agents.empty')}</p>
{:else}
  <ul aria-label={t('agents.list')}>
    {#each agents.list.items as agent (agent.card_id)}
      {@const last = agent.last_run}
      <li>
        <span class="status {agent.running ? 'running' : agent.config.status}">{agentStatusLabel(agent.config.status, agent.running)}</span>
        <button class="name" title={t('agents.open_hint')} onclick={() => onopen(agent.card_id)}>{agent.card_title}</button>
        <span class="schedule">{agent.config.schedule || t('agents.no_schedule')}</span>
        <span class="last">
          {#if last}
            <span title={fullTime(last.started_at)}>{relativeTime(last.started_at)}</span> · {last.error || last.summary || t('agent.run.no_summary')}
          {:else}
            {t('agent.never_ran')}
          {/if}
        </span>
      </li>
    {/each}
  </ul>
{/if}

<style>
  .stats {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(9rem, 1fr));
    gap: var(--space-2);
    margin: 0;
  }
  .stats div {
    padding: var(--space-2) var(--space-3);
    background: var(--bg-elevated);
    border: 1px solid var(--border-muted);
    border-radius: var(--radius-sm);
  }
  dt {
    color: var(--text-muted);
    font-size: var(--text-sm);
  }
  dd {
    margin: 0;
    font-size: var(--text-lg);
    font-weight: 600;
  }
  dd.sub {
    color: var(--text-muted);
    font-size: var(--text-sm);
    font-weight: 400;
  }
  .scheduler {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-2) var(--space-3);
    margin: var(--space-3) 0;
  }
  .running {
    color: var(--info-text);
    font-size: var(--text-sm);
    font-weight: 600;
  }
  ul {
    margin: 0;
    padding: 0;
    list-style: none;
  }
  li {
    display: grid;
    grid-template-columns: 5.5rem minmax(8rem, 1.2fr) minmax(5rem, 0.6fr) minmax(0, 2fr);
    align-items: center;
    gap: var(--space-3);
    min-height: var(--hit);
    padding: var(--space-1) 0;
    border-bottom: 1px solid var(--border-muted);
  }
  .status {
    justify-self: start;
    padding: 0 var(--space-2);
    background: var(--bg-subtle);
    border: 1px solid var(--border);
    border-radius: var(--radius-sm);
    font-size: var(--text-sm);
    font-weight: 600;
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
  .name {
    overflow: hidden;
    padding: 0;
    background: none;
    border: none;
    color: var(--accent);
    font-weight: 600;
    text-align: left;
    text-overflow: ellipsis;
    white-space: nowrap;
    cursor: pointer;
  }
  .schedule,
  .last {
    overflow: hidden;
    color: var(--text-muted);
    font-size: var(--text-sm);
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  @media (max-width: 600px) {
    li {
      grid-template-columns: auto 1fr;
    }
    .schedule,
    .last {
      grid-column: 1 / -1;
    }
  }
</style>
