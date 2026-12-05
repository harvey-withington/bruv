<script lang="ts">
  import { Paperclip, Plus, X } from 'lucide-svelte'
  import { untrack } from 'svelte'
  import { clickOutside } from '../../lib/actions'
  import { t } from '../../lib/i18n'
  import { layer } from '../../lib/layers'
  import type { AttachmentChoice } from '../../lib/slides/draft.svelte'
  import { joinMedia, parseAttachmentRef, splitMedia } from '../../lib/slides/deck'

  // A slide's picture or video field, as 1.0's: a row per address or
  // attachment (a gallery is one to a line), each taken off on its own.
  // Pictures can be many, so Add URL gives another row; a video holds
  // one, so picking an attachment replaces it.
  interface Props {
    /** The field's name, for the controls here. */
    label: string
    value: string
    /** True for pictures, which can be many. */
    multiple: boolean
    /** The attachments that suit the field. */
    choices: readonly AttachmentChoice[]
    /** A media value's name for a person. */
    nameOf: (value: string) => string
    onchange: (value: string) => void
  }
  let { label, value, multiple, choices, nameOf, onchange }: Props = $props()

  interface Row {
    id: string
    text: string
  }
  let made = 0
  const newRow = (text = ''): Row => ({ id: `m-${made++}`, text })
  const seed = (from: string): Row[] => {
    const items = splitMedia(from)
    return items.length > 0 ? items.map((item) => newRow(item)) : [newRow()]
  }

  // Rows of their own, so a row being typed in may be blank without
  // vanishing; the value is joined from them on every change, and they
  // are made again only when the value changes from outside.
  let rows = $state<Row[]>(untrack(() => seed(value)))
  let emitted = untrack(() => value)
  let picking = $state(false)

  $effect(() => {
    const next = value
    if (next === emitted) return
    emitted = next
    untrack(() => (rows = seed(next)))
  })

  const canAdd = $derived(multiple || rows.every((row) => !row.text.trim()))

  function emit(): void {
    emitted = joinMedia(rows.map((row) => row.text))
    onchange(emitted)
  }

  function setRow(id: string, text: string): void {
    rows = rows.map((row) => (row.id === id ? { ...row, text } : row))
    emit()
  }

  function removeRow(id: string): void {
    const rest = rows.filter((row) => row.id !== id)
    rows = rest.length > 0 ? rest : [newRow()]
    emit()
  }

  // Several lines pasted (a copied gallery) become a row each.
  function paste(event: ClipboardEvent, id: string): void {
    const items = splitMedia(event.clipboardData?.getData('text') ?? '')
    if (items.length < 2) return
    event.preventDefault()
    const at = rows.findIndex((row) => row.id === id)
    const kept = rows[at]?.text.trim() ? [rows[at]!] : []
    const added = (multiple ? items : items.slice(0, 1)).map((item) => newRow(item))
    rows = [...rows.slice(0, at), ...kept, ...added, ...rows.slice(at + 1)]
    emit()
  }

  function pick(ref: string): void {
    picking = false
    if (!multiple) rows = [newRow(ref)]
    else {
      const filled = rows.filter((row) => row.text.trim())
      if (filled.some((row) => row.text.trim() === ref)) return
      rows = [...filled, newRow(ref)]
    }
    emit()
  }
</script>

<div class="media-list" use:clickOutside={{ onOutside: () => (picking = false) }}>
  {#each rows as row (row.id)}
    {#if parseAttachmentRef(row.text.trim())}
      <div class="attach-chip">
        <Paperclip size={12} />
        <span class="attach-name">{nameOf(row.text.trim())}</span>
        <button type="button" class="chip-x" title={t('slide.media.remove')} aria-label={t('slide.media.remove_named', { name: nameOf(row.text.trim()) })} onclick={() => removeRow(row.id)}><X size={12} /></button>
      </div>
    {:else}
      <div class="media-row">
        <input class="slide-input mono" aria-label={t('slide.media.address', { field: label })} placeholder={t('slide.media.placeholder')} value={row.text} oninput={(event) => setRow(row.id, event.currentTarget.value)} onpaste={(event) => paste(event, row.id)} />
        {#if rows.length > 1 || row.text}
          <button type="button" class="chip-x" title={t('slide.media.remove')} aria-label={t('slide.media.remove_named', { name: row.text })} onclick={() => removeRow(row.id)}><X size={12} /></button>
        {/if}
      </div>
    {/if}
  {/each}

  <div class="media-actions">
    {#if multiple && canAdd}
      <button type="button" class="attach-toggle" onclick={() => (rows = [...rows, newRow()])}><Plus size={11} /> {t('slide.media.add_url')}</button>
    {/if}
    {#if choices.length > 0}
      <button type="button" class="attach-toggle" aria-expanded={picking} onclick={() => (picking = !picking)}><Paperclip size={11} /> {t('slide.media.pick')}</button>
    {:else}
      <span class="slide-hint">{t('slide.media.hint')}</span>
    {/if}
  </div>
  {#if picking}
    <div class="slide-picker" use:layer={{ onEscape: () => (picking = false) }}>
      {#each choices as choice (choice.ref)}
        <button type="button" onclick={() => pick(choice.ref)}>{choice.linked ? t('slide.media.from_linked', { name: choice.name }) : choice.name}</button>
      {/each}
    </div>
  {/if}
</div>

<style>
  .media-list {
    display: flex;
    flex-direction: column;
    gap: var(--space-1);
  }
  .media-row {
    display: flex;
    align-items: center;
    gap: 6px;
  }
  .mono {
    font-family: var(--font-mono);
    font-size: var(--text-sm);
  }
  .media-actions {
    display: flex;
    align-items: center;
    gap: 10px;
  }
  .attach-chip {
    display: flex;
    align-items: center;
    gap: 6px;
    padding: 5px var(--space-2);
    background: var(--bg-base);
    border: 1px solid var(--border);
    border-radius: var(--radius);
  }
  .attach-name {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    font-size: 13px;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .attach-toggle {
    display: inline-flex;
    align-items: center;
    gap: var(--space-1);
    padding: 2px 0;
    background: none;
    border: none;
    color: var(--text-muted);
    font-size: 11px;
    cursor: pointer;
  }
  .attach-toggle:hover,
  .attach-toggle:focus-visible {
    color: var(--text-primary);
  }
  .chip-x {
    display: flex;
    padding: 0;
    background: none;
    border: none;
    color: var(--text-muted);
    cursor: pointer;
  }
  .chip-x:hover,
  .chip-x:focus-visible {
    color: var(--danger);
  }
</style>
