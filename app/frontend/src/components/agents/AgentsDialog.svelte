<script lang="ts">
  import { untrack } from 'svelte'
  import { t } from '../../lib/i18n'
  import type { VaultStore } from '../../lib/vault.svelte'
  import Dialog from '../Dialog.svelte'
  import LoadError from '../LoadError.svelte'
  import Tabs from '../Tabs.svelte'
  import AgentRunRow from './AgentRunRow.svelte'
  import AgentsAnalytics from './AgentsAnalytics.svelte'
  import AgentsOverview from './AgentsOverview.svelte'

  // Every agent in the vault: what each is set to do and how it is doing,
  // the runs of them all, and what they have used.
  interface Props {
    vault: VaultStore
    onclose: () => void
    /** Go to a card's agent. */
    onopen: (cardId: string) => void
  }
  let { vault, onclose, onopen }: Props = $props()

  type TabId = 'overview' | 'history' | 'analytics'
  const TABS: readonly TabId[] = ['overview', 'history', 'analytics']
  let tab = $state<TabId>('overview')

  const agents = $derived(vault.agents)
  $effect(() => {
    const store = agents
    untrack(() => void store.loadOverview())
  })
</script>

<Dialog title={t('agents.title')} size="wide" {onclose}>
  {#if agents.list.state === 'error'}
    <LoadError message={t('agents.error.load', { error: agents.list.error })} onretry={() => void agents.loadOverview()} />
  {:else if agents.list.state !== 'ready'}
    <p class="empty-note">{t('common.loading')}</p>
  {:else}
    <Tabs tabs={TABS.map((id) => ({ id, label: t(`agents.tab.${id}`) }))} active={tab} label={t('agents.tabs')} onselect={(id) => (tab = id as TabId)} />
    <div class="pane" role="tabpanel" aria-label={t(`agents.tab.${tab}`)}>
      {#if tab === 'overview'}
        <AgentsOverview {agents} {onopen} />
      {:else if tab === 'history'}
        {#if agents.runs.state === 'error'}
          <p class="form-failure" role="alert">{t('agents.error.runs', { error: agents.runs.error })}</p>
        {:else if agents.runs.items.length === 0}
          <p class="empty-note">{t('agents.no_runs')}</p>
        {:else}
          <ul aria-label={t('agents.tab.history')}>
            {#each agents.runs.items as run (`${run.card_id}:${run.id}`)}
              <AgentRunRow {run} cardTitle={run.card_title} onopencard={() => onopen(run.card_id)} />
            {/each}
          </ul>
        {/if}
      {:else}
        <AgentsAnalytics runs={agents.runs.items} stats={agents.stats} />
      {/if}
    </div>
  {/if}
</Dialog>

<style>
  .pane {
    min-height: 20rem;
    padding-top: var(--space-3);
  }
  ul {
    margin: 0;
    padding: 0;
    list-style: none;
  }
</style>
