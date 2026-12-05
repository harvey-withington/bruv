<script lang="ts">
  import { Link2, X } from 'lucide-svelte'
  import type { Block } from '../../lib/api/contract.gen'
  import { blockName } from '../../lib/blocks/kinds'
  import { clickOutside } from '../../lib/actions'
  import { t } from '../../lib/i18n'
  import { layer } from '../../lib/layers'
  import { isMediaField, type SlideField } from '../../lib/slides/contentTypes'
  import type { AttachmentChoice } from '../../lib/slides/draft.svelte'
  import SlideMediaField from './SlideMediaField.svelte'

  // One field of a slide, as 1.0's: what is written on the slide itself,
  // or, when the slide shows a card, one of that card's blocks (picked
  // from the link button), so the slide says what the card says now.
  interface Props {
    field: SlideField
    value: string
    /** The slide shows a card, so its fields can be bound. */
    linked: boolean
    /** The blocks of that card this field can show. */
    blocks: readonly Block[]
    /** The id of the block the field is bound to. */
    binding: string | undefined
    /** What the bound block says now. */
    bound: string
    choices: readonly AttachmentChoice[]
    nameOf: (value: string) => string
    oninput: (value: string) => void
    onbind: (blockId: string) => void
    onunbind: () => void
  }
  let { field, value, linked, blocks, binding, bound, choices, nameOf, oninput, onbind, onunbind }: Props = $props()

  const id = $props.id()
  const label = $derived(t(`slide.field.${field.key}`))
  const boundBlock = $derived(blocks.find((block) => block.id === binding))
  const media = $derived(isMediaField(field.type))

  let picking = $state(false)

  function pick(blockId: string): void {
    picking = false
    onbind(blockId)
  }
</script>

<div class="slide-field" use:clickOutside={{ onOutside: () => (picking = false) }}>
  <div class="field-head">
    <label class="slide-label" for="{id}-value">{label}</label>
    {#if linked}
      {#if boundBlock}
        <button type="button" class="link-btn active" title={t('slide.bind.unbind')} onclick={onunbind}><Link2 size={11} /> {blockName(boundBlock)} <X size={10} /></button>
      {:else}
        <button type="button" class="link-btn" aria-expanded={picking} title={t('slide.bind.bind')} aria-label={t('slide.bind.bind')} onclick={() => (picking = !picking)}><Link2 size={11} /></button>
      {/if}
    {/if}
  </div>

  {#if boundBlock}
    <p id="{id}-value" class="bound-value">{bound || '—'}</p>
  {:else}
    {#if picking}
      <div class="slide-picker" use:layer={{ onEscape: () => (picking = false) }}>
        {#each blocks as block (block.id)}
          <button type="button" onclick={() => pick(block.id)}>{blockName(block)}</button>
        {:else}
          <span class="picker-empty">{t('slide.bind.none')}</span>
        {/each}
      </div>
    {/if}
    {#if media}
      <SlideMediaField {label} {value} multiple={field.type === 'image'} {choices} {nameOf} onchange={oninput} />
    {:else if field.type === 'longtext'}
      <textarea id="{id}-value" class="slide-input" rows="3" placeholder={label} {value} oninput={(event) => oninput(event.currentTarget.value)}></textarea>
    {:else}
      <input id="{id}-value" class="slide-input" type="text" autocomplete="off" placeholder={label} {value} oninput={(event) => oninput(event.currentTarget.value)} />
    {/if}
  {/if}
</div>

<style>
  .field-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: var(--space-2);
  }
  .link-btn {
    display: inline-flex;
    align-items: center;
    gap: 3px;
    max-width: 60%;
    padding: 2px 6px;
    overflow: hidden;
    background: var(--bg-base);
    border: 1px solid var(--border);
    border-radius: var(--radius-sm);
    color: var(--text-muted);
    font-size: 10px;
    text-overflow: ellipsis;
    white-space: nowrap;
    cursor: pointer;
  }
  .link-btn:hover {
    border-color: var(--border-muted);
    color: var(--text-primary);
  }
  .link-btn.active {
    border-color: var(--accent);
    color: var(--accent);
  }
  .bound-value {
    max-height: 5rem;
    margin: 0;
    padding: 6px 10px;
    overflow-y: auto;
    background: color-mix(in srgb, var(--accent) 8%, transparent);
    border: 1px dashed var(--accent);
    border-radius: var(--radius);
    color: var(--text-primary);
    font-size: 13px;
    overflow-wrap: anywhere;
    white-space: pre-wrap;
  }
  .picker-empty {
    padding: var(--space-1) 6px;
    color: var(--text-muted);
    font-size: 11px;
  }
</style>
