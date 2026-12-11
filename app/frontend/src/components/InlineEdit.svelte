<script lang="ts">
  import { untrack } from 'svelte'
  import { autoGrow, focusOnMount } from '../lib/actions'
  import { layer } from '../lib/layers'
  import { mentionable, mentions } from '../lib/mentions.svelte'
  import { viewport } from '../lib/viewport.svelte'
  import DoneButton from './DoneButton.svelte'

  // An edit in place, following the keyboard contract:
  //   Enter commits (Shift+Enter is a newline in a multiline edit)
  //   Ctrl+Enter commits and passes the key on, so the card around it closes
  //   Escape cancels, and goes no further
  //   leaving the field commits
  // On a phone a multiline edit's Enter is a newline; Done (or tapping
  // away) commits.
  // The field wraps and grows with its text (to a limit, then scrolls), so
  // all of a long name or item is in sight while it is edited; a one-line
  // edit wraps too, but never takes a line break.
  interface Props {
    value: string
    /** What the field is, for assistive tech (it has no visible label). */
    label: string
    /** Called with the trimmed text. Not called when nothing changed. */
    oncommit: (value: string) => void
    /** Called when the edit ends without a change: Escape (`escaped`), or nothing was changed. */
    oncancel: (escaped: boolean) => void
    multiline?: boolean
    placeholder?: string
    /** Start with the text selected (a name the user will likely replace). */
    selectAll?: boolean
    /** How tall a multiline edit starts. */
    rows?: number
    /** Keep the text as typed instead of trimming it (prose, where a trailing newline can matter). */
    raw?: boolean
    /** Let "@" open the mention picker: prose, not names. */
    mention?: boolean
  }
  let { value, label, oncommit, oncancel, multiline = false, placeholder = '', selectAll = true, rows = 2, raw = false, mention = false }: Props = $props()

  // The edit starts from the value it was opened with; a change to the
  // prop mid-edit must not overwrite what is being typed.
  const initial = untrack(() => value)
  let text = $state(initial)
  let ended = false
  // A press on Done is under way: the field losing focus to it is not the
  // end of the edit; Done's click is.
  let pressingDone = false
  const touchMultiline = $derived(multiline && viewport.layout === 'phone')

  function end(commit: boolean): void {
    if (ended) return
    ended = true
    const next = raw ? text : text.trim()
    if (commit && next !== (raw ? initial : initial.trim())) oncommit(next)
    else oncancel(!commit)
  }

  // Focus going to the mention picker is not the end of the edit.
  function onBlur(event: FocusEvent): void {
    if (!pressingDone && !mentions.holds(event.currentTarget)) end(true)
  }

  // A one-line edit takes no line break, typed or pasted.
  function onInput(): void {
    if (!multiline && /[\r\n]/.test(text)) text = text.replace(/\s*[\r\n]+\s*/g, ' ')
  }

  function onEnter(event: KeyboardEvent): boolean | void {
    if (event.shiftKey && multiline) return false
    const chord = event.ctrlKey || event.metaKey
    if (touchMultiline && !chord) return false
    end(true)
    if (chord) return false
  }
</script>

<span class="inline-edit" class:multiline use:layer={{ onEscape: () => end(false), onEnter }}>
  <textarea
    class="field"
    rows={multiline ? rows : 1}
    enterkeyhint={touchMultiline ? 'enter' : 'done'}
    aria-label={label}
    {placeholder}
    bind:value={text}
    oninput={onInput}
    onblur={onBlur}
    use:autoGrow={text}
    use:focusOnMount={selectAll}
    use:mentionable={mention}
  ></textarea>
  {#if touchMultiline}
    <DoneButton ondone={() => end(true)} onpress={(pressing) => (pressingDone = pressing)} />
  {/if}
</span>

<style>
  .inline-edit {
    display: flex;
    flex: 1;
    gap: var(--space-1);
    min-width: 0;
  }
  .inline-edit.multiline {
    align-items: flex-start;
  }
  .field {
    min-width: 0;
    border-color: var(--accent);
    resize: none;
    overflow-wrap: anywhere;
  }
</style>
