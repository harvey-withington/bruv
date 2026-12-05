<script lang="ts">
  import { Lightbulb } from 'lucide-svelte'
  import { matchesActivity } from '../lib/activityText'
  import { boardFilter } from '../lib/boardFilter.svelte'
  import { devicePreferences } from '../lib/devicePreferences.svelte'
  import { t } from '../lib/i18n'
  import type { VaultStore } from '../lib/vault.svelte'
  import { viewport } from '../lib/viewport.svelte'
  import InboxActivity from './InboxActivity.svelte'
  import InboxRecent from './InboxRecent.svelte'
  import InboxUnfiled from './InboxUnfiled.svelte'
  import Tabs from './Tabs.svelte'

  // The Inbox, as 1.0 laid it out: the uncategorized cards, the cards
  // changed last, and what was done lately, with the New Idea button
  // floating top right. Three columns side by side where there is room; on
  // a phone, or in a narrow window, one at a time behind tabs. While the
  // top bar's search has words, a bar above says how much of the two feeds
  // it shows.
  interface Props {
    vault: VaultStore
    onopencard: (cardId: string) => void
    onshowproject: (projectId: string) => void
  }
  let { vault, onopencard, onshowproject }: Props = $props()

  /** Below this the three columns are too thin to read. */
  const COLUMNS_MIN_WIDTH = 860

  let width = $state(0)
  let tab = $state('unfiled')
  // A width of 0 is one not measured yet.
  const tabbed = $derived(viewport.layout === 'phone' || (width > 0 && width < COLUMNS_MIN_WIDTH))
  const tabs = $derived([
    { id: 'unfiled', label: t('inbox.tab.unfiled', { count: vault.unfiled.cards.length }) },
    { id: 'recent', label: t('inbox.recent.title') },
    { id: 'activity', label: t('activity.title') },
  ])

  const context = $derived({ cardTypes: vault.cardTypes, tags: [] })
  const recent = $derived(boardFilter.active ? vault.recent.items.filter((card) => boardFilter.matches(card, context)) : vault.recent.items)
  const activity = $derived(boardFilter.active ? vault.activity.items.filter((entry) => matchesActivity(entry, boardFilter.query)) : vault.activity.items)

  // The two feeds are read when the Inbox is shown, and again when the
  // number of entries this device asks for changes.
  $effect(() => {
    void [devicePreferences.recentLimit, devicePreferences.activityLimit]
    void vault.recent.refresh()
    void vault.activity.refresh()
  })

  async function newIdea(): Promise<void> {
    const card = await vault.attempt('error.create', (api) => api.createCard({ title: t('card.new') }))
    if (!card) return
    vault.freshCardId = card.id
    onopencard(card.id)
  }
</script>

<div class="inbox-view">
  {#if boardFilter.active}
    <div class="filter-bar">
      <span class="filter-summary">
        {t('inbox.filter_showing', { cards: recent.length, totalCards: vault.recent.items.length, activity: activity.length, totalActivity: vault.activity.items.length })}
      </span>
      <button class="filter-clear" onclick={() => boardFilter.clear()}>{t('inbox.filter_clear')}</button>
    </div>
  {/if}
  <div class="inbox-columns" class:tabbed bind:clientWidth={width}>
    {#if tabbed}
      <Tabs {tabs} active={tab} label={t('inbox.title')} onselect={(id) => (tab = id)} />
    {/if}
    {#if !tabbed || tab === 'unfiled'}
      <InboxUnfiled {vault} {onopencard} />
    {/if}
    {#if !tabbed || tab === 'recent'}
      <InboxRecent {vault} cards={recent} {onopencard} {onshowproject} />
    {/if}
    {#if !tabbed || tab === 'activity'}
      <InboxActivity {vault} entries={activity} {onopencard} {onshowproject} />
    {/if}
  </div>

  <button class="fab" title={t('inbox.new')} aria-label={t('inbox.new')} onclick={() => void newIdea()}>
    <Lightbulb size={22} />
  </button>
</div>

<style>
  .inbox-view {
    position: relative;
    display: flex;
    flex-direction: column;
    height: 100%;
    padding: 1rem;
    overflow: hidden;
  }
  .filter-bar {
    display: flex;
    flex-shrink: 0;
    align-items: center;
    gap: 0.5rem;
    padding: 0.35rem 1rem;
    background: color-mix(in srgb, var(--accent) 8%, var(--bg-elevated));
    border-bottom: 1px solid color-mix(in srgb, var(--accent) 20%, var(--border-muted));
  }
  .filter-summary {
    color: var(--text-muted);
    font-size: 0.75rem;
  }
  .filter-clear {
    padding: 0.1rem 0.5rem;
    background: var(--bg-surface);
    border: 1px solid var(--border-muted);
    border-radius: 4px;
    color: var(--accent);
    font-size: 0.72rem;
    cursor: pointer;
    transition: background 0.15s;
  }
  .filter-clear:hover {
    background: var(--accent);
    border-color: var(--accent);
    color: var(--on-color);
  }
  .inbox-columns {
    display: grid;
    flex: 1;
    grid-template-columns: minmax(0, 1fr) minmax(0, 3fr) minmax(0, 1fr);
    gap: 0.75rem;
    min-height: 0;
    overflow: hidden;
  }
  .inbox-columns.tabbed {
    grid-template-columns: minmax(0, 1fr);
    grid-template-rows: auto minmax(0, 1fr);
  }
  /* Top right of the Inbox, inside its padding, floating over the columns. */
  .fab {
    position: absolute;
    top: 1rem;
    right: 1rem;
    z-index: 10;
    display: flex;
    align-items: center;
    justify-content: center;
    width: 44px;
    height: 44px;
    background: var(--accent);
    border: none;
    border-radius: 50%;
    box-shadow: 0 3px 12px var(--shadow-lg);
    color: var(--on-color);
    cursor: pointer;
    transition:
      background 0.15s,
      transform 0.15s,
      box-shadow 0.15s;
  }
  .fab:hover {
    background: var(--accent-hover);
    box-shadow: 0 5px 18px var(--shadow-lg);
    transform: scale(1.06);
  }
  .fab:active {
    transform: scale(0.97);
  }
</style>
