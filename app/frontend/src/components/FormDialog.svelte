<script lang="ts">
  import { X } from 'lucide-svelte'
  import type { Snippet } from 'svelte'
  import { t } from '../lib/i18n'
  import Dialog from './Dialog.svelte'

  // 1.0's app dialogs (Settings, User Profile, MCP Servers): a header with
  // the title, whatever the dialog adds beside it (Settings' search, MCP's
  // add button) and the X; the body; and, for a dialog that saves, Cancel and Save. Focus trap,
  // Escape and moving by the header come from Dialog.
  interface Props {
    title: string
    onclose: () => void
    children: Snippet
    /** Beside the title, before the X. */
    actions?: Snippet
    /** Down the left of the body, or above it on a phone (Settings' tabs). The dialog is then one size, whatever is in it. */
    tabs?: Snippet
    /** Above the body, and still there when it scrolls. */
    toolbar?: Snippet
    /** Footer with Cancel (onclose) and Save; no footer when absent. */
    onsave?: () => void
    saveDisabled?: boolean
    onenter?: (event: KeyboardEvent) => void | boolean
    size?: 'small' | 'medium'
    /** 1.0's MCP Servers had a slimmer header. */
    compact?: boolean
    /** Classes for the body: `settings-form` for 1.0's settings fields. */
    bodyClass?: string
    bodyRole?: 'tabpanel'
    bodyLabel?: string
  }
  let { title, onclose, children, actions, tabs, toolbar, onsave, saveDisabled = false, onenter, size = 'medium', compact = false, bodyClass = '', bodyRole, bodyLabel }: Props = $props()
</script>

<Dialog {title} {onclose} {onenter} size={tabs ? 'tabbed' : size} bare>
  <header class="dialog-header" class:compact class:tabbed={tabs}>
    <h2>{title}</h2>
    {@render actions?.()}
    <button class="close-btn" title={t('common.close')} aria-label={t('common.close')} onclick={onclose}><X size={18} /></button>
  </header>
  <div class="main" class:tabbed={tabs}>
    {@render tabs?.()}
    <div class="content">
      {@render toolbar?.()}
      <div class="dialog-body {bodyClass}" class:compact role={bodyRole} aria-label={bodyLabel}>
        {@render children()}
      </div>
    </div>
  </div>
  {#if onsave}
    <footer class="dialog-footer">
      <button class="action ghost" onclick={onclose}>{t('common.cancel')}</button>
      <button class="action primary" disabled={saveDisabled} onclick={onsave}>{t('common.save')}</button>
    </footer>
  {/if}
</Dialog>

<style>
  .dialog-header {
    display: flex;
    align-items: center;
    gap: 0.75rem;
    padding: 1rem 1.25rem;
    border-bottom: 1px solid var(--border-muted);
    flex-shrink: 0;
  }
  .dialog-header.compact {
    gap: 4px;
    padding: 0.9rem 1.1rem;
  }
  .dialog-header.tabbed {
    padding-bottom: 0.75rem;
    border-bottom: none;
  }
  h2 {
    flex: 1;
    margin: 0;
    font-size: 1.1rem;
    font-weight: 600;
    color: var(--text-primary);
    white-space: nowrap;
  }
  .compact h2 {
    font-size: 0.95rem;
  }
  /* Settings' search takes the room between the title and the X. */
  .dialog-header:has(:global(.search-box)) h2 {
    flex: none;
  }
  .close-btn {
    display: flex;
    flex-shrink: 0;
    align-items: center;
    padding: 0.25rem;
    background: none;
    border: none;
    border-radius: 4px;
    color: var(--text-muted);
    cursor: pointer;
  }
  .close-btn:hover {
    color: var(--text-primary);
  }

  .main,
  .content {
    display: flex;
    flex: 1;
    flex-direction: column;
    min-width: 0;
    min-height: 0;
  }
  .main.tabbed {
    flex-direction: row;
    gap: 1.25rem;
    padding: 0 0.5rem 0 1.25rem;
  }
  .dialog-body {
    display: flex;
    flex: 1;
    flex-direction: column;
    gap: 0.85rem;
    min-height: 0;
    padding: 1.25rem;
    overflow-y: auto;
    color: var(--text-body);
  }
  .tabbed .dialog-body {
    padding: 0 0.75rem 1.25rem 0;
    scrollbar-gutter: stable;
  }
  .dialog-body.compact {
    gap: 14px;
    padding: 1rem 1.1rem;
  }

  .dialog-footer {
    display: flex;
    flex-shrink: 0;
    align-items: center;
    justify-content: flex-end;
    gap: 0.5rem;
    padding: 0.75rem 1.25rem;
    border-top: 1px solid var(--border-muted);
  }
  .action {
    display: flex;
    align-items: center;
    gap: 0.35rem;
    padding: 0.45rem 1rem;
    border: none;
    border-radius: 6px;
    font-size: 0.85rem;
    font-weight: 500;
    cursor: pointer;
  }
  .primary {
    background: var(--accent);
    color: var(--on-color);
  }
  .primary:hover:not(:disabled) {
    background: var(--accent-hover);
  }
  .primary:disabled {
    opacity: 0.55;
    cursor: default;
  }
  .ghost {
    background: transparent;
    color: var(--text-secondary);
  }
  .ghost:hover {
    color: var(--text-primary);
  }
  @media (max-width: 640px) {
    .dialog-header.tabbed {
      padding-bottom: 0.5rem;
    }
    .main.tabbed {
      flex-direction: column;
      gap: 0.5rem;
      padding: 0;
    }
    .tabbed .content {
      padding: 0 0.5rem 0 1rem;
    }
  }
</style>
