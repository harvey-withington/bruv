<script lang="ts">
  import { Check } from 'lucide-svelte'
  import { untrack } from 'svelte'
  import { focusOnMount } from '../lib/actions'
  import { t } from '../lib/i18n'
  import { layer } from '../lib/layers'
  import { mentionable, mentions } from '../lib/mentions.svelte'
  import { viewport } from '../lib/viewport.svelte'

  // An edit in place, following the keyboard contract:
  //   Enter commits (Shift+Enter is a newline in a multiline edit)
  //   Ctrl+Enter commits and passes the key on, so the card around it closes
  //   Escape cancels, and goes no further
  //   leaving the field commits
  // On a phone a multiline edit's Enter is a newline; Done (or tapping
  // away) commits.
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
    if (!mentions.holds(event.currentTarget)) end(true)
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
  {#if multiline}
    <textarea class="field" {rows} aria-label={label} {placeholder} bind:value={text} onblur={onBlur} use:focusOnMount={selectAll} use:mentionable={mention}></textarea>
    {#if touchMultiline}
      <!-- pointerdown, so the commit happens before the field's blur. -->
      <button class="icon-btn" title={t('common.done')} aria-label={t('common.done')} onpointerdown={() => end(true)}><Check size={16} /></button>
    {/if}
  {:else}
    <input class="field" type="text" enterkeyhint="done" aria-label={label} {placeholder} bind:value={text} onblur={onBlur} use:focusOnMount={selectAll} use:mentionable={mention} />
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
  }
</style>
