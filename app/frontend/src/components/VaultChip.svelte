<script lang="ts">
  import { Check, ChevronLeft, Monitor, Plus, Server } from 'lucide-svelte'
  import { appScreens } from '../lib/appScreens.svelte'
  import { t } from '../lib/i18n'
  import { session } from '../lib/session.svelte'
  import { showToast } from '../lib/toast.svelte'
  import AddVaultDialog from './AddVaultDialog.svelte'
  import Popover from './Popover.svelte'

  // Where you are, at the top of the sidebar, as in 1.0: the server in use
  // and the open vault on a chip (which opens the servers), and beside it
  // the way back to the vaults: the ones to switch to, and adding one.
  interface Props {
    /** On the folded sidebar: the two buttons alone, one above the other. */
    compact?: boolean
  }
  let { compact = false }: Props = $props()

  let choosing = $state(false)
  let adding = $state(false)
  let back = $state<HTMLButtonElement | null>(null)

  const usable = $derived(session.repos.filter((repo) => !repo.disabled))
  const server = $derived(session.serverName || (session.local ? t('servers.local') : hostOf(session.serverUrl)))

  function hostOf(url: string): string {
    try {
      return new URL(url).hostname
    } catch {
      return url
    }
  }

  function pick(repoId: string): void {
    choosing = false
    session.open(repoId)
  }
</script>

<div class="row" class:compact>
  <button bind:this={back} class="back" title={t('vault.switch')} aria-label={t('vault.switch')} aria-haspopup="menu" aria-expanded={choosing} onclick={() => (choosing = !choosing)}><ChevronLeft size={16} /></button>
  <button class="chip" class:remote={!session.local} title={t('servers.chip_hint', { name: server })} aria-label={t('servers.chip_hint', { name: server })} onclick={() => appScreens.openSettings('servers')}>
    {#if session.local}<Monitor size={compact ? 16 : 14} />{:else}<Server size={compact ? 16 : 14} />{/if}
    {#if !compact}
      <span class="label">{server}{#if session.repo}<span class="sep">/</span><span class="vault">{session.repo.name}</span>{/if}</span>
    {/if}
  </button>
</div>

{#if choosing}
  <Popover anchor={back} label={t('vault.switch')} role="menu" onclose={() => (choosing = false)}>
    {#each usable as repo (repo.id)}
      {@const current = repo.id === session.vault?.repoId}
      <button class="menu-item" role="menuitemradio" aria-checked={current} onclick={() => pick(repo.id)}>
        <span class="tick">{#if current}<Check size={14} />{/if}</span>{repo.name}
      </button>
    {:else}
      <p class="none">{t('vault.none')}</p>
    {/each}
    <button
      class="menu-item"
      role="menuitem"
      onclick={() => {
        choosing = false
        adding = true
      }}><span class="tick"><Plus size={14} /></span>{t('vault.add_hint')}</button
    >
  </Popover>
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
  .row {
    display: flex;
    flex: none;
    align-items: stretch;
    gap: 0.4rem;
    margin: 0.5rem;
  }
  .back,
  .chip {
    display: flex;
    align-items: center;
    justify-content: center;
    background: var(--bg-elevated);
    border: 1px solid var(--border);
    border-radius: 6px;
    cursor: pointer;
    transition:
      background var(--duration-normal),
      color var(--duration-normal),
      border-color var(--duration-normal);
  }
  .back {
    padding: 0 0.35rem;
    color: var(--text-muted);
  }
  .chip {
    flex: 1;
    font-family: var(--font-control);
    gap: 0.5rem;
    min-width: 0;
    padding: 0.45rem 0.75rem;
    color: var(--text-secondary);
    font-size: 0.8rem;
    font-weight: 500;
  }
  .back:hover,
  .chip:hover {
    background: var(--border);
    border-color: var(--border-hover);
    color: var(--text-strong);
  }
  .chip.remote {
    border-color: color-mix(in srgb, var(--accent) 35%, var(--border));
    color: var(--accent);
  }
  .chip.remote:hover {
    background: color-mix(in srgb, var(--accent) 10%, transparent);
    color: var(--accent);
  }
  .label {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .sep {
    margin: 0 0.05rem;
    color: var(--text-muted);
  }
  .vault {
    color: var(--text-strong);
    font-weight: 600;
  }
  .remote .vault {
    color: var(--accent);
  }
  /* Folded: the two as bare icons, as the rest of the rail. */
  .compact {
    flex-direction: column;
    align-items: center;
    gap: 0.25rem;
    margin: 0.25rem 0;
  }
  .compact .back,
  .compact .chip {
    flex: none;
    padding: 0.25rem;
    background: none;
    border: none;
    color: var(--text-muted);
  }
  .compact .chip.remote {
    color: var(--accent);
  }
  .compact .back:hover,
  .compact .chip:hover {
    background: none;
    color: var(--text-primary);
  }
  .tick {
    display: inline-flex;
    flex: none;
    width: 14px;
  }
  .none {
    margin: 0;
    padding: var(--space-2) var(--space-3);
    color: var(--text-muted);
    font-size: var(--text-sm);
  }
</style>
