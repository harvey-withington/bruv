<script lang="ts">
  import { Inbox, PanelLeftClose, PanelLeftOpen, Timer } from 'lucide-svelte'
  import { agentScreens } from '../lib/agents/dialog.svelte'
  import { t } from '../lib/i18n'
  import { session } from '../lib/session.svelte'
  import { errorMessage, showToast } from '../lib/toast.svelte'
  import { viewport } from '../lib/viewport.svelte'
  import DescriptionField from './DescriptionField.svelte'
  import SidebarFooter from './SidebarFooter.svelte'
  import TrelloImportDialog from './TrelloImportDialog.svelte'
  import UpdateNotice from './UpdateNotice.svelte'
  import VaultChip from './VaultChip.svelte'
  import VaultTree from './VaultTree.svelte'

  // What sits beside the project on a wide window and in the drawer on a
  // phone, laid out as 1.0's: the logo, where you are (server and vault),
  // the vault's description, the Inbox and the agents, the tree, and the
  // app's own controls along the bottom, with a newer BRUV above them (on
  // a phone that is atop the screen instead). Folded, it is a rail of icons.
  interface Props {
    /** The project on show. */
    selected: string | null
    onselect: (projectId: string | null) => void
    /** Folded down to a rail of icons. */
    collapsed?: boolean
    /** Folds and unfolds; absent where the sidebar cannot fold (the phone's drawer). */
    ontogglecollapse?: () => void
  }
  let { selected, onselect, collapsed = false, ontogglecollapse }: Props = $props()

  /** The stream a Trello board is being imported into. */
  let importingInto = $state<string | null>(null)
  const vault = $derived(session.vault)
  const unfiledCount = $derived(vault?.unfiled.cards.length ?? 0)
  const onAgents = $derived(vault !== null && agentScreens.overview)
  const onInbox = $derived(vault !== null && selected === null && !onAgents)

  // 1.0's Agents page shows no project: choosing it leaves the one on show.
  function showAgents(): void {
    onselect(null)
    agentScreens.openOverview()
  }

  async function describe(repoId: string, description: string): Promise<void> {
    try {
      await session.updateRepo(repoId, { description })
    } catch (error) {
      showToast(t('error.save', { error: errorMessage(error) }), 'error')
    }
  }
</script>

