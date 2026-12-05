<script lang="ts">
  import { CirclePlay, Clock, Pause, Timer } from 'lucide-svelte'
  import { untrack } from 'svelte'
  import { t } from '../../lib/i18n'
  import { errorMessage, showToast } from '../../lib/toast.svelte'
  import type { VaultStore } from '../../lib/vault.svelte'
  import LoadError from '../LoadError.svelte'
  import Splitter from '../Splitter.svelte'
  import AgentsAnalytics from './AgentsAnalytics.svelte'
  import AgentsHistory from './AgentsHistory.svelte'
  import AgentsOverview from './AgentsOverview.svelte'
  import AgentsStats from './AgentsStats.svelte'

  // 1.0's Agents page, in the board's place: the totals, then every agent
  // in the vault over the analytics (the edge between them drags), or the
  // runs of them all.
  interface Props {
    vault: VaultStore
    /** Go to a card's agent. */
    onopen: (cardId: string) => void
  }
  let { vault, onopen }: Props = $props()

  type Section = 'overview' | 'history'
  let section = $state<Section>('overview')

  const agents = $derived(vault.agents)
  $effect(() => {
    const store = agents
    untrack(() => void store.loadOverview())
  })

  const scheduler = $derived(agents.scheduler)
  const runningCount = $derived(agents.list.items.filter((agent) => agent.running).length)
  const failedCount = $derived(agents.list.items.filter((agent) => agent.config.status === 'failed').length)

  async function togglePause(): Promise<void> {
    const pausing = !scheduler?.paused
    try {
      await agents.setPaused(pausing)
      showToast(t(pausing ? 'agents.paused' : 'agents.resumed'), pausing ? 'info' : 'success')
    } catch (error) {
      showToast(t('agents.error.pause', { error: errorMessage(error) }), 'error')
    }
  }

  // The analytics pane's height, dragged from the edge above it and kept on this device.
  const HEIGHT_KEY = 'bruv:analyticsHeight'
  const MIN_PANE = 120
  let split = $state<HTMLElement | null>(null)
  let analyticsHeight = $state(Number(localStorage.getItem(HEIGHT_KEY)) || 260)
  const maxHeight = $derived(Math.max(MIN_PANE, (split?.clientHeight ?? 600) - MIN_PANE))
  const resize = (height: number): void => {
    analyticsHeight = Math.min(maxHeight, Math.max(MIN_PANE, Math.round(height)))
  }
  const keep = (): void => localStorage.setItem(HEIGHT_KEY, String(analyticsHeight))
</script>

