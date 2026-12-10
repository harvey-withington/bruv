<script lang="ts">
  import { tick } from 'svelte'
  import { asUrlValue, urlValue } from '../../lib/blocks/values'
  import { t } from '../../lib/i18n'
  import { layer } from '../../lib/layers'
  import { mentionable } from '../../lib/mentions.svelte'
  import { parseAttachmentRef } from '../../lib/transfer/attachmentRefs'
  import Markdown from '../Markdown.svelte'
  import MediaUpload from './MediaUpload.svelte'
  import type { BlockEditorProps, BlockHost, UploadedFile } from './types'

  // 1.0's image block: one image, uploaded or by its address, with a
  // caption. An upload becomes one of the card's attachments. With no
  // image the form is what shows; with one, pressing the image brings the
  // form back. Enter saves, Escape puts things back, and leaving the form
  // of an image that is being changed saves it. An address that names one
  // of a card's attachments (`attachment:<card>/<id>`, or a bare `att-` id
  // of this card's) is fetched for showing, as 1.0 did.
  interface Props extends BlockEditorProps {
    /** The card the block is on. Left out in a template. */
    host?: BlockHost
  }
  let { block, onchange, host }: Props = $props()

  const image = $derived(asUrlValue(block.value))
  const src = $derived(shownAt(image.url))

  function shownAt(url: string): string | undefined {
    if (!host) return url
    const ref = url.startsWith('att-') ? `attachment:${host.cardId}/${url}` : url
    return parseAttachmentRef(ref) ? host.vault.stage.mediaUrl(ref) : url
  }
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

  /** An uploaded image takes the address's place, with the caption typed so far. */
  function uploaded([upload]: UploadedFile[]): void {
    if (!upload) return
    const next = urlValue(upload.ref, (caption || image.caption || '').trim())
    close()
    onchange({ value: next })
  }

  function onFocusOut(event: FocusEvent): void {
    if (event.relatedTarget instanceof Node && form?.contains(event.relatedTarget)) return
    // Focus leaving the window (the file picker opening) is not leaving the form.
    if (event.relatedTarget === null && !document.hasFocus()) return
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
    <img {src} alt={image.caption || t('block.type.image')} loading="lazy" />
    {#if image.caption}<p class="caption"><Markdown text={image.caption} inline /></p>{/if}
  </div>
{:else}
  <div class="form" role="group" aria-label={t('block.image.form')} bind:this={form} onfocusin={() => (focused = true)} onfocusout={onFocusOut} use:layer={{ enabled: focused || editing, onEscape, onEnter }}>
    <MediaUpload {host} accept="image/*" hint={t('block.image.upload')} onuploaded={uploaded} />
    <input type="url" aria-label={t('block.image.address')} placeholder={t('block.image.placeholder')} bind:value={url} bind:this={urlField} />
    <input type="text" aria-label={t('block.image.caption')} placeholder={t('block.image.caption_placeholder')} bind:value={caption} use:mentionable />
    <button class="save" onclick={save}>{t('common.save')}</button>
  </div>
{/if}

<style>
  .shown {
    cursor: pointer;
  }
  .shown:focus-visible {
    outline: 1px solid var(--accent);
  }
  img {
    display: block;
    max-width: 100%;
    max-height: 300px;
    border-radius: 6px;
    object-fit: contain;
  }
  .caption {
    margin: 4px 0 0;
    color: var(--text-muted);
    font-size: 0.8em;
    font-style: italic;
  }
  .form {
    display: flex;
    flex-direction: column;
    gap: 6px;
  }
  input {
    padding: 6px 10px;
    background: var(--bg-surface);
    border: 1px solid var(--border);
    border-radius: 6px;
    color: var(--text-primary);
    font-size: 0.9em;
  }
  input:focus {
    border-color: var(--accent);
    outline: none;
  }
  .save {
    align-self: flex-end;
    padding: 4px 12px;
    background: var(--accent);
    border: none;
    border-radius: 4px;
    color: var(--on-color);
    font-size: 0.85em;
    cursor: pointer;
  }
</style>
