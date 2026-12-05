<script lang="ts">
  import { ArrowLeft, X } from 'lucide-svelte'
  import type { Snippet } from 'svelte'
  import { t } from '../../lib/i18n'
  import Dialog from '../Dialog.svelte'

  // 1.0's small workspace dialog (Attach Workspace, From template, the
  // Template Editor): an elevated box with a slim header ruled off from
  // the content (a back arrow when a step can go back, the title, close),
  // and 1.0's own buttons and fields inside. Focus trap, Escape, Enter and
  // moving by the header come from Dialog.
  interface Props {
    title: string
    onclose: () => void
    children: Snippet
    /** Shown before the title (From template's template icon). */
    icon?: typeof X
    /** A step that can go back shows 1.0's arrow before the title. */
    onback?: () => void
    backDisabled?: boolean
    onenter?: (event: KeyboardEvent) => void | boolean
    /** small: 1.0's 440-480px dialogs; medium: the 620px Template Editor; fit: as wide as the content says (New file, the file picker). */
    size?: 'small' | 'medium' | 'fit'
    /** A quiet word after the title: the project the file picker browses. */
    note?: string
  }
  let { title, onclose, children, icon: Icon, onback, backDisabled = false, onenter, size = 'small', note = '' }: Props = $props()
</script>

<Dialog {title} {onclose} {onenter} size={size === 'fit' ? 'picker' : size} bare>
  <div class="compact-dialog">
    <header>
      {#if onback}
        <button class="icon-btn" disabled={backDisabled} title={t('common.back')} aria-label={t('common.back')} onclick={onback}><ArrowLeft size={16} /></button>
      {/if}
      <h3>{#if Icon}<Icon size={15} />{/if}{title}</h3>
      {#if note}<span class="note">{note}</span>{/if}
      <button class="icon-btn" title={t('common.close')} aria-label={t('common.close')} onclick={onclose}><X size={16} /></button>
    </header>
    <div class="content">{@render children()}</div>
  </div>
</Dialog>

<style>
  .compact-dialog {
    display: flex;
    flex-direction: column;
    min-height: 0;
    max-height: 80vh;
    background: var(--bg-elevated);
    border-radius: 9px;
    overflow: hidden;
  }
  header {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    padding: 0.65rem 0.85rem;
    border-bottom: 1px solid var(--border-muted);
  }
  h3 {
    display: flex;
    flex: 1;
    align-items: center;
    gap: 0.4rem;
    margin: 0;
    color: var(--text-primary);
    font-size: 0.9rem;
    font-weight: 600;
  }
  .note {
    color: var(--text-faint);
    font-size: 0.72rem;
  }
  .content {
    display: flex;
    flex-direction: column;
    min-height: 0;
    overflow: auto;
  }

  /* 1.0's buttons, icon buttons, fields and labels, for everything inside. */
  .compact-dialog :global(.btn) {
    display: inline-flex;
    align-items: center;
    gap: 0.3rem;
    min-height: 0;
    padding: 0.35rem 0.75rem;
    background: var(--bg-base);
    border: 1px solid var(--border);
    border-radius: 6px;
    color: var(--text-secondary);
    font-family: inherit;
    font-size: 0.78rem;
    font-weight: normal;
  }
  .compact-dialog :global(.btn:hover:not(:disabled)) {
    background: var(--bg-subtle-hover);
    color: var(--text-primary);
  }
  .compact-dialog :global(.btn:disabled) {
    opacity: 0.6;
  }
  .compact-dialog :global(.btn.primary) {
    background: var(--accent);
    border-color: var(--accent);
    color: var(--on-color);
  }
  .compact-dialog :global(.btn.primary:hover:not(:disabled)) {
    opacity: 1;
    filter: brightness(1.08);
    background: var(--accent);
    color: var(--on-color);
  }
  .compact-dialog :global(.btn.subtle) {
    background: none;
    border-color: transparent;
    color: var(--text-muted);
  }
  .compact-dialog :global(.icon-btn) {
    display: flex;
    width: auto;
    height: auto;
    padding: 0.3rem;
    border-radius: 6px;
  }
  .compact-dialog :global(.icon-btn:hover:not(:disabled)) {
    background: var(--bg-subtle-hover);
  }
  .compact-dialog :global(.icon-btn.danger:hover:not(:disabled)) {
    color: var(--danger);
  }
  .compact-dialog :global(label) {
    display: flex;
    flex-direction: column;
    gap: 0.25rem;
    color: var(--text-muted);
    font-size: 0.78rem;
  }
  .compact-dialog :global(.field) {
    min-height: 0;
    padding: 0.4rem 0.55rem;
    background: var(--bg-base);
    border-radius: 6px;
    font-size: 0.82rem;
  }
  .compact-dialog :global(footer) {
    display: flex;
    justify-content: flex-end;
    gap: 0.5rem;
    padding-top: 0.25rem;
  }
  .compact-dialog :global(.muted) {
    margin: 0;
    padding: 0.5rem;
    color: var(--text-faint);
    font-size: 0.8rem;
  }
</style>
