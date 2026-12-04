<script lang="ts">
  import { confirmState } from '../lib/confirm.svelte'
  import { t } from '../lib/i18n'
  import Dialog from './Dialog.svelte'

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
  <Dialog title={pending.title} role="alertdialog" size="small" onclose={() => confirmState.answer(false)} {onenter}>
    {#if pending.message}
      <p>{pending.message}</p>
    {/if}
    {#snippet footer()}
      <div class="buttons" bind:this={buttons}>
        <button class="cancel" onclick={() => confirmState.answer(false)}>{t('common.cancel')}</button>
        <button class="confirm" class:danger={pending.danger !== false} onclick={() => confirmState.answer(true)}>
          {pending.confirmLabel}
        </button>
      </div>
    {/snippet}
  </Dialog>
{/if}

<style>
  p {
    margin: 0;
    line-height: 1.5;
  }
  .buttons {
    display: flex;
    gap: var(--space-2);
  }
  button {
    min-height: var(--hit);
    padding: 0 var(--space-4);
    border-radius: var(--radius-sm);
    cursor: pointer;
  }
  .cancel {
    background: var(--bg-elevated);
    border: 1px solid var(--border);
    color: var(--text-body);
  }
  .cancel:hover {
    border-color: var(--border-hover);
  }
  .confirm {
    background: var(--accent);
    border: none;
    color: var(--on-color);
    font-weight: 500;
  }
  .confirm.danger {
    background: var(--danger);
  }
  .confirm:hover {
    opacity: 0.85;
  }
</style>
