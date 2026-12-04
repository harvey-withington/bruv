<script lang="ts">
  import { Bot } from 'lucide-svelte'
  import { actionPhrase, matchesActivity } from '../lib/activityText'
  import { boardFilter } from '../lib/boardFilter.svelte'
  import { t } from '../lib/i18n'
  import { fullTime, relativeTime } from '../lib/relativeTime'
  import type { VaultStore } from '../lib/vault.svelte'
  import InboxColumn from './InboxColumn.svelte'
  import PlaceLink from './PlaceLink.svelte'

  // The Inbox's last column: what was done to cards lately, newest first,
  // by anyone on any machine that shares the vault. An entry opens its
  // card while the card still exists.
  interface Props {
    vault: VaultStore
    onopencard: (cardId: string) => void
    onshowproject: (projectId: string) => void
  }
  let { vault, onopencard, onshowproject }: Props = $props()

  const activity = $derived(vault.activity)
  const shown = $derived(boardFilter.active ? activity.items.filter((entry) => matchesActivity(entry, boardFilter.query)) : activity.items)
</script>

<InboxColumn
  title={t('activity.title')}
  count={boardFilter.active ? t('category.count_of', { shown: shown.length, count: activity.items.length }) : activity.items.length}
  failure={activity.state === 'error' && activity.items.length === 0 ? t('activity.error', { error: activity.error }) : ''}
  onretry={() => void activity.refresh()}
  loading={activity.state === 'loading' || activity.state === 'idle'}
  empty={shown.length === 0 ? t(boardFilter.active ? 'activity.no_matches' : 'activity.empty') : ''}
>
  <ul class="feed">
    {#each shown as entry (entry.id)}
      {@const place = entry.place}
      {@const title = entry.card_title || t('activity.untitled')}
      <li>
        <p class="what">
          <span class="actor" class:ai={entry.actor_type === 'llm'}>
            {#if entry.actor_type === 'llm'}<Bot size={12} aria-label={t('activity.ai')} />{/if}{entry.actor || t('activity.someone')}
          </span>
          {actionPhrase(entry)}
          {#if entry.card_exists}
            <button class="card" title={t('activity.open', { title })} onclick={() => onopencard(entry.card_id)}>{title}</button>
          {:else}
            <span class="card gone">{title}</span>
            {#if entry.action !== 'deleted'}<span class="gone-note">{t('activity.card_gone')}</span>{/if}
          {/if}
        </p>
        <p class="where">
          {#if place}
            <PlaceLink {place} onshow={vault.path(place.project_id) ? () => onshowproject(place.project_id) : undefined} />
          {/if}
          <time datetime={entry.timestamp} title={fullTime(entry.timestamp)}>{relativeTime(entry.timestamp)}</time>
        </p>
      </li>
    {/each}
  </ul>
</InboxColumn>

<style>
  .feed {
    display: grid;
    align-content: start;
    min-height: 0;
    margin: 0;
    padding: 0;
    overflow-y: auto;
    list-style: none;
  }
  li {
    display: grid;
    gap: var(--space-1);
    min-width: 0;
    padding: var(--space-2) 0;
    border-bottom: 1px solid var(--border-muted);
  }
  p {
    margin: 0;
    min-width: 0;
  }
  .what {
    color: var(--text-secondary);
    overflow-wrap: anywhere;
  }
  .actor {
    display: inline-flex;
    align-items: center;
    gap: var(--space-1);
    color: var(--text-primary);
    font-weight: 600;
  }
  .actor.ai {
    color: var(--accent);
  }
  .card {
    color: var(--text-primary);
    font-weight: 500;
  }
  button.card {
    padding: 0;
    background: none;
    border: none;
    text-align: left;
    cursor: pointer;
  }
  button.card:hover,
  button.card:focus-visible {
    color: var(--accent);
    text-decoration: underline;
  }
  .gone {
    text-decoration: line-through;
  }
  .gone-note {
    color: var(--text-faint);
    font-size: var(--text-sm);
  }
  .where {
    display: flex;
    align-items: baseline;
    gap: var(--space-2);
    color: var(--text-muted);
    font-size: var(--text-sm);
  }
  time {
    flex: none;
    margin-left: auto;
    color: var(--text-faint);
  }
</style>
