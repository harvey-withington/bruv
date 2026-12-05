<script lang="ts">
  import type { Card } from '../../lib/api/contract.gen'
  import { t } from '../../lib/i18n'
  import { errorMessage, showToast } from '../../lib/toast.svelte'
  import type { VaultStore } from '../../lib/vault.svelte'

  /** The tag the server gives a clip whose post it couldn't read (capture.PendingTag). */
  const PENDING_TAG = 'clip-pending'

  // 1.0's banner in the card dialog for a clip the server couldn't read:
  // it points at the clipper extension to finish it, or tries the server
  // again. Success takes the tag off, and the card's event hides this.
  interface Props {
    vault: VaultStore
    card: Card
  }
  let { vault, card }: Props = $props()

  let retrying = $state(false)

  async function retry(): Promise<void> {
    retrying = true
    try {
      await vault.captures.finish(card.id)
      showToast(t('capture.pending.retried'), 'success')
    } catch (error) {
      showToast(t('capture.error.finish', { error: errorMessage(error) }), 'error')
    } finally {
      retrying = false
    }
  }
</script>

{#if card.tags.includes(PENDING_TAG)}
  <div class="pending-clip-banner" role="status">
    <div class="pending-clip-text">
      <strong>{t('capture.pending.banner')}</strong>
      <span class="pending-clip-detail">{t('capture.pending.banner_detail')}</span>
    </div>
    <button class="pending-clip-retry" type="button" disabled={retrying} onclick={() => void retry()}>{t(retrying ? 'capture.pending.retrying' : 'capture.pending.retry')}</button>
  </div>
{/if}

<style>
  .pending-clip-banner {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 0.75rem;
    padding: 0.6rem 0.9rem;
    margin: 0 1.25rem 0.5rem;
    border-radius: 6px;
    background: var(--warning-bg);
    border: 1px solid var(--warning-border);
    color: var(--warning-text);
  }
  .pending-clip-text {
    display: flex;
    flex-direction: column;
    gap: 0.1rem;
    min-width: 0;
  }
  .pending-clip-text strong {
    font-size: 0.85rem;
    font-weight: 600;
  }
  .pending-clip-detail {
    font-size: 0.75rem;
    opacity: 0.85;
  }
  .pending-clip-retry {
    flex-shrink: 0;
    padding: 0.35rem 0.75rem;
    border-radius: 4px;
    border: 1px solid var(--warning-border);
    background: transparent;
    color: var(--warning-text);
    font: inherit;
    font-size: 0.8rem;
    font-weight: 500;
    cursor: pointer;
  }
  .pending-clip-retry:hover:not(:disabled) {
    background: var(--warning-border);
  }
  .pending-clip-retry:disabled {
    cursor: default;
    opacity: 0.7;
  }
</style>
