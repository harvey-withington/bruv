<script lang="ts">
  import type { RecentCard } from '../lib/api/contract.gen'
  import { placeLabel } from '../lib/activityText'
  import { boardFilter } from '../lib/boardFilter.svelte'
  import { t } from '../lib/i18n'
  import type { VaultStore } from '../lib/vault.svelte'
  import CardTile from './CardTile.svelte'
  import InboxColumn from './InboxColumn.svelte'
  import PlaceLink from './PlaceLink.svelte'

  // The Inbox's middle column: the cards changed last, wherever they are,
  // each under the place it is filed. The Inbox narrows them by the top
  // bar's search before they come here.
  interface Props {
    vault: VaultStore
    /** The cards to show: the vault's recent cards, filtered. */
    cards: readonly RecentCard[]
    onopencard: (cardId: string) => void
    onshowproject: (projectId: string) => void
  }
  let { vault, cards, onopencard, onshowproject }: Props = $props()

  const recent = $derived(vault.recent)
  const filtered = $derived(boardFilter.active && cards.length === 0)
</script>

<InboxColumn
  title={t('inbox.recent.title')}
  failure={recent.state === 'error' && recent.items.length === 0 ? t('inbox.recent.error', { error: recent.error }) : ''}
  onretry={() => void recent.refresh()}
  loading={recent.state === 'loading' || recent.state === 'idle'}
  empty={cards.length === 0 ? (filtered ? t('inbox.recent.no_matches', { query: boardFilter.query }) : t('inbox.recent.empty')) : ''}
  faint
  onclear={filtered ? () => boardFilter.clear() : undefined}
>
  <ul class="cards-grid">
    {#each cards as card (card.id)}
      {@const place = card.places[0]}
      {@const others = card.places.slice(1)}
      <li class="card-wrapper">
        {#if place}
          <span class="where">
            <PlaceLink {place} onshow={vault.path(place.project_id) ? () => onshowproject(place.project_id) : undefined} />
            {#if others.length > 0}
              <span class="more" title={t('inbox.recent.also', { places: others.map(placeLabel).join('; ') })}>{t('inbox.recent.more', { count: others.length })}</span>
            {/if}
          </span>
        {/if}
        <CardTile {card} categoryId="" tagColors={vault.tagColors} type={vault.cardType(card.type)} onopen={() => onopencard(card.id)} />
      </li>
    {/each}
  </ul>
</InboxColumn>

<style>
  .cards-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(230px, 1fr));
    gap: 0.5rem;
    align-content: start;
    margin: 0;
    padding: 0;
    list-style: none;
  }
  .card-wrapper {
    display: flex;
    flex-direction: column;
    gap: 0.2rem;
    min-width: 0;
  }
  .where {
    display: flex;
    gap: 0.3rem;
    min-width: 0;
    padding: 0 0.15rem;
  }
  .more {
    flex: none;
    color: var(--text-secondary);
    font-size: 0.67rem;
  }
</style>
