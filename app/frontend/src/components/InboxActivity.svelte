<script lang="ts">
  import type { Activity } from '../lib/api/contract.gen'
  import { actionPhrase } from '../lib/activityText'
  import { boardFilter } from '../lib/boardFilter.svelte'
  import { t } from '../lib/i18n'
  import { fullTime, relativeTime } from '../lib/relativeTime'
  import type { VaultStore } from '../lib/vault.svelte'
  import InboxColumn from './InboxColumn.svelte'
  import PlaceLink from './PlaceLink.svelte'

  // The Inbox's last column: what was done to cards lately, newest first,
  // by anyone on any machine that shares the vault. Each entry is who and
  // what, then where and which card, then when, as 1.0 had it. An entry
  // opens its card while the card still exists.
  interface Props {
    vault: VaultStore
    /** The entries to show: the vault's activity, filtered. */
    entries: readonly Activity[]
    onopencard: (cardId: string) => void
    onshowproject: (projectId: string) => void
  }
  let { vault, entries, onopencard, onshowproject }: Props = $props()

  const activity = $derived(vault.activity)
  const filtered = $derived(boardFilter.active && entries.length === 0)
</script>

<InboxColumn
  title={t('activity.title')}
  failure={activity.state === 'error' && activity.items.length === 0 ? t('activity.error', { error: activity.error }) : ''}
  onretry={() => void activity.refresh()}
  loading={activity.state === 'loading' || activity.state === 'idle'}
  empty={entries.length === 0 ? (filtered ? t('activity.no_matches', { query: boardFilter.query }) : t('activity.empty')) : ''}
  faint
  onclear={filtered ? () => boardFilter.clear() : undefined}
>
  <ol class="activity-list">
    {#each entries as entry (entry.id)}
      {@const place = entry.place}
      {@const title = entry.card_title || t('activity.untitled')}
      <li class="activity-entry">
        <div class="entry-meta">
          <span class="actor" class:llm={entry.actor_type === 'llm'}>{entry.actor || t('activity.someone')}</span>
          <span class="action">{actionPhrase(entry)}</span>
        </div>
        <div class="entry-card">
          {#if place}
            <PlaceLink {place} onshow={vault.path(place.project_id) ? () => onshowproject(place.project_id) : undefined} />
          {/if}
          {#if entry.card_exists}
            <button class="card-link" title={title} onclick={() => onopencard(entry.card_id)}>{title}</button>
          {:else}
            <span class="gone-row"><span class="card-link gone">{title}</span>{#if entry.action !== 'deleted'}<span class="gone-note">{t('activity.card_gone')}</span>{/if}</span>
          {/if}
        </div>
        <time class="entry-time" datetime={entry.timestamp} title={fullTime(entry.timestamp)}>{relativeTime(entry.timestamp)}</time>
      </li>
    {/each}
  </ol>
</InboxColumn>

<style>
  .activity-list {
    display: flex;
    flex-direction: column;
    margin: 0;
    padding: 0;
    list-style: none;
  }
  .activity-entry {
    display: flex;
    flex-direction: column;
    gap: 0.2rem;
    min-width: 0;
    padding: 0.55rem 0.2rem;
    border-bottom: 1px solid var(--border-muted);
  }
  .activity-entry:last-child {
    border-bottom: none;
  }
  .entry-meta {
    display: flex;
    flex-wrap: wrap;
    align-items: baseline;
    gap: 0.3rem;
    min-width: 0;
  }
  .actor {
    color: var(--text-body);
    font-size: 0.75rem;
    font-weight: 600;
    white-space: nowrap;
  }
  .actor.llm {
    color: var(--accent);
  }
  .action {
    color: var(--text-secondary);
    font-size: 0.73rem;
  }
  .entry-card {
    display: flex;
    flex-direction: column;
    gap: 0.1rem;
    min-width: 0;
  }
  .card-link {
    max-width: 100%;
    padding: 0;
    overflow: hidden;
    background: none;
    border: none;
    color: var(--text-strong);
    font-family: inherit;
    font-size: 0.8rem;
    font-weight: 500;
    text-align: left;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  button.card-link {
    cursor: pointer;
  }
  button.card-link:hover {
    text-decoration: underline;
  }
  .gone-row {
    display: flex;
    align-items: baseline;
    gap: 0.3rem;
    min-width: 0;
  }
  .gone {
    color: var(--text-muted);
    text-decoration: line-through;
  }
  .gone-note {
    flex: none;
    color: var(--text-faint);
    font-size: 0.67rem;
  }
  .entry-time {
    margin-top: 0.05rem;
    color: var(--text-secondary);
    font-size: 0.65rem;
  }
</style>
