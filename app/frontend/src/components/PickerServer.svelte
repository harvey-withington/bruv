<script lang="ts">
  import { ChevronDown, ChevronRight, Monitor, Pencil, Plus, Server, Trash2 } from 'lucide-svelte'
  import type { Snippet } from 'svelte'
  import { t } from '../lib/i18n'
  import InlineEdit from './InlineEdit.svelte'
  import Spinner from './Spinner.svelte'

  // One server in the connection & vault picker, as 1.0's connection
  // block: a header that folds it, says which it is and how many vaults
  // it has, and its actions; its vaults under it. A saved server (not this
  // computer's own) can be renamed and forgotten.
  interface Props {
    name: string
    /** This computer's own server rather than a saved one. */
    local: boolean
    /** The server the app is using. */
    active: boolean
    /** How many vaults to show beside the name; null when it isn't known. */
    count: number | null
    children: Snippet
    /** Add a vault here; given only for the server in use. */
    onadd?: () => void
    /** Use this server; given for one not in use, in the desktop app. */
    onuse?: () => void
    /** Switching to this server. */
    switching?: boolean
    onrename?: (name: string) => void
    onremove?: () => void
  }
  let { name, local, active, count, children, onadd, onuse, switching = false, onrename, onremove }: Props = $props()

  let folded = $state(false)
  let renaming = $state(false)
</script>

<section class="block" class:active aria-label={name}>
  <header>
    <button class="act" title={t(folded ? 'picker.expand' : 'picker.collapse')} aria-label={t(folded ? 'picker.expand' : 'picker.collapse')} aria-expanded={!folded} onclick={() => (folded = !folded)}>
      {#if folded}<ChevronRight size={12} />{:else}<ChevronDown size={12} />{/if}
    </button>
    <span class="icon">{#if local}<Monitor size={14} />{:else}<Server size={14} />{/if}</span>
    {#if renaming && onrename}
      <InlineEdit
        value={name}
        label={t('servers.name')}
        selectAll
        oncommit={(value) => {
          renaming = false
          onrename(value)
        }}
        oncancel={() => (renaming = false)}
      />
    {:else}
      <span class="name">{name}</span>
    {/if}
    {#if count !== null && count > 0}<span class="count">{count}</span>{/if}
    {#if active}
      <span class="mark">{t('servers.in_use')}</span>
    {:else if onuse}
      <button class="btn" disabled={switching} aria-label={t('servers.use_named', { name })} onclick={onuse}>{#if switching}<Spinner />{/if}{t('servers.use')}</button>
    {/if}
    {#if onadd}
      <button class="act" title={t('vault.add_hint')} aria-label={t('vault.add_hint')} onclick={onadd}><Plus size={12} /></button>
    {/if}
    {#if onrename}
      <button class="act" title={t('servers.rename')} aria-label={t('servers.rename_named', { name })} onclick={() => (renaming = true)}><Pencil size={12} /></button>
    {/if}
    {#if onremove}
      <button class="act danger" title={t('servers.remove_hint')} aria-label={t('servers.remove_named', { name })} onclick={onremove}><Trash2 size={12} /></button>
    {/if}
  </header>
  {#if !folded}
    <div class="vaults">{@render children()}</div>
  {/if}
</section>

<style>
  .block {
    position: relative;
    background: var(--bg-elevated);
    border: 1px solid var(--border);
    border-radius: 8px;
  }
  .block.active {
    border-color: color-mix(in srgb, var(--accent) 25%, var(--border));
  }
  header {
    display: flex;
    align-items: center;
    gap: 0.4rem;
    padding: 0.45rem 0.6rem;
  }
  .icon {
    display: inline-flex;
    color: var(--text-muted);
  }
  .name {
    flex: 1;
    overflow: hidden;
    color: var(--text-strong);
    font-size: 0.85rem;
    font-weight: 500;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .count,
  .mark {
    padding: 0.1rem 0.45rem;
    background: var(--bg-base);
    border-radius: 999px;
    color: var(--text-muted);
    font-size: 0.65rem;
  }
  .mark {
    color: var(--accent);
  }
  .act {
    display: inline-flex;
    align-items: center;
    padding: 0.25rem;
    background: none;
    border: none;
    border-radius: 3px;
    color: var(--text-muted);
    cursor: pointer;
  }
  .act:hover {
    background: var(--bg-base);
    color: var(--text-strong);
  }
  .act.danger:hover {
    color: var(--danger);
  }
  .vaults {
    display: flex;
    flex-direction: column;
    padding: 0 0.4rem 0.5rem;
  }
  @media (pointer: coarse) {
    .act {
      padding: 0.6rem;
    }
  }
</style>
