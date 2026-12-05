<script lang="ts">
  import { t } from '../lib/i18n'
  import { offline } from '../lib/offline.svelte'
  import { placesText } from '../lib/offline/text'
  import type { VaultStore } from '../lib/vault.svelte'
  import OfflineConflictDialog from './OfflineConflictDialog.svelte'

  // Where the edits to a card kept on this device stand, inside its
  // dialog: saved here, on their way, clashing with edits made on the
  // server (settle them), or refused (try again). Working offline it also
  // says where the card is filed, since that cannot be changed from here.
  interface Props {
    vault: VaultStore
    cardId: string
  }
  let { vault, cardId }: Props = $props()

  const summary = $derived(offline.summary(cardId))
  let settling = $state(false)
</script>

{#if summary}
  {#if offline.working}
    <p class="notice place" role="note">{t('offline.card.place', { place: placesText(summary.categoryIds, (id) => vault.categoryPath(id)) })}</p>
  {/if}
  {#if summary.status === 'conflict'}
    <p class="notice warn" role="status">
      <span>{t('offline.card.conflict')}</span>
      <button class="btn" onclick={() => (settling = true)}>{t('offline.card.settle')}</button>
    </p>
  {:else if summary.status === 'error' || (summary.status === 'pending' && summary.syncError)}
    <p class="notice warn" role="status">
      <span>{t('offline.card.error', { error: summary.syncError ?? '' })}</span>
      <button class="btn" disabled={offline.syncing || offline.working} onclick={() => void offline.sync()}>{t('common.retry')}</button>
    </p>
  {:else if summary.status === 'pending'}
    <p class="notice" role="status">{t(offline.working ? 'offline.card.saved_here' : 'offline.card.sending')}</p>
  {/if}
{/if}

{#if settling}
  <OfflineConflictDialog {cardId} onclose={() => (settling = false)} />
{/if}

<style>
  .notice {
    display: flex;
    gap: var(--space-3);
    align-items: center;
    justify-content: space-between;
    margin: 0 0 var(--space-2);
    padding: var(--space-2) var(--space-3);
    background: var(--bg-elevated);
    border: 1px solid var(--border);
    border-radius: var(--radius-sm);
    color: var(--text-secondary);
    font-size: var(--text-sm);
  }
  .warn {
    background: var(--warning-bg);
    border-color: var(--warning-border);
    color: var(--warning-text);
  }
  .place {
    white-space: pre-line;
  }
  .btn {
    flex: none;
  }
</style>
