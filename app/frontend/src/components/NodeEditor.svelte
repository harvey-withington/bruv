<script lang="ts">
  import { Check } from 'lucide-svelte'
  import { untrack } from 'svelte'
  import { focusOnMount } from '../lib/actions'
  import { t } from '../lib/i18n'
  import { layer } from '../lib/layers'
  import { viewport } from '../lib/viewport.svelte'

  // Naming something in place, with a line or two about it: the name and
  // the description are one edit. Enter in either commits both (Shift+Enter
  // is a newline in the description), Escape cancels, and leaving the pair
  // commits. On a phone the description's Enter is a newline and Done commits.
  export interface NodeChange {
    name?: string
    description?: string
  }
  interface Props {
    name: string
    description: string
    /** Called with what changed, which may be nothing. */
    oncommit: (change: NodeChange) => void
    /** Called on Escape, and when the name was emptied. */
    oncancel: () => void
  }
  let { name, description, oncommit, oncancel }: Props = $props()

  const initial = untrack(() => ({ name: name.trim(), description: description.trim() }))
  let nameText = $state(initial.name)
  let descriptionText = $state(initial.description)
  let ended = false
  const touch = $derived(viewport.layout === 'phone')

  function end(commit: boolean): void {
    if (ended) return
    ended = true
    const next = { name: nameText.trim(), description: descriptionText.trim() }
    if (!commit || !next.name) return oncancel()
    const change: NodeChange = {}
    if (next.name !== initial.name) change.name = next.name
    if (next.description !== initial.description) change.description = next.description
    oncommit(change)
  }

  function onEnter(event: KeyboardEvent): boolean | void {
    const inDescription = event.target instanceof HTMLTextAreaElement
    const chord = event.ctrlKey || event.metaKey
    if (inDescription && !chord && (event.shiftKey || touch)) return false
    end(true)
  }

  // Moving between the two fields is not leaving.
  function onfocusout(event: FocusEvent & { currentTarget: HTMLElement }): void {
    if (event.relatedTarget instanceof Node && event.currentTarget.contains(event.relatedTarget)) return
    end(true)
  }
</script>

<div class="node-editor" use:layer={{ onEscape: () => end(false), onEnter }} {onfocusout}>
  <input class="field" type="text" enterkeyhint="done" aria-label={t('tree.name')} bind:value={nameText} use:focusOnMount={true} />
  <div class="about">
    <textarea class="field" rows="2" aria-label={t('tree.description')} placeholder={t('tree.description_placeholder')} bind:value={descriptionText}></textarea>
    {#if touch}
      <!-- pointerdown, so the commit happens before the field's blur. -->
      <button class="icon-btn" title={t('common.done')} aria-label={t('common.done')} onpointerdown={() => end(true)}><Check size={16} /></button>
    {/if}
  </div>
</div>

<style>
  .node-editor {
    display: grid;
    flex: 1;
    gap: var(--space-1);
    min-width: 0;
    padding: var(--space-1) 0;
  }
  .about {
    display: flex;
    align-items: flex-start;
    gap: var(--space-1);
  }
  .field {
    min-width: 0;
    border-color: var(--accent);
  }
</style>
