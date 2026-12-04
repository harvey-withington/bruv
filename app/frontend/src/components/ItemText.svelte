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
  <InlineEdit value={text} {label} multiline mention rows={1} oncommit={commit} oncancel={() => (editing = false)} />
{:else}
  <span class="item-text" class:struck role="button" tabindex="0" title={t('common.click_to_edit')} onclick={() => (editing = true)} onkeydown={onKeydown}>
    <Markdown {text} inline />
  </span>
{/if}

<style>
  .item-text {
    flex: 1;
    min-width: 0;
    padding: var(--space-1);
    border-radius: var(--radius-sm);
    white-space: pre-wrap;
    cursor: text;
  }
  .item-text:hover,
  .item-text:focus-visible {
    background: var(--bg-hover);
    outline: none;
  }
  .struck {
    color: var(--text-faint);
    text-decoration: line-through;
  }
</style>
