<script lang="ts">
  import { t } from '../lib/i18n'
  import InlineEdit from './InlineEdit.svelte'
  import Markdown from './Markdown.svelte'

  // One item of a list, shown as inline Markdown and edited in place.
  // Saving it empty changes nothing: removing an item is its own button.
  interface Props {
    text: string
    /** What the item is, for assistive tech. */
    label: string
    /** Strike it through: a checklist item that is done. */
    struck?: boolean
    onsave: (text: string) => void
  }
  let { text, label, struck = false, onsave }: Props = $props()

  let editing = $state(false)

  function onKeydown(event: KeyboardEvent): void {
    if (event.target !== event.currentTarget || (event.key !== 'Enter' && event.key !== ' ')) return
    event.preventDefault()
    editing = true
  }

  function commit(next: string): void {
    editing = false
    if (next) onsave(next)
  }
</script>

{#if editing}
  <span class="item-edit">
    <InlineEdit value={text} {label} multiline mention rows={1} oncommit={commit} oncancel={() => (editing = false)} />
  </span>
{:else}
  <span class="item-text" class:struck role="button" tabindex="0" title={t('common.click_to_edit')} onclick={() => (editing = true)} onkeydown={onKeydown}>
    <Markdown {text} inline />
  </span>
{/if}

<style>
  /* 1.0's EditableText as a checklist or list item (.editable-display.cl-text). */
  .item-text {
    flex: 1;
    min-width: 0;
    padding: 1px 3px;
    border-radius: 3px;
    color: var(--text-body);
    font-size: 0.85rem;
    line-height: 1.4;
    white-space: pre-wrap;
    overflow-wrap: anywhere;
    cursor: text;
  }
  .item-text:hover,
  .item-text:focus-visible {
    background: var(--bg-elevated);
    outline: none;
  }
  .struck {
    color: var(--text-faint);
    text-decoration: line-through;
  }
  /* 1.0's .inline-edit-input. */
  .item-edit {
    display: flex;
    flex: 1;
    min-width: 0;
    font-size: 0.85rem;
  }
  .item-edit :global(.field) {
    min-height: 0;
    padding: 1px 4px;
    background: var(--bg-elevated);
    border-radius: 3px;
    font-size: inherit;
    line-height: 1.4;
    resize: none;
  }
</style>
