<script lang="ts">
  import { gridKeys } from '../lib/actions'
  import { ICON_CATEGORIES, searchIcons } from '../lib/iconCategories'
  import { t } from '../lib/i18n'
  import Icon from './Icon.svelte'

  // The built-in icons, by category, narrowed by typing. A click selects,
  // a double click selects and applies. Down from the search goes into
  // the grid, the arrows move through it, up from the top row comes back.
  interface Props {
    /** The selected icon's name; '' for none. */
    selected: string
    /** The colour the icons are previewed in; null for the text colour. */
    color: string | null
    onselect: (name: string) => void
    /** A double click: select this one and be done. */
    onapply: (name: string) => void
  }
  let { selected, color, onselect, onapply }: Props = $props()

  let query = $state('')
  let search = $state<HTMLInputElement | null>(null)
  let grid = $state<HTMLElement | null>(null)

  const found = $derived(searchIcons(ICON_CATEGORIES, query, (id) => t(`icon.category.${id}`)))
  const shown = $derived(found.flatMap((category) => category.icons))
  /** The one cell Tab stops on; the arrows reach the rest. */
  const tabStop = $derived(shown.includes(selected) ? selected : shown[0])

  function onSearchKeydown(event: KeyboardEvent): void {
    if (event.key !== 'ArrowDown') return
    const first = grid?.querySelector<HTMLElement>('[data-cell]')
    if (!first) return
    event.preventDefault()
    first.focus()
  }
</script>

<div class="ip-search-row">
  <input class="ip-search" type="text" aria-label={t('icon.search')} placeholder={t('icon.search')} autocomplete="off" spellcheck="false" bind:this={search} bind:value={query} onkeydown={onSearchKeydown} data-autofocus />
</div>
<div class="ip-icon-grid-wrap" style:color bind:this={grid} use:gridKeys={{ onabove: () => search?.focus() }}>
  {#each found as category (category.id)}
    <section class="ip-category" aria-label={t(`icon.category.${category.id}`)}>
      <h3 class="ip-category-label">{t(`icon.category.${category.id}`)}</h3>
      <div class="ip-icon-grid">
        {#each category.icons as name (name)}
          <button class="ip-icon-cell" class:selected={name === selected} title={name} aria-label={name} aria-pressed={name === selected} tabindex={name === tabStop ? 0 : -1} data-cell onclick={() => onselect(name)} ondblclick={() => onapply(name)}>
            <Icon value={name} size={18} />
          </button>
        {/each}
      </div>
    </section>
  {:else}
    <p class="empty-note">{t('icon.none_found')}</p>
  {/each}
</div>

<style>
  /* 1.0's grid: it fills what the picker leaves it, and scrolls. */
  .ip-search-row {
    margin-bottom: 10px;
  }
  .ip-search {
    width: 100%;
    padding: 6px 10px;
    background: none;
    border: 1px solid var(--border);
    border-radius: 6px;
    color: var(--text-primary);
    font-family: var(--font-control);
    font-size: 0.85rem;
    outline: none;
  }
  .ip-search:focus {
    border-color: var(--accent);
  }
  .ip-icon-grid-wrap {
    /* 36 px, or a full hit target on touch. */
    --cell: max(36px, var(--hit));
    flex: 1;
    min-height: 0;
    overflow-y: auto;
    color: var(--text-primary);
  }
  .ip-category {
    margin-bottom: 12px;
  }
  .ip-category-label {
    margin: 0 0 6px;
    color: var(--text-muted);
    font-size: 0.7em;
    font-weight: 400;
    letter-spacing: 0.05em;
    text-transform: uppercase;
  }
  .ip-icon-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(var(--cell), 1fr));
    gap: 4px;
  }
  .ip-icon-cell {
    display: flex;
    align-items: center;
    justify-content: center;
    width: var(--cell);
    height: var(--cell);
    padding: 0;
    background: none;
    border: 1px solid transparent;
    border-radius: 6px;
    color: inherit;
    cursor: pointer;
  }
  .ip-icon-cell:hover {
    background: var(--bg-hover);
  }
  .ip-icon-cell.selected {
    background: none;
    border-color: var(--accent);
    color: var(--accent);
  }
  /* Focus drawn inside the cell: the scrolling grid would clip an outline outside it. */
  .ip-icon-cell:focus-visible {
    outline-offset: -2px;
  }
</style>
