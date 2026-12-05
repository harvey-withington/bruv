<script lang="ts">
  import { X } from 'lucide-svelte'
  import type { TransitionConfig } from 'svelte/transition'
  import { t } from '../lib/i18n'
  import { toasts } from '../lib/toast.svelte'

  // 1.0's toasts: bottom right, each tinted by its kind, rising in and
  // sinking out.
  const OUT_MS = 200

  function sinkOut(_node: Element): TransitionConfig {
    return { duration: OUT_MS, css: (step) => `opacity: ${step}; transform: translateY(${(1 - step) * 4}px) scale(${0.96 + 0.04 * step})` }
  }
</script>

<div class="toast-container" aria-live="polite">
  {#each toasts.items as toast (toast.id)}
    <div class="toast toast--{toast.kind}" role={toast.kind === 'error' ? 'alert' : 'status'} out:sinkOut>
      <span class="toast-message">{toast.message}</span>
      <button class="toast-dismiss" title={t('common.dismiss')} aria-label={t('common.dismiss')} onclick={() => toasts.dismiss(toast.id)}>
        <X size={14} />
      </button>
    </div>
  {/each}
</div>

<style>
  .toast-container {
    position: fixed;
    right: 1.5rem;
    bottom: 1.5rem;
    z-index: 99999;
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
    max-width: calc(100vw - 3rem);
    pointer-events: none;
  }
  .toast {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    min-width: 240px;
    max-width: 400px;
    padding: 0.6rem 0.75rem;
    border-radius: 8px;
    box-shadow: 0 4px 16px var(--shadow);
    font-size: 0.875rem;
    pointer-events: auto;
    animation: toast-in 0.2s var(--ease-out) both;
  }
  @keyframes toast-in {
    from {
      opacity: 0;
      transform: translateY(8px) scale(0.96);
    }
    to {
      opacity: 1;
      transform: translateY(0) scale(1);
    }
  }
  .toast--info {
    background: var(--bg-elevated);
    border: 1px solid var(--border);
    color: var(--text-primary);
  }
  .toast--success {
    background: var(--success-bg);
    border: 1px solid var(--success-border);
    color: var(--success-text);
  }
  .toast--error {
    background: var(--danger-bg);
    border: 1px solid var(--danger-border);
    color: var(--danger-text);
  }
  .toast-message {
    flex: 1;
    line-height: 1.4;
    overflow-wrap: anywhere;
  }
  .toast-dismiss {
    display: flex;
    flex-shrink: 0;
    padding: 0;
    background: none;
    border: none;
    color: inherit;
    opacity: 0.6;
    cursor: pointer;
    transition: opacity var(--duration-fast);
  }
  .toast-dismiss:hover {
    opacity: 1;
  }
</style>
