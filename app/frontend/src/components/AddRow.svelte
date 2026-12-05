<script lang="ts">
  import { autoGrow } from '../lib/actions'
  import { t } from '../lib/i18n'
  import { layer } from '../lib/layers'
  import { mentionable } from '../lib/mentions.svelte'

  // A field for adding one thing after another: Enter adds and leaves the
  // field ready for the next, Shift+Enter is a new line, Escape empties it.
  // Leaving the field keeps what was typed, uncommitted.
  interface Props {
    /** What is being added, for assistive tech. */
    label: string
    placeholder: string
    onadd: (text: string) => void
    /** One line only (an address); Enter still adds. */
    singleLine?: boolean
    /** What the button says, when "Add" is not the word. */
    action?: string
    /** Let "@" open the mention picker. */
    mention?: boolean
    /** The button's tooltip, where it has something to add (a key to press). */
    actionTitle?: string
  }
  let { label, placeholder, onadd, singleLine = false, action = t('common.add'), mention = false, actionTitle }: Props = $props()

  let draft = $state('')
  let focused = $state(false)
  let field = $state<HTMLTextAreaElement | HTMLInputElement | null>(null)

  function add(): void {
    const text = draft.trim()
    if (!text) return
    draft = ''
    onadd(text)
  }

  function onEnter(event: KeyboardEvent): boolean | void {
    const chord = event.ctrlKey || event.metaKey
    if (event.shiftKey && !singleLine && !chord) return false
    add()
    if (chord) return false // and on to the card, which closes
  }

  function onEscape(): void {
    draft = ''
    field?.blur()
  }
</script>

<div class="add-row" use:layer={{ enabled: focused, onEscape, onEnter }}>
  {#if singleLine}
    <input class="field" type="text" enterkeyhint="done" aria-label={label} {placeholder} bind:value={draft} bind:this={field} onfocus={() => (focused = true)} onblur={() => (focused = false)} use:mentionable={mention} />
  {:else}
    <textarea class="field" rows="1" aria-label={label} {placeholder} bind:value={draft} bind:this={field} onfocus={() => (focused = true)} onblur={() => (focused = false)} use:mentionable={mention} use:autoGrow={draft}></textarea>
  {/if}
  <button class="btn" title={actionTitle} disabled={!draft.trim()} onclick={add}>{action}</button>
</div>

<style>
  .add-row {
    display: flex;
    align-items: flex-start;
    gap: var(--space-2);
  }
  .field {
    min-width: 0;
    resize: none;
  }
</style>
