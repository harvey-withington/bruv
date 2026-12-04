<script lang="ts">
  import { untrack } from 'svelte'
  import { layer } from '../lib/layers'
  import { viewport } from '../lib/viewport.svelte'

  // A field that is always there to type in (a caption, a number, a
  // survey prompt), where InlineEdit is one that appears for an edit. It
  // follows the same keyboard contract:
  //   Enter commits (Shift+Enter is a newline in a multiline field)
  //   Ctrl+Enter commits and passes the key on, so the card around it closes
  //   Escape puts back what was there, and goes no further
  //   leaving the field commits
  // While it is not being typed in, it shows whatever `value` becomes.
  interface Props {
    value: string
    /** What the field is, for assistive tech (it has no visible label). */
    label: string
    /** Called with the trimmed text, only when it has changed. */
    oncommit: (text: string) => void
    placeholder?: string
    multiline?: boolean
    /** How tall a multiline field is. */
    rows?: number
    type?: 'text' | 'url' | 'number'
    min?: number
    max?: number
  }
  let { value, label, oncommit, placeholder = '', multiline = false, rows = 2, type = 'text', min, max }: Props = $props()

  let draft = $state(untrack(() => value))
  let focused = $state(false)
  let field = $state<HTMLInputElement | HTMLTextAreaElement | null>(null)
  // What was last committed, so Enter and then leaving saves once.
  let settled = untrack(() => value.trim())

  $effect(() => {
    settled = value.trim()
    if (!untrack(() => focused)) draft = value
  })

  function commit(): void {
    const next = draft.trim()
    if (next === settled) return
    settled = next
    oncommit(next)
  }

  function onBlur(): void {
    focused = false
    commit()
    // Out of the field, it shows what is stored (a number put right, say).
    draft = value
    settled = value.trim()
  }

  function onEnter(event: KeyboardEvent): boolean | void {
    const chord = event.ctrlKey || event.metaKey
    if (multiline && !chord && (event.shiftKey || viewport.layout === 'phone')) return false
    commit()
    if (chord) return false // and on to the card, which closes
  }

  function onEscape(): void {
    draft = value
    field?.blur()
  }

  const onInput = (event: Event & { currentTarget: HTMLInputElement | HTMLTextAreaElement }) => (draft = event.currentTarget.value)
</script>

{#if multiline}
  <textarea class="field" {rows} aria-label={label} {placeholder} value={draft} bind:this={field} oninput={onInput} onfocus={() => (focused = true)} onblur={onBlur} use:layer={{ enabled: focused, onEscape, onEnter }}></textarea>
{:else}
  <input class="field" {type} {min} {max} enterkeyhint="done" aria-label={label} {placeholder} value={draft} bind:this={field} oninput={onInput} onfocus={() => (focused = true)} onblur={onBlur} use:layer={{ enabled: focused, onEscape, onEnter }} />
{/if}

<style>
  .field {
    min-width: 0;
  }
</style>
