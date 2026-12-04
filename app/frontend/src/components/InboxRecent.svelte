<script lang="ts">
  import { placeLabel } from '../lib/activityText'
  import { boardFilter } from '../lib/boardFilter.svelte'
  import { t } from '../lib/i18n'
  import type { VaultStore } from '../lib/vault.svelte'
  import CardTile from './CardTile.svelte'
  import InboxColumn from './InboxColumn.svelte'
  import PlaceLink from './PlaceLink.svelte'

  // The Inbox's middle column: the cards changed last, wherever they are,
  // each under the place it is filed. The search in the top bar narrows it.
  interface Props {
    vault: VaultStore
    onopencard: (cardId: string) => void
    onshowproject: (projectId: string) => void
  }
  let { vault, onopencard, onshowproject }: Props = $props()

  const recent = $derived(vault.recent)
  const context = $derived({ cardTypes: vault.cardTypes, tags: [] })
  const shown = $derived(boardFilter.active ? recent.items.filter((card) => boardFilter.matches(card, context)) : recent.items)
</script>

<InboxColumn
  title={t('inbox.recent.title')}
  count={boardFilter.active ? t('category.count_of', { shown: shown.length, count: recent.items.length }) : recent.items.length}
  failure={recent.state === 'error' && recent.items.length === 0 ? t('inbox.recent.error', { error: recent.error }) : ''}
  onretry={() => void recent.refresh()}
  loading={recent.state === 'loading' || recent.state === 'idle'}
  empty={shown.length === 0 ? t(boardFilter.active ? 'inbox.recent.no_matches' : 'inbox.recent.empty') : ''}
>
  <ul class="cards">
    {#each shown as card (card.id)}
      {@const place = card.places[0]}
      {@const others = card.places.slice(1)}
      <li>
        <span class="where">
          {#if place}
            <PlaceLink {place} onshow={vault.path(place.project_id) ? () => onshowproject(place.project_id) : undefined} />
            {#if others.length > 0}
              <span class="more" title={t('inbox.recent.also', { places: others.map(placeLabel).join('; ') })}>{t('inbox.recent.more', { count: others.length })}</span>
            {/if}
          {:else}
            <span class="nowhere">{t('inbox.recent.unfiled')}</span>
          {/if}
        </span>
        <CardTile {card} categoryId="" tagColors={vault.tagColors} type={vault.cardType(card.type)} onopen={() => onopencard(card.id)} />
      </li>
    {/each}
  </ul>
</InboxColumn>

<style>
  .cards {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(230px, 1fr));
    gap: var(--space-3) var(--space-2);
    align-content: start;
    min-height: 0;
    margin: 0;
    padding: 2px;
    overflow-y: auto;
    list-style: none;
  }
  li {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: var(--space-1);
    min-width: 0;
  }
  .where {
    display: flex;
    gap: var(--space-2);
    min-width: 0;
    color: var(--text-muted);
    font-size: var(--text-sm);
  }
  .more {
    flex: none;
  }
  .nowhere {
    color: var(--text-faint);
  }
</style>
