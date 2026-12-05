<script lang="ts">
  import { ChevronDown, ChevronRight, Smile } from 'lucide-svelte'
  import type { CardTypeInfo, CategoryEdit, CategoryView } from '../lib/api/contract.gen'
  import { draggable } from '../lib/dnd.svelte'
  import { t } from '../lib/i18n'
  import CategoryTypeChecks from './CategoryTypeChecks.svelte'
  import DraftField from './DraftField.svelte'
  import Icon from './Icon.svelte'

  // One category in project settings, as 1.0's accordion row: its icon,
  // name and the types it takes, with the icon button beside; opened, its
  // name, description and accepted types, each saved as it is left. The
  // row drags to reorder the project's categories.
  interface Props {
    category: CategoryView
    cardTypes: readonly CardTypeInfo[]
    /** The drop zone the row is dragged within. */
    zone: string
    expanded: boolean
    ontoggle: () => void
    onedit: (edit: CategoryEdit) => void
    onicon: () => void
  }
  let { category, cardTypes, zone, expanded, ontoggle, onedit, onicon }: Props = $props()

  const accepted = $derived(category.accepted_types ?? [])

  // A category always has a name: emptying the field leaves it as it was.
  function rename(name: string): void {
    if (name) onedit({ name })
  }
</script>

<div class="cat-row" class:expanded use:draggable={{ kind: 'category', id: category.id, zone }}>
  <div class="cat-header-row">
    <button class="cat-header" aria-expanded={expanded} onclick={ontoggle}>
      <span class="cat-expand">
        {#if expanded}<ChevronDown size={14} />{:else}<ChevronRight size={14} />{/if}
      </span>
      {#if category.icon}<span class="cat-icon-display"><Icon value={category.icon} size={14} /></span>{/if}
      <span class="cat-name">{category.name}</span>
      {#if accepted.length > 0}
        <span class="cat-types-badge">{t('project_settings.n_types', { count: accepted.length })}</span>
      {:else}
        <span class="cat-types-all">{t('project_settings.all_types')}</span>
      {/if}
    </button>
    <button class="cat-icon-btn" title={t('category.icon')} aria-label={t('category.icon')} onclick={onicon}><Smile size={13} /></button>
  </div>
  {#if expanded}
    <div class="cat-detail">
      <label class="labelled">
        <span class="field-label">{t('project_settings.name')}</span>
        <DraftField value={category.name} label={t('category.name')} oncommit={rename} />
      </label>
      <label class="labelled">
        <span class="field-label">{t('project_settings.description')}</span>
        <DraftField value={category.description ?? ''} label={t('category.description')} placeholder={t('category.description_placeholder')} oncommit={(description) => onedit({ description })} />
      </label>
      <CategoryTypeChecks {cardTypes} {accepted} onchange={(accepted_types) => onedit({ accepted_types })} />
    </div>
  {/if}
</div>

<style>
  /* 1.0's ProjectSettingsDialog category row. */
  .cat-row {
    overflow: hidden;
    border: 1px solid var(--border-muted);
    border-radius: 6px;
    transition: border-color var(--duration-normal);
  }
  .cat-row.expanded {
    border-color: color-mix(in srgb, var(--accent) 40%, var(--border));
  }
  .cat-header-row {
    display: flex;
    align-items: stretch;
  }
  .cat-header {
    display: flex;
    flex: 1;
    align-items: center;
    gap: 0.35rem;
    min-width: 0;
    padding: 0.45rem 0.6rem;
    background: none;
    border: none;
    color: var(--text-body);
    font-size: 0.82rem;
    text-align: left;
    cursor: pointer;
    transition: background var(--duration-fast);
  }
  .cat-header:hover {
    background: var(--bg-hover);
  }
  .cat-expand,
  .cat-icon-display {
    display: inline-flex;
    flex-shrink: 0;
    align-items: center;
    color: var(--text-muted);
  }
  .cat-name {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    font-weight: 500;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .cat-types-badge {
    padding: 0.05rem 0.3rem;
    background: var(--bg-elevated);
    border: 1px solid var(--border-muted);
    border-radius: 3px;
    color: var(--text-muted);
    font-size: 0.65rem;
  }
  .cat-types-all {
    color: var(--text-muted);
    font-size: 0.65rem;
    font-style: italic;
  }
  .cat-icon-btn {
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 0 0.55rem;
    background: none;
    border: none;
    border-left: 1px solid var(--border-muted);
    color: var(--text-muted);
    cursor: pointer;
    transition:
      color var(--duration-fast),
      background var(--duration-fast);
  }
  .cat-icon-btn:hover {
    background: var(--bg-hover);
    color: var(--icon-picker-accent);
  }
  .cat-detail {
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
    padding: 0.65rem;
    background: var(--bg-elevated);
    border-top: 1px solid var(--border-muted);
  }
  .labelled {
    display: flex;
    flex-direction: column;
    gap: 0.2rem;
  }
  .field-label {
    color: var(--text-secondary);
    font-size: 0.75rem;
    font-weight: 500;
  }
  .labelled :global(.field) {
    padding: 0.4rem 0.5rem;
    background: var(--bg-surface);
    border: 1px solid var(--border);
    border-radius: 5px;
    color: var(--text-primary);
    font-family: inherit;
    font-size: 0.85rem;
    outline: none;
  }
  .labelled :global(.field:focus) {
    border-color: var(--accent);
  }
</style>
