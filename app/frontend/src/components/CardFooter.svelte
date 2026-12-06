<script lang="ts">
  import { ArrowUpRight, Trash2 } from 'lucide-svelte'
  import type { CardDetail } from '../lib/api/contract.gen'
  import { t } from '../lib/i18n'
  import { offline } from '../lib/offline.svelte'
  import type { VaultStore } from '../lib/vault.svelte'
  import CardShareMenu from './CardShareMenu.svelte'
  import OfflineToggle from './OfflineToggle.svelte'
  import SaveIndicator from './SaveIndicator.svelte'

  // The open card's footer, as 1.0's: when it was made on the left; on the
  // right whether it is saving, keeping it on this device, and promoting,
  // sharing and deleting it (those three need the server).
  interface Props {
    vault: VaultStore
    detail: CardDetail
    onpromote: () => void
    ondelete: () => void
  }
  let { vault, detail, onpromote, ondelete }: Props = $props()
</script>

<footer>
  <span class="created">{t('card.created', { date: detail.card.created_at.slice(0, 10) })}</span>
  <SaveIndicator saving={vault.cardSaving} />
  <OfflineToggle cardId={detail.card.id} title={detail.card.title} />
  {#if !offline.working}
    <button class="action promote" title={t('promote.hint')} aria-label={t('promote.action')} onclick={onpromote}><ArrowUpRight size={14} /><span class="label">{t('promote.action')}</span></button>
    <CardShareMenu {vault} />
    <button class="action delete" title={t('card.delete_hint')} aria-label={t('common.delete')} onclick={ondelete}><Trash2 size={14} /><span class="label">{t('common.delete')}</span></button>
  {/if}
</footer>

<style>
  footer {
    display: flex;
    flex-shrink: 0;
    align-items: center;
    gap: 0.5rem;
    padding: 0.75rem 1.25rem;
    border-top: 1px solid var(--border-muted);
  }
  .created {
    margin-right: auto;
    color: var(--text-faint);
    font-size: 0.75rem;
  }
  .action {
    display: inline-flex;
    align-items: center;
    gap: 0.3rem;
    padding: 0.3rem 0.7rem;
    background: transparent;
    border: none;
    border-radius: 4px;
    color: var(--text-muted);
    font-size: 0.8rem;
    cursor: pointer;
  }
  .promote:hover,
  .promote:focus-visible {
    background: var(--bg-hover);
    color: var(--accent);
  }
  .delete:hover,
  .delete:focus-visible {
    background: color-mix(in srgb, var(--danger-light) 10%, transparent);
    color: var(--danger-light);
  }
  @media (max-width: 640px) {
    /* A phone has no room for the date, or for the buttons' words: they
       keep their icons, and their names as tooltips and for screen readers. */
    footer {
      justify-content: flex-end;
    }
    .created {
      display: none;
    }
    footer :global(.label) {
      display: none;
    }
  }
</style>
