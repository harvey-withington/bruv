<script lang="ts">
  import { CloudOff, Inbox, Layers, Moon, PanelLeftClose, PanelLeftOpen, Plus, Settings, Sun } from 'lucide-svelte'
  import { t } from '../lib/i18n'
  import { offline, offlineView } from '../lib/offline.svelte'
  import { session } from '../lib/session.svelte'
  import { theme } from '../lib/theme.svelte'
  import { errorMessage, showToast } from '../lib/toast.svelte'
  import AboutDialog from './AboutDialog.svelte'
  import AddVaultDialog from './AddVaultDialog.svelte'
  import CardTypesDialog from './CardTypesDialog.svelte'
  import DescriptionField from './DescriptionField.svelte'
  import Dialog from './Dialog.svelte'
  import SettingsDialog from './SettingsDialog.svelte'
  import TrelloImportDialog from './TrelloImportDialog.svelte'
  import VaultTree from './VaultTree.svelte'

  // What sits beside the project on a wide window and in the drawer on a
  // phone: which vault is open, its tree, and the app's own controls.
  // Folded, it is a rail of icons: the Inbox and the app's controls.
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

  let adding = $state(false)
  let managingTypes = $state(false)
  let configuring = $state(false)
  let about = $state(false)
  /** The stream a Trello board is being imported into. */
  let importingInto = $state<string | null>(null)
  const vaultId = $props.id()
  const usable = $derived(session.repos.filter((repo) => !repo.disabled))
  const unfiledCount = $derived(session.vault?.unfiled.cards.length ?? 0)

  async function describe(repoId: string, description: string): Promise<void> {
    try {
      await session.updateRepo(repoId, { description })
    } catch (error) {
      showToast(t('error.save', { error: errorMessage(error) }), 'error')
    }
  }

  function toggleTheme(): void {
    theme.set(theme.current === 'dark' ? 'light' : 'dark')
  }
</script>

