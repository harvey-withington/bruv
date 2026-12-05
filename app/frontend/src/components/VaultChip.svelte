<script lang="ts">
  import { ChevronLeft, Monitor, Server } from 'lucide-svelte'
  import { t } from '../lib/i18n'
  import { serverLabel } from '../lib/serverLabel'
  import { session } from '../lib/session.svelte'
  import VaultPicker from './VaultPicker.svelte'

  // Where you are, at the top of the sidebar, as in 1.0: the server in use
  // and the open vault on a chip, and beside it the way back to the
  // connection & vault picker. Both open the picker.
  interface Props {
    /** On the folded sidebar: the two buttons alone, one above the other. */
    compact?: boolean
  }
  let { compact = false }: Props = $props()

  let picking = $state(false)
  const server = $derived(serverLabel())
</script>

<div class="row" class:compact>
  <button class="back" title={t('picker.open')} aria-label={t('picker.open')} onclick={() => (picking = true)}><ChevronLeft size={16} /></button>
  <button class="chip" class:remote={!session.local} title={t('servers.chip_hint', { name: server })} aria-label={t('servers.chip_hint', { name: server })} onclick={() => (picking = true)}>
    {#if session.local}<Monitor size={compact ? 16 : 14} />{:else}<Server size={compact ? 16 : 14} />{/if}
    {#if !compact}
      <span class="label">{server}{#if session.repo}<span class="sep">/</span><span class="vault">{session.repo.name}</span>{/if}</span>
    {/if}
  </button>
</div>

{#if picking}
  <VaultPicker onclose={() => (picking = false)} />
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
</style>
