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

<input class="field" type="search" aria-label={t('icon.search')} placeholder={t('icon.search')} autocomplete="off" spellcheck="false" bind:this={search} bind:value={query} onkeydown={onSearchKeydown} data-autofocus />
<div class="grid" style:color bind:this={grid} use:gridKeys={{ onabove: () => search?.focus() }}>
  {#each found as category (category.id)}
    <section aria-label={t(`icon.category.${category.id}`)}>
      <h3>{t(`icon.category.${category.id}`)}</h3>
      <div class="cells">
        {#each category.icons as name (name)}
          <button class="cell" class:selected={name === selected} title={name} aria-label={name} aria-pressed={name === selected} tabindex={name === tabStop ? 0 : -1} data-cell onclick={() => onselect(name)} ondblclick={() => onapply(name)}>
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
  .grid {
    /* 36 px, or a full hit target on touch. */
    --cell: max(36px, var(--hit));
    height: min(360px, 50vh);
    margin-top: var(--space-3);
    overflow-y: auto;
    color: var(--text-primary);
  }
  section {
    margin-bottom: var(--space-3);
  }
  h3 {
    margin: 0 0 var(--space-1);
    font-size: var(--text-sm);
    font-weight: 500;
    color: var(--text-muted);
  }
  .cells {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(var(--cell), 1fr));
    gap: var(--space-1);
  }
  .cell {
    display: grid;
    place-items: center;
    width: var(--cell);
    height: var(--cell);
    padding: 0;
    background: none;
    border: 1px solid transparent;
    border-radius: var(--radius-sm);
    color: inherit;
    cursor: pointer;
  }
  .cell:hover {
    background: var(--bg-hover);
  }
  .cell.selected {
    background: var(--bg-subtle);
    border-color: var(--accent);
  }
  /* Focus drawn inside the cell: the scrolling grid would clip an outline outside it. */
  .cell:focus-visible {
    outline-offset: -2px;
  }
</style>