<div class="agents-page">
  {#if agents.list.state === 'error'}
    <LoadError message={t('agents.error.load', { error: agents.list.error })} onretry={() => void agents.loadOverview()} />
  {:else if agents.list.state !== 'ready'}
    <div class="page-loading">
      <Timer size={24} strokeWidth={1.5} />
      <span>{t('common.loading')}</span>
    </div>
  {:else}
    <AgentsStats stats={agents.stats} />

    <div class="section-tabs" role="tablist" aria-label={t('agents.tabs')}>
      <button class="section-tab" class:active={section === 'overview'} role="tab" aria-selected={section === 'overview'} onclick={() => (section = 'overview')}>
        <Timer size={14} />
        {t('agents.tab.overview')}
      </button>
      <button class="section-tab" class:active={section === 'history'} role="tab" aria-selected={section === 'history'} onclick={() => (section = 'history')}>
        <Clock size={14} />
        {t('agents.tab.history')}
      </button>
      <div class="tab-bar-right">
        {#if runningCount > 0}<span class="live-badge">{t('agents.running_count', { count: runningCount })}</span>{/if}
        {#if failedCount > 0}<span class="failed-badge">{t('agents.failed_count', { count: failedCount })}</span>{/if}
        <button class="pause-btn" disabled={!scheduler} onclick={() => void togglePause()}>
          {#if scheduler?.paused}
            <CirclePlay size={13} />
            {t('agents.resume')}
          {:else}
            <Pause size={13} />
            {t('agents.pause')}
          {/if}
        </button>
      </div>
    </div>

    {#if section === 'overview'}
      <div class="split-layout" role="tabpanel" aria-label={t('agents.tab.overview')} bind:this={split}>
        <div class="split-top">
          <AgentsOverview {agents} {onopen} />
        </div>
        <div class="split-bottom" style:height="{analyticsHeight}px">
          <Splitter label={t('agents.resize_analytics')} horizontal at="-4px" value={analyticsHeight} min={MIN_PANE} max={maxHeight} onresize={resize} ondrag={(clientY) => resize((split?.getBoundingClientRect().bottom ?? 0) - clientY)} onkeep={keep} />
          <div class="analytics-scroll">
            <AgentsAnalytics runs={agents.runs.items} stats={agents.stats} {onopen} />
          </div>
        </div>
      </div>
    {:else}
      <div class="page-content" role="tabpanel" aria-label={t('agents.tab.history')}>
        {#if agents.runs.state === 'error'}
          <p class="form-failure" role="alert">{t('agents.error.runs', { error: agents.runs.error })}</p>
        {:else}
          <AgentsHistory runs={agents.runs.items} {onopen} />
        {/if}
      </div>
    {/if}
  {/if}
</div>

<style>
  .agents-page {
    display: flex;
    flex-direction: column;
    height: 100%;
    min-height: 0;
    overflow: hidden;
    gap: 0.75rem;
    padding: 1rem;
  }
  .page-loading {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 0.5rem;
    height: 100%;
    color: var(--text-muted);
  }
  .section-tabs {
    display: flex;
    gap: 0.25rem;
    border-bottom: 1px solid var(--border-muted);
    flex-shrink: 0;
  }
  .section-tab {
    display: flex;
    align-items: center;
    gap: 0.3rem;
    padding: 0.5rem 0.75rem;
    border: none;
    background: none;
    color: var(--text-muted);
    font-size: 0.8rem;
    font-weight: 500;
    cursor: pointer;
    border-bottom: 2px solid transparent;
    margin-bottom: -1px;
    transition: color 0.15s, border-color 0.15s;
  }
  .section-tab:hover {
    color: var(--text-body);
  }
  .section-tab.active {
    color: var(--accent);
    border-bottom-color: var(--accent);
  }
  .tab-bar-right {
    display: flex;
    align-items: center;
    gap: 0.4rem;
    margin-left: auto;
    padding-right: 0.25rem;
  }
  .live-badge {
    font-size: 0.68rem;
    padding: 0.1rem 0.4rem;
    border-radius: 999px;
    background: color-mix(in srgb, var(--info) 15%, var(--bg-elevated));
    color: var(--info);
    border: 1px solid var(--info);
  }
  .failed-badge {
    font-size: 0.68rem;
    padding: 0.1rem 0.4rem;
    border-radius: 999px;
    background: var(--danger-bg);
    color: var(--danger-text);
    border: 1px solid var(--danger-border);
  }
  .pause-btn {
    display: flex;
    align-items: center;
    gap: 0.25rem;
    padding: 0.2rem 0.55rem;
    background: var(--bg-surface);
    border: 1px solid var(--border-muted);
    border-radius: 5px;
    color: var(--text-body);
    font-size: 0.7rem;
    cursor: pointer;
    transition: border-color 0.15s;
  }
  .pause-btn:hover:not(:disabled) {
    border-color: var(--accent);
  }
  .split-layout {
    flex: 1;
    display: flex;
    flex-direction: column;
    min-height: 0;
    overflow: hidden;
  }
  .split-top {
    flex: 1;
    overflow-y: auto;
    min-height: 120px;
  }
  .split-bottom {
    position: relative;
    flex-shrink: 0;
    margin-top: 5px;
    border-top: 1px solid var(--border-muted);
  }
  .analytics-scroll {
    height: 100%;
    overflow-y: auto;
  }
  .page-content {
    flex: 1;
    overflow-y: auto;
  }
</style>
