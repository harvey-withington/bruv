<script lang="ts">
  import { confirmState } from '../lib/confirm.svelte'
  import { t } from '../lib/i18n'
  import Dialog from './Dialog.svelte'

  // 1.0's confirm: the question on its own, no header or close button,
  // then Cancel and Confirm.
  let buttons = $state<HTMLElement | null>(null)

  // Enter activates the focused button (Tab to Cancel, Enter cancels);
  // with focus anywhere else it goes ahead.
  function onenter(): void {
    const focused = document.activeElement
    if (focused instanceof HTMLButtonElement && buttons?.contains(focused)) focused.click()
    else confirmState.answer(true)
  }
</script>

{#if confirmState.pending}
  {@const pending = confirmState.pending}
  <Dialog title={pending.title ?? pending.message ?? t('common.confirm')} role="alertdialog" size="small" bare onclose={() => confirmState.answer(false)} {onenter}>
    <div class="confirm">
      {#if pending.title}<p class="confirm-message">{pending.title}</p>{/if}
      {#if pending.message}<p class="confirm-message">{pending.message}</p>{/if}
      <div class="confirm-actions" bind:this={buttons}>
        <button class="btn-cancel" onclick={() => confirmState.answer(false)}>{t('common.cancel')}</button>
        <button class="btn-confirm" class:danger={pending.danger !== false} onclick={() => confirmState.answer(true)}>
          {pending.confirmLabel ?? t('common.confirm')}
        </button>
      </div>
    </div>
  </Dialog>
{/if}

<style>
  .confirm {
    padding: 1.5rem;
  }
  /* As wide as its question, between 1.0's 300px and 420px; a phone's whole screen. */
  @media (min-width: 641px) {
    :global(div.dialog:has(> .confirm)) {
      width: auto;
      min-width: 300px;
    }
  }
  .confirm-message {
    margin: 0 0 1.25rem;
    color: var(--text-body);
    font-size: 0.9rem;
    line-height: 1.5;
  }
  .confirm-message + .confirm-message {
    margin-top: -0.75rem;
  }
  .confirm-actions {
    display: flex;
    justify-content: flex-end;
    gap: 0.5rem;
  }
  .btn-cancel,
  .btn-confirm {
    padding: 0.4rem 0.9rem;
    border-radius: 5px;
    font-size: 0.85rem;
    cursor: pointer;
  }
  .btn-cancel {
    background: var(--bg-elevated);
    border: 1px solid var(--border);
    color: var(--text-body);
  }
  .btn-cancel:hover {
    background: var(--bg-surface);
    border-color: var(--border-muted);
  }
  .btn-confirm {
    background: var(--accent);
    border: none;
    color: var(--on-color);
    font-weight: 500;
  }
  .btn-confirm.danger {
    background: var(--danger-light);
  }
  .btn-confirm:hover {
    opacity: 0.85;
  }
</style>