{#snippet controls()}
  {#if offline.scope}
    <button class="icon-btn" title={t('offline.open_hint', { count: offline.cards.length })} aria-label={t('offline.open')} onclick={() => offlineView.show()}><CloudOff size={16} /></button>
  {/if}
  <button class="icon-btn" disabled={!session.vault} title={t(session.vault ? 'types.title' : 'types.need_vault')} aria-label={t('types.title')} onclick={() => (managingTypes = true)}><Layers size={16} /></button>
  <button class="icon-btn" title={t('theme.toggle')} aria-label={t('theme.toggle')} onclick={toggleTheme}>
    {#if theme.current === 'dark'}<Sun size={16} />{:else}<Moon size={16} />{/if}
  </button>
  <button class="icon-btn" title={t('settings.title')} aria-label={t('settings.title')} onclick={() => (configuring = true)}><Settings size={16} /></button>
{/snippet}

{#if collapsed}
  <div class="sidebar rail">
    <button class="icon-btn" title={t('nav.expand')} aria-label={t('nav.expand')} aria-expanded="false" onclick={ontogglecollapse}><PanelLeftOpen size={16} /></button>
    <button class="icon-btn" class:current={session.vault && selected === null} disabled={!session.vault} title={session.vault ? t('inbox.count', { count: unfiledCount }) : t('inbox.need_vault')} aria-label={t('inbox.title')} onclick={() => onselect(null)}>
      <Inbox size={16} />{#if unfiledCount > 0}<span class="dot"></span>{/if}
    </button>
    <span class="gap"></span>
    {@render controls()}
  </div>
{:else}
<div class="sidebar">
  <header>
    <span class="wordmark">{t('app.name')}</span>
    {#if ontogglecollapse}
      <button class="icon-btn" title={t('nav.collapse')} aria-label={t('nav.collapse')} aria-expanded="true" onclick={ontogglecollapse}><PanelLeftClose size={16} /></button>
    {/if}
  </header>

  <div class="vault">
    <label class="visually-hidden" for={vaultId}>{t('vault.label')}</label>
    <select id={vaultId} class="field" disabled={usable.length === 0} value={session.vault?.repoId ?? ''} onchange={(event) => session.open(event.currentTarget.value)}>
      {#if usable.length === 0}
        <option value="">{t('vault.none')}</option>
      {/if}
      {#each usable as repo (repo.id)}
        <option value={repo.id}>{repo.name}</option>
      {/each}
    </select>
    <button class="icon-btn" title={t('vault.add_hint')} aria-label={t('vault.add_hint')} onclick={() => (adding = true)}><Plus size={16} /></button>
  </div>

  {#if session.repo}
    {@const repo = session.repo}
    <div class="about">
      <DescriptionField value={repo.description ?? ''} label={t('vault.description')} placeholder={t('vault.description_placeholder')} onsave={(description) => void describe(repo.id, description)} />
    </div>
  {/if}

  <button class="inbox" disabled={!session.vault} aria-current={session.vault && selected === null ? 'page' : undefined} title={session.vault ? t('inbox.hint') : t('inbox.need_vault')} onclick={() => onselect(null)}>
    <Inbox size={14} /><span>{t('inbox.title')}</span>
    {#if unfiledCount > 0}<span class="badge" title={t('inbox.count', { count: unfiledCount })}>{unfiledCount}</span>{/if}
  </button>

  <div class="tree">
    {#if session.vault}
      {#key session.vault.repoId}
        <VaultTree vault={session.vault} {selected} {onselect} onimport={(streamId) => (importingInto = streamId)} />
      {/key}
    {:else}
      <p class="note">{t('vault.none_hint')}</p>
    {/if}
  </div>

  <footer>
    <button class="version" title={t('about.open')} onclick={() => (about = true)}>{t('status.version', { version: session.build?.version ?? '' })}</button>
    <span class="buttons">{@render controls()}</span>
  </footer>
</div>
{/if}

{#if managingTypes && session.vault}
  {@const open = session.vault}
  <CardTypesDialog vault={open} otherVaults={usable.filter((repo) => repo.id !== open.repoId)} onclose={() => (managingTypes = false)} />
{/if}

{#if about}
  <AboutDialog build={session.build} onclose={() => (about = false)} />
{/if}

{#if configuring && session.server}
  <SettingsDialog server={session.server} shell={session.shell} onclose={() => (configuring = false)} />
{/if}

{#if importingInto && session.vault && session.server}
  <TrelloImportDialog
    vault={session.vault}
    server={session.server}
    streamId={importingInto}
    onimported={(result) => {
      importingInto = null
      onselect(result.project.id)
    }}
    onclose={() => (importingInto = null)}
  />
{/if}

{#if adding}
  <AddVaultDialog
    local={session.local}
    oncreate={async (draft) => {
      const repo = await session.createRepo(draft)
      showToast(t('vault.added', { name: repo.name }), 'success')
      return repo
    }}
    onclose={() => (adding = false)}
  />
{/if}

<style>
  .sidebar {
    display: flex;
    flex-direction: column;
    height: 100%;
    background: var(--bg-surface);
  }
  header,
  footer,
  .vault {
    display: flex;
    flex: none;
    align-items: center;
    gap: var(--space-2);
    padding: var(--space-2) var(--space-3);
  }
  header {
    min-height: var(--topbar-height);
    border-bottom: 1px solid var(--border);
  }
  .rail {
    align-items: center;
    gap: var(--space-1);
    padding: var(--space-2) 0;
  }
  .rail .gap {
    flex: 1;
  }
  .rail .icon-btn {
    position: relative;
  }
  .rail .current {
    background: var(--accent-glow-3);
    color: var(--text-primary);
  }
  .dot {
    position: absolute;
    top: 8px;
    right: 8px;
    width: 8px;
    height: 8px;
    background: var(--accent);
    border-radius: 50%;
  }
  .buttons {
    display: flex;
  }
  .wordmark {
    flex: 1;
    font-weight: 700;
    letter-spacing: 0.08em;
  }
  .vault .field {
    flex: 1;
    min-width: 0;
  }
  .about {
    flex: none;
    padding: 0 var(--space-3) var(--space-2);
  }
  .inbox {
    display: flex;
    flex: none;
    align-items: center;
    gap: var(--space-2);
    min-height: var(--hit);
    margin: 0 var(--space-2);
    padding: 0 var(--space-2);
    background: none;
    border: none;
    border-radius: var(--radius-sm);
    color: var(--text-body);
    font-size: var(--text-sm);
    text-align: left;
    cursor: pointer;
  }
  .inbox:hover:not(:disabled) {
    background: var(--bg-hover);
  }
  .inbox[aria-current='page'] {
    background: var(--accent-glow-3);
    color: var(--text-primary);
    font-weight: 500;
  }
  .inbox:disabled {
    color: var(--text-faint);
    cursor: default;
  }
  .inbox span:first-of-type {
    flex: 1;
  }
  .badge {
    padding: 0 var(--space-2);
    background: var(--accent);
    border-radius: 999px;
    color: var(--on-color);
    font-size: var(--text-sm);
    font-weight: 600;
  }
  .tree {
    flex: 1;
    min-height: 0;
    overflow-y: auto;
  }
  .note {
    margin: 0;
    padding: var(--space-4);
    color: var(--text-muted);
    font-size: var(--text-sm);
  }
  footer {
    justify-content: space-between;
    border-top: 1px solid var(--border);
  }
  .version {
    padding: 0;
    border: none;
    background: none;
    color: var(--text-faint);
    font: inherit;
    font-size: var(--text-sm);
    cursor: pointer;
  }
  .version:hover {
    color: var(--text-secondary);
  }
</style>
