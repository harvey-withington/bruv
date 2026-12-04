<script lang="ts">
  import { MapPin } from 'lucide-svelte'
  import { t } from '../lib/i18n'
  import { pathLabel, searchCategories, step } from '../lib/pins'
  import type { CategoryPath } from '../lib/vault.svelte'
  import Dialog from './Dialog.svelte'

  // Choosing a category to file a card in: every category in the vault,
  // by its full path, narrowed by typing. Arrows move, Enter picks.
  interface Props {
    title: string
    paths: readonly CategoryPath[]
    /** Categories not to offer: where the card already is. */
    exclude?: readonly string[]
    onpick: (path: CategoryPath) => void
    onclose: () => void
  }
  let { title, paths, exclude = [], onpick, onclose }: Props = $props()

  let query = $state('')
  let highlight = $state(0)
  const found = $derived(searchCategories(paths, query, exclude))

  function onKeydown(event: KeyboardEvent): void {
    if (event.key !== 'ArrowDown' && event.key !== 'ArrowUp') return
    event.preventDefault()
    highlight = step(highlight, event.key === 'ArrowDown' ? 1 : -1, found.length)
  }

  function onenter(): void {
    const path = found[highlight]
    if (path) onpick(path)
  }
</script>

<Dialog {title} size="small" {onclose} {onenter}>
  <input class="field" type="search" aria-label={t('pins.search')} placeholder={t('pins.search')} bind:value={query} oninput={() => (highlight = 0)} onkeydown={onKeydown} data-autofocus />
  <ul role="listbox" aria-label={title}>
    {#each found as path, index (path.category.id)}
      <li role="option" aria-selected={index === highlight}>
        <button class="menu-item" class:selected={index === highlight} tabindex="-1" onpointerenter={() => (highlight = index)} onclick={() => onpick(path)}><MapPin size={14} />{pathLabel(path)}</button>
      </li>
    {:else}
      <li class="empty-note">{t(paths.length === 0 ? 'pins.no_categories' : 'pins.none_found')}</li>
    {/each}
  </ul>
</Dialog>

<style>
  ul {
    min-height: 8rem;
    margin: var(--space-2) 0 0;
    padding: 0;
    list-style: none;
  }
  .empty-note {
    padding: var(--space-2);
  }
</style>
