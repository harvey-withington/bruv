<script lang="ts">
  import { Layers, Search, Tags, Type, X } from 'lucide-svelte'
  import { boardFilter, FILTER_FIELDS, type FilterField } from '../lib/boardFilter.svelte'
  import { t } from '../lib/i18n'

  // The top bar's search: filters the board on show as you type. The
  // three toggles choose what the words are matched against.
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
      <button class="icon-btn small" title={t('search.clear')} aria-label={t('search.clear')} onclick={() => boardFilter.clear()}><X size={12} /></button>
    {/if}
  </span>
  {#each FILTER_FIELDS as field (field)}
    {@const FieldIcon = ICONS[field]}
    <button class="icon-btn toggle" class:on={boardFilter.fields.has(field)} title={t(`search.by.${field}`)} aria-label={t(`search.by.${field}`)} aria-pressed={boardFilter.fields.has(field)} {disabled} onclick={() => boardFilter.toggle(field)}><FieldIcon size={14} /></button>
  {/each}
</div>

<style>
  .search {
    display: flex;
    align-items: center;
    gap: 2px;
    min-width: 0;
  }
  .box {
    display: flex;
    align-items: center;
    gap: var(--space-1);
    min-width: 0;
    padding: 0 var(--space-2);
    background: var(--bg-base);
    border: 1px solid var(--border);
    border-radius: var(--radius-sm);
    color: var(--text-muted);
  }
  .box:focus-within {
    border-color: var(--accent);
  }
  input {
    width: 200px;
    min-width: 60px;
    min-height: calc(var(--hit) - 4px);
    padding: 0;
    background: none;
    border: none;
    outline: none;
    color: var(--text-primary);
  }
  input::-webkit-search-cancel-button {
    display: none;
  }
  .toggle {
    color: var(--text-faint);
  }
  .toggle.on {
    color: var(--accent);
  }
  @media (max-width: 600px) {
    /* A bar this narrow has no room for it beside the place and the buttons: it takes the row under them. */
    .search {
      order: 10;
      flex: 1 0 100%;
      padding-bottom: var(--space-2);
    }
    .box {
      flex: 1 1 0;
    }
    input {
      width: 100%;
      min-width: 0;
    }
    .toggle {
      width: 28px;
    }
  }
</style>
