<script lang="ts">
  import { Layers, Moon, Plus, Sun } from 'lucide-svelte'
  import { t } from '../lib/i18n'
  import { session } from '../lib/session.svelte'
  import { theme } from '../lib/theme.svelte'
  import { showToast } from '../lib/toast.svelte'
  import AddVaultDialog from './AddVaultDialog.svelte'
  import CardTypesDialog from './CardTypesDialog.svelte'
  import VaultTree from './VaultTree.svelte'

  // What sits beside the project on a wide window and in the drawer on a
  // phone: which vault is open, its tree, and the app's own controls.
  interface Props {
    /** The project on show. */
    selected: string | null
    onselect: (projectId: string | null) => void
  }
  let { selected, onselect }: Props = $props()

  let adding = $state(false)
  let managingTypes = $state(false)
  const vaultId = $props.id()
  const usable = $derived(session.repos.filter((repo) => !repo.disabled))

  function toggleTheme(): void {
    theme.set(theme.current === 'dark' ? 'light' : 'dark')
  }
</script>

<div class="sidebar">
  <header>
    <span class="wordmark">{t('app.name')}</span>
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

  <div class="tree">
    {#if session.vault}
      {#key session.vault.repoId}
        <VaultTree vault={session.vault} {selected} {onselect} />
      {/key}
    {:else}
      <p class="note">{t('vault.none_hint')}</p>
    {/if}
  </div>

  <footer>
    <span class="version" title={t(session.build?.desktop ? 'status.desktop' : 'status.server')}>{t('status.version', { version: session.build?.version ?? '' })}</span>
    <button class="icon-btn" disabled={!session.vault} title={t(session.vault ? 'types.title' : 'types.need_vault')} aria-label={t('types.title')} onclick={() => (managingTypes = true)}><Layers size={16} /></button>
    <button class="icon-btn" title={t('theme.toggle')} aria-label={t('theme.toggle')} onclick={toggleTheme}>
      {#if theme.current === 'dark'}<Sun size={16} />{:else}<Moon size={16} />{/if}
    </button>
  </footer>
</div>

{#if managingTypes && session.vault}
  {@const open = session.vault}
  <CardTypesDialog vault={open} otherVaults={usable.filter((repo) => repo.id !== open.repoId)} onclose={() => (managingTypes = false)} />
{/if}

{#if adding}
  <AddVaultDialog
    local={session.desktop}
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
  .wordmark {
    font-weight: 700;
    letter-spacing: 0.08em;
  }
  .vault .field {
    flex: 1;
    min-width: 0;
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
    color: var(--text-faint);
    font-size: var(--text-sm);
  }
</style>
