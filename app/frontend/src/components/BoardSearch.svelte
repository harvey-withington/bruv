<script lang="ts">
  import { Check, Layers, Search, Tags, Type, X } from 'lucide-svelte'
  import { boardFilter, FILTER_FIELDS, type FilterField } from '../lib/boardFilter.svelte'
  import { t } from '../lib/i18n'

  // The top bar's search: filters the board on show as you type. The
  // three toggles, joined to the box as in 1.0, choose what the words are
  // matched against; one that is on carries a green tick.
  interface Props {
    /** Off when there is no board to filter. */
    disabled?: boolean
  }
  let { disabled = false }: Props = $props()

  const ICONS: Record<FilterField, typeof Type> = { title: Type, type: Layers, tags: Tags }

  function onkeydown(event: KeyboardEvent): void {
    if (event.key !== 'Escape' || !boardFilter.active) return
    event.stopPropagation()
    boardFilter.clear()
  }
</script>

<div class="search" role="search" title={disabled ? t('search.need_project') : undefined}>
  <span class="box">
    <Search size={14} />
    <input type="search" aria-label={t('search.label')} placeholder={t('search.placeholder')} autocomplete="off" spellcheck="false" {disabled} bind:value={boardFilter.query} {onkeydown} />
    {#if boardFilter.active}
      <button class="clear" title={t('search.clear')} aria-label={t('search.clear')} onclick={() => boardFilter.clear()}><X size={12} /></button>
    {/if}
  </span>
  <span class="filters">
    {#each FILTER_FIELDS as field (field)}
      {@const FieldIcon = ICONS[field]}
      {@const on = boardFilter.fields.has(field)}
      <button class="toggle" class:on title={t(`search.by.${field}`)} aria-label={t(`search.by.${field}`)} aria-pressed={on} {disabled} onclick={() => boardFilter.toggle(field)}>
        <FieldIcon size={13} />
        {#if on}<span class="check"><Check size={10} strokeWidth={3} /></span>{/if}
      </button>
    {/each}
  </span>
</div>

<style>
  .search {
    display: flex;
    align-items: center;
    min-width: 0;
    margin: 0 auto;
    overflow: hidden;
    background: var(--bg-elevated);
    border: 1px solid var(--border);
    border-radius: 6px;
    transition: border-color var(--duration-normal);
  }
  .search:focus-within {
    border-color: var(--accent);
  }
  .box {
    display: flex;
    flex: 1;
    align-items: center;
    gap: 0.4rem;
    min-width: 0;
    padding: 0.3rem 0.6rem;
    color: var(--text-primary);
  }
  input {
    font-family: var(--font-control);
    width: 200px;
    min-width: 60px;
    padding: 0;
    background: none;
    border: none;
    outline: none;
    color: var(--text-primary);
    font-size: 0.8rem;
  }
  input::placeholder {
    color: var(--text-faint);
  }
  input::-webkit-search-cancel-button {
    display: none;
  }
  .clear {
    display: flex;
    flex: none;
    align-items: center;
    padding: 0.2rem;
    background: none;
    border: none;
    color: var(--text-faint);
    cursor: pointer;
  }
  .clear:hover {
    color: var(--text-strong);
  }
  .filters {
    display: flex;
    align-items: center;
    border-left: 1px solid var(--border);
  }
  .toggle {
    position: relative;
    display: flex;
    flex: none;
    align-items: center;
    justify-content: center;
    width: 28px;
    height: 28px;
    background: none;
    border: none;
    border-right: 1px solid var(--border);
    color: var(--text-faint);
    cursor: pointer;
    transition:
      color var(--duration-normal),
      background var(--duration-normal);
  }
  .toggle:last-child {
    border-right: none;
  }
  .toggle:hover:not(:disabled) {
    background: var(--bg-subtle-hover);
    color: var(--text-muted);
  }
  .toggle.on {
    color: var(--text-secondary);
  }
  .toggle:disabled {
    cursor: default;
  }
  .check {
    position: absolute;
    right: 2px;
    bottom: 2px;
    display: flex;
    color: var(--success);
    line-height: 1;
  }
  @media (max-width: 600px) {
    /* A bar this narrow has no room for it beside the place and the buttons: it takes the row under them. */
    .search {
      order: 10;
      flex: 1 0 100%;
      margin: 0 0 var(--space-2);
    }
    input {
      width: 100%;
      min-width: 0;
    }
  }
  @media (pointer: coarse) {
    .toggle {
      width: 40px;
      height: 40px;
    }
  }
</style>