<div class="sidebar" class:collapsed>
  <header>
    {#if !collapsed}
      <img src="/icon.svg" width="28" height="28" alt="" />
      <span class="wordmark">{t('app.name')}</span>
    {/if}
    {#if ontogglecollapse}
      <button class="plain" title={t(collapsed ? 'nav.expand' : 'nav.collapse')} aria-label={t(collapsed ? 'nav.expand' : 'nav.collapse')} aria-expanded={!collapsed} onclick={ontogglecollapse}>
        {#if collapsed}<PanelLeftOpen size={20} />{:else}<PanelLeftClose size={20} />{/if}
      </button>
    {/if}
  </header>

  <VaultChip compact={collapsed} />

  {#if collapsed}
    <button class="icon-btn" class:current={onInbox} disabled={!vault} title={vault ? t('inbox.count', { count: unfiledCount }) : t('inbox.need_vault')} aria-label={t('inbox.title')} onclick={() => onselect(null)}>
      <Inbox size={16} />{#if unfiledCount > 0}<span class="dot"></span>{/if}
    </button>
    <button class="icon-btn" class:current={onAgents} disabled={!vault} title={t(vault ? 'agents.open_all_hint' : 'agents.open_no_vault')} aria-label={t('agents.open')} onclick={showAgents}><Timer size={16} /></button>
  {:else}
    {#if session.repo}
      {@const repo = session.repo}
      <div class="about">
        <DescriptionField value={repo.description ?? ''} label={t('vault.description')} placeholder={t('vault.description_placeholder')} onsave={(description) => void describe(repo.id, description)} />
      </div>
    {/if}

    <div class="top">
      <button class="item" disabled={!vault} aria-current={onInbox ? 'page' : undefined} title={vault ? t('inbox.hint') : t('inbox.need_vault')} onclick={() => onselect(null)}>
        <Inbox size={14} /><span>{t('inbox.title')}</span>
        {#if unfiledCount > 0}<span class="badge" title={t('inbox.count', { count: unfiledCount })}>{unfiledCount}</span>{/if}
      </button>
      <button class="item" disabled={!vault} aria-current={onAgents ? 'page' : undefined} title={t(vault ? 'agents.open_all_hint' : 'agents.open_no_vault')} onclick={showAgents}>
        <Timer size={14} /><span>{t('agents.open')}</span>
      </button>
    </div>

    <div class="tree">
      {#if vault}
        {#key vault.repoId}
          <VaultTree {vault} {selected} {onselect} onimport={(streamId) => (importingInto = streamId)} />
        {/key}
      {:else}
        <p class="note">{t('vault.none_hint')}</p>
      {/if}
    </div>
  {/if}

  {#if viewport.layout !== 'phone'}<UpdateNotice {collapsed} />{/if}
  <SidebarFooter {collapsed} />
</div>

{#if importingInto && vault && session.server}
  <TrelloImportDialog
    {vault}
    server={session.server}
    streamId={importingInto}
    onimported={(result) => {
      importingInto = null
      onselect(result.project.id)
    }}
    onclose={() => (importingInto = null)}
  />
{/if}

<style>
  .sidebar {
    display: flex;
    flex-direction: column;
    height: 100%;
    overflow: hidden;
    background: var(--bg-surface);
  }
  header {
    display: flex;
    flex: none;
    align-items: center;
    justify-content: space-between;
    min-height: 3.6rem;
    padding: 0.75rem 1rem;
    border-bottom: 1px solid var(--border-muted);
  }
  .wordmark {
    color: var(--text-primary);
    font-size: 1rem;
    font-weight: 700;
    letter-spacing: 0.1em;
  }
  /* Not a flex box: 1.0's header takes its height from this button's line. */
  .plain {
    padding: 0.25rem;
    background: none;
    border: none;
    color: var(--text-muted);
    font-size: 0.9rem;
    cursor: pointer;
  }
  .plain:hover {
    color: var(--text-primary);
  }
  .about {
    flex: none;
    padding: 0 0.5rem;
    --description-size: 0.75rem;
    --description-color: var(--text-secondary);
    --description-font: var(--font-control);
    --description-padding: calc(0.3rem + 1px) calc(0.5rem + 1px);
  }
  /* The Inbox and the agents, over the rule the tree's controls sit on. */
  .top {
    display: flex;
    flex: none;
    flex-direction: column;
    padding: 0.4rem 0;
    border-bottom: 1px solid var(--border-muted);
  }
  .item {
    font-family: var(--font-control);
    display: flex;
    align-items: center;
    gap: 0.5rem;
    padding: 0.35rem 0.75rem;
    background: none;
    border: none;
    color: var(--text-body);
    font-size: 0.85rem;
    line-height: 1rem;
    text-align: left;
    cursor: pointer;
    transition: background var(--duration-fast) var(--ease-out);
  }
  .item:hover:not(:disabled) {
    background: var(--accent-glow-2);
  }
  .item[aria-current='page'] {
    background: var(--accent-glow-1);
    color: var(--text-primary);
    font-weight: 500;
  }
  .item:disabled {
    color: var(--text-faint);
    cursor: default;
  }
  .badge {
    flex: none;
    margin-left: auto;
    padding: 0.05rem 0.4rem;
    background: var(--accent);
    border-radius: 8px;
    color: var(--on-color);
    font-size: 0.65rem;
    font-weight: 600;
  }
  .tree {
    display: flex;
    flex: 1;
    flex-direction: column;
    min-height: 0;
  }
  .note {
    margin: 0;
    padding: 1rem;
    color: var(--text-faint);
    font-size: 0.8rem;
    text-align: center;
  }
  /* Folded: one column of icons. */
  .collapsed {
    align-items: center;
  }
  .collapsed header {
    align-self: stretch;
    justify-content: center;
    padding: 0.75rem 0.5rem;
  }
  .collapsed .current {
    background: var(--accent-glow-1);
    color: var(--text-primary);
  }
  .collapsed .icon-btn {
    position: relative;
  }
  .dot {
    position: absolute;
    top: 6px;
    right: 6px;
    width: 7px;
    height: 7px;
    background: var(--accent);
    border-radius: 50%;
  }
  @media (pointer: coarse) {
    .item {
      min-height: var(--hit);
    }
  }
</style>
