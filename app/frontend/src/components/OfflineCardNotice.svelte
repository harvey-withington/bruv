<script lang="ts">
  import { t } from '../lib/i18n'
  import { offline } from '../lib/offline.svelte'
  import { placesText } from '../lib/offline/text'
  import type { VaultStore } from '../lib/vault.svelte'
  import OfflineConflictDialog from './OfflineConflictDialog.svelte'

  // Where an offline card's edits stand, inside the card dialog, as 1.0's
  // banner: saved on this device, syncing, clashing with edits made on the
  // server (resolve them), or a failed sync (try again). Working offline it
  // also says where the card is pinned, since that cannot be changed here.
  interface Props {
    vault: VaultStore
    cardId: string
  }
  let { vault, cardId }: Props = $props()

  const summary = $derived(offline.summary(cardId))
  const places = $derived(summary ? placesText(summary.categoryIds, (id) => vault.categoryPath(id)) : '')
  let resolving = $state(false)
</script>

{#if summary}
  {#if offline.working && places}
    <div class="offline-banner" role="note">
      <span class="place">{t('offline.card.place', { place: places })}</span>
    </div>
  {/if}
  {#if summary.status === 'conflict'}
    <div class="offline-banner warn" role="status">
      <span>{t('offline.card.conflict')}</span>
      <button class="btn" onclick={() => (resolving = true)}>{t('offline.card.settle')}</button>
    </div>
  {:else if summary.status === 'error' || (summary.status === 'pending' && summary.syncError)}
    <div class="offline-banner warn" role="status">
      <span>{t('offline.card.error', { error: summary.syncError ?? '' })}</span>
      <button class="btn" disabled={offline.syncing || offline.working} onclick={() => void offline.sync()}>{t('common.retry')}</button>
    </div>
  {:else if summary.status === 'pending'}
    <div class="offline-banner" role="status">
      <span>{t(offline.working ? 'offline.card.saved_here' : 'offline.card.sending')}</span>
    </div>
  {/if}
{/if}

{#if resolving}
  <OfflineConflictDialog {cardId} onclose={() => (resolving = false)} />
{/if}

<style>
  .offline-banner {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 0.75rem;
    padding: 0.5rem 0.9rem;
    margin: 0 1.25rem 0.5rem;
    border-radius: 6px;
    background: var(--bg-elevated);
    border: 1px solid var(--border);
    color: var(--text-secondary);
    font-size: 0.8rem;
  }
  .offline-banner.warn {
    background: var(--warning-bg);
    border-color: var(--warning-border);
    color: var(--warning-text);
  }
  .offline-banner .btn {
    flex-shrink: 0;
  }
  .place {
    white-space: pre-line;
  }
</style>
