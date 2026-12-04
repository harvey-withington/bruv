<script lang="ts">
  import { devicePreferences } from '../lib/devicePreferences.svelte'
  import { t } from '../lib/i18n'
  import type { VaultStore } from '../lib/vault.svelte'
  import { viewport } from '../lib/viewport.svelte'
  import InboxActivity from './InboxActivity.svelte'
  import InboxRecent from './InboxRecent.svelte'
  import InboxUnfiled from './InboxUnfiled.svelte'
  import Tabs from './Tabs.svelte'

  // The Inbox: the unfiled cards, the cards changed last, and what was
  // done lately. Three columns side by side where there is room; on a
  // phone, or in a narrow window, one at a time behind tabs.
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

  // The two feeds are read when the Inbox is shown, and again when the
  // number of entries this device asks for changes.
  $effect(() => {
    void [devicePreferences.recentLimit, devicePreferences.activityLimit]
    void vault.recent.refresh()
    void vault.activity.refresh()
  })
</script>

<div class="inbox" class:tabbed bind:clientWidth={width}>
  {#if tabbed}
    <Tabs {tabs} active={tab} label={t('inbox.title')} onselect={(id) => (tab = id)} />
  {/if}
  {#if !tabbed || tab === 'unfiled'}
    <div class="pane"><InboxUnfiled {vault} {onopencard} /></div>
  {/if}
  {#if !tabbed || tab === 'recent'}
    <div class="pane"><InboxRecent {vault} {onopencard} {onshowproject} /></div>
  {/if}
  {#if !tabbed || tab === 'activity'}
    <div class="pane"><InboxActivity {vault} {onopencard} {onshowproject} /></div>
  {/if}
</div>

<style>
  .inbox {
    display: grid;
    grid-template-columns: minmax(0, 1fr) minmax(0, 2fr) minmax(0, 1fr);
    gap: var(--space-4);
    height: 100%;
    padding: var(--space-4);
  }
  .inbox.tabbed {
    grid-template-columns: minmax(0, 1fr);
    grid-template-rows: auto minmax(0, 1fr);
    gap: var(--space-3);
    padding: var(--space-3);
  }
  .pane {
    min-width: 0;
    min-height: 0;
  }
</style>
