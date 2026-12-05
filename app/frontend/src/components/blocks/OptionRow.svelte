<script lang="ts">
  import { Check, Pencil, Trash2 } from 'lucide-svelte'
  import { t } from '../../lib/i18n'
  import InlineEdit from '../InlineEdit.svelte'

  // One option in 1.0's options editor: its name (double-click or the
  // pencil to rename it in place), and the pencil and bin shown while the
  // row is hovered.
  interface Props {
    text: string
    /** A new name; the editor keeps the old one if it is blank or taken. */
    onrename: (text: string) => void
    onremove: () => void
  }
  let { text, onrename, onremove }: Props = $props()

  let renaming = $state(false)

  function rename(next: string): void {
    renaming = false
    onrename(next)
  }

  function onKeydown(event: KeyboardEvent): void {
    if (event.key !== 'Enter' && event.key !== ' ') return
    event.preventDefault()
    renaming = true
  }
</script>

{#if renaming}
  <span class="edit">
    <InlineEdit value={text} label={t('block.options.name')} oncommit={rename} oncancel={() => (renaming = false)} />
  </span>
  <!-- Pressing it takes focus from the field, which keeps the new name. -->
  <button class="item-btn" aria-label={t('common.done')}><Check size={14} /></button>
{:else}
  <button class="text" ondblclick={() => (renaming = true)} onkeydown={onKeydown}>{text}</button>
  <span class="actions">
    <button class="item-btn edit-btn" aria-label={t('block.options.rename')} onclick={() => (renaming = true)}><Pencil size={12} /></button>
    <button class="item-btn delete" aria-label={t('block.options.remove')} onclick={onremove}><Trash2 size={12} /></button>
  </span>
{/if}

<style>
  .text {
    flex: 1;
    min-width: 0;
    padding: 0;
    background: none;
    border: none;
    color: var(--text-primary);
    font-size: 0.9rem;
    text-align: left;
    cursor: default;
  }
  .edit {
    display: flex;
    flex: 1;
    min-width: 0;
  }
  .edit :global(.field) {
    min-height: 0;
    padding: 3px 8px;
    background: var(--bg-surface);
    font-size: 0.9rem;
  }
  .actions {
    display: flex;
    gap: 2px;
    opacity: 0;
    transition: opacity var(--duration-fast);
  }
  :global(li:hover) > .actions,
  .actions:focus-within {
    opacity: 1;
  }
  @media (pointer: coarse) {
    .actions {
      opacity: 1;
    }
  }
  .item-btn {
    display: flex;
    padding: 3px;
    background: none;
    border: none;
    border-radius: 3px;
    color: var(--text-muted);
    cursor: pointer;
  }
  .edit-btn:hover {
    color: var(--accent);
  }
  .delete:hover {
    color: var(--danger);
  }
</style>
