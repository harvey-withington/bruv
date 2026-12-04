<script lang="ts">
  import { X } from 'lucide-svelte'
  import { t } from '../lib/i18n'
  import { toasts } from '../lib/toast.svelte'
</script>

<div class="toasts" aria-live="polite">
  {#each toasts.items as toast (toast.id)}
    <div class="toast {toast.kind}" role={toast.kind === 'error' ? 'alert' : 'status'}>
      <span class="message">{toast.message}</span>
      <button class="dismiss" title={t('common.dismiss')} aria-label={t('common.dismiss')} onclick={() => toasts.dismiss(toast.id)}>
        <X size={16} />
      </button>
    </div>
  {/each}
</div>

<style>
  .toasts {
    position: fixed;
    right: var(--space-4);
    bottom: var(--space-4);
    left: var(--space-4);
    display: flex;
    flex-direction: column;
    align-items: flex-end;
    gap: var(--space-2);
    pointer-events: none;
  }
  .toast {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    max-width: 420px;
    padding: var(--space-2) var(--space-2) var(--space-2) var(--space-4);
    background: var(--bg-elevated);
    border: 1px solid var(--border);
    border-left-width: 4px;
    border-radius: var(--radius);
    box-shadow: 0 6px 24px var(--shadow-lg);
    pointer-events: auto;
  }
  .toast.success {
    border-left-color: var(--success);
  }
  .toast.error {
    border-left-color: var(--danger);
  }
  .message {
    flex: 1;
  }
  .dismiss {
    display: grid;
    place-items: center;
    width: var(--hit);
    height: var(--hit);
    background: none;
    border: none;
    border-radius: var(--radius);
    color: var(--text-muted);
    cursor: pointer;
  }
</style>
