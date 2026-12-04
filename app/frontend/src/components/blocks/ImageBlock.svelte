<script lang="ts">
  import { tick } from 'svelte'
  import { asUrlValue, urlValue } from '../../lib/blocks/values'
  import { t } from '../../lib/i18n'
  import { layer } from '../../lib/layers'
  import Markdown from '../Markdown.svelte'
  import type { BlockEditorProps } from './types'

  // One image by its address, with a caption. With no image the form is
  // what shows; with one, pressing the image brings the form back. Enter
  // saves, Escape puts things back, and leaving the form of an image that
  // is being changed saves it.
  let { block, onchange }: BlockEditorProps = $props()

  const image = $derived(asUrlValue(block.value))
  let editing = $state(false)
  let focused = $state(false)
  let url = $state('')
  let caption = $state('')
  let form = $state<HTMLElement | null>(null)
  let urlField = $state<HTMLInputElement | null>(null)

  async function edit(): Promise<void> {
    url = image.url
    caption = image.caption ?? ''
    editing = true
    await tick()
    urlField?.focus()
    urlField?.select()
  }

  function close(): void {
    editing = false
    url = ''
    caption = ''
  }

  /** Saves what is in the form; false when there is no address to save. */
  function save(): boolean {
    const next = urlValue(url.trim(), caption.trim())
    if (!next.url) return false
    const changed = next.url !== image.url || next.caption !== image.caption
    close()
    if (changed) onchange({ value: next })
    return true
  }

  function onEnter(event: KeyboardEvent): boolean | void {
    save()
    if (event.ctrlKey || event.metaKey) return false // and on to the card, which closes
  }

  function onEscape(): void {
    close()
    if (document.activeElement instanceof HTMLElement && form?.contains(document.activeElement)) document.activeElement.blur()
  }

  function onFocusOut(event: FocusEvent): void {
    if (event.relatedTarget instanceof Node && form?.contains(event.relatedTarget)) return
    focused = false
    if (editing && !save()) close()
  }

  function onShownKeydown(event: KeyboardEvent): void {
    if (event.target !== event.currentTarget || (event.key !== 'Enter' && event.key !== ' ')) return
    event.preventDefault()
    void edit()
  }
</script>

{#if image.url && !editing}
  <div class="shown" role="button" tabindex="0" title={t('common.click_to_edit')} onclick={() => void edit()} onkeydown={onShownKeydown}>
    <img src={image.url} alt={image.caption || t('block.type.image')} loading="lazy" />
    {#if image.caption}<span class="caption"><Markdown text={image.caption} inline /></span>{/if}
  </div>
{:else}
  <div class="form" role="group" aria-label={t('block.image.form')} bind:this={form} onfocusin={() => (focused = true)} onfocusout={onFocusOut} use:layer={{ enabled: focused || editing, onEscape, onEnter }}>
    <input class="field" type="url" aria-label={t('block.image.address')} placeholder={t('block.image.placeholder')} bind:value={url} bind:this={urlField} />
    <input class="field" type="text" aria-label={t('block.image.caption')} placeholder={t('block.image.caption_placeholder')} bind:value={caption} />
    <button class="btn" disabled={!url.trim()} onclick={save}>{t('common.save')}</button>
  </div>
{/if}

<style>
  .shown {
    display: inline-flex;
    flex-direction: column;
    gap: var(--space-1);
    max-width: 100%;
    border-radius: var(--radius-sm);
    cursor: pointer;
  }
  .shown:focus-visible {
    outline: 1px solid var(--accent);
  }
  img {
    max-width: 100%;
    border-radius: var(--radius-sm);
  }
  .caption {
    color: var(--text-secondary);
    font-size: var(--text-sm);
  }
  .form {
    display: flex;
    flex-wrap: wrap;
    align-items: flex-start;
    gap: var(--space-2);
  }
  .field {
    flex: 1 1 200px;
    min-width: 0;
  }
</style>
