<script lang="ts">
  import { Paperclip, Trash2 } from 'lucide-svelte'
  import { t } from '../../lib/i18n'
  import type { AttachmentChoice } from '../../lib/slides/draft.svelte'
  import { joinMedia, parseAttachmentRef, splitMedia } from '../../lib/slides/deck'
  import AddRow from '../AddRow.svelte'

  // A slide's picture or video field. It holds a list (a gallery is one
  // address or attachment to a line), so it is edited as a list: each
  // item can be taken off, and more added by address or from the card's
  // attachments. A video field holds one, so adding replaces it.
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

  const items = $derived(splitMedia(value))
  const unused = $derived(choices.filter((choice) => !items.includes(choice.ref)))

  // Pasted text can name several: one to a line.
  const add = (text: string) => onchange(joinMedia(multiple ? [...items, ...splitMedia(text)] : splitMedia(text).slice(0, 1)))

  function attach(event: Event & { currentTarget: HTMLSelectElement }): void {
    const ref = event.currentTarget.value
    event.currentTarget.value = ''
    if (ref) add(ref)
  }
</script>

{#if items.length > 0}
  <ul>
    {#each items as item (item)}
      <li>
        {#if parseAttachmentRef(item)}<Paperclip size={12} />{/if}
        <span class="name">{nameOf(item)}</span>
        <button class="icon-btn small danger" title={t('slide.media.remove')} aria-label={t('slide.media.remove_named', { name: nameOf(item) })} onclick={() => onchange(joinMedia(items.filter((other) => other !== item)))}><Trash2 size={13} /></button>
      </li>
    {/each}
  </ul>
{/if}
<AddRow label={t('slide.media.address', { field: label })} placeholder={t(multiple ? 'slide.media.address_many' : 'slide.media.address_one')} action={multiple || items.length === 0 ? undefined : t('slide.media.replace')} onadd={add} singleLine={!multiple} />
<select class="field" aria-label={t('slide.media.attachment', { field: label })} disabled={unused.length === 0} title={unused.length === 0 ? t(multiple ? 'slide.media.no_images' : 'slide.media.no_videos') : undefined} onchange={attach}>
  <option value="">{unused.length === 0 ? t(multiple ? 'slide.media.no_images' : 'slide.media.no_videos') : t('slide.media.from_attachments')}</option>
  {#each unused as choice (choice.ref)}
    <option value={choice.ref}>{choice.name}</option>
  {/each}
</select>

<style>
  ul {
    display: grid;
    gap: 2px;
    margin: 0;
    padding: 0;
    list-style: none;
  }
  li {
    display: flex;
    align-items: center;
    gap: var(--space-1);
    padding-left: var(--space-2);
    background: var(--bg-subtle);
    border-radius: var(--radius-sm);
    font-size: var(--text-sm);
  }
  .name {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  select {
    margin-top: var(--space-1);
  }
</style>
