<script lang="ts">
  import { Link2, Unlink } from 'lucide-svelte'
  import type { Block } from '../../lib/api/contract.gen'
  import { blockName } from '../../lib/blocks/kinds'
  import { t } from '../../lib/i18n'
  import { isMediaField, type SlideField } from '../../lib/slides/contentTypes'
  import type { AttachmentChoice } from '../../lib/slides/draft.svelte'
  import SlideMediaField from './SlideMediaField.svelte'

  // One field of a slide: what is written on the slide itself, or, when
  // the slide shows a card, one of that card's blocks, so the slide says
  // what the card says now.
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

  function bind(event: Event & { currentTarget: HTMLSelectElement }): void {
    if (event.currentTarget.value) onbind(event.currentTarget.value)
    else onunbind()
  }
</script>

<div class="slide-field">
  <div class="head">
    <label class="form-label" for="{id}-value">{label}</label>
    <span class="bind" title={linked ? (blocks.length === 0 ? t('slide.bind.none') : t('slide.bind.hint')) : t('slide.bind.unlinked')}>
      {#if binding}<Link2 size={12} />{:else}<Unlink size={12} />{/if}
      <select aria-label={t('slide.bind.label', { field: label })} disabled={!linked || blocks.length === 0} value={boundBlock ? binding : ''} onchange={bind}>
        <option value="">{t('slide.bind.own')}</option>
        {#each blocks as block (block.id)}
          <option value={block.id}>{blockName(block)}</option>
        {/each}
      </select>
    </span>
  </div>

  {#if boundBlock}
    <p id="{id}-value" class="bound">{bound || t('slide.bind.empty')}</p>
  {:else if media}
    <SlideMediaField {label} {value} multiple={field.type === 'image'} {choices} {nameOf} onchange={oninput} />
  {:else if field.type === 'longtext'}
    <textarea id="{id}-value" class="field" rows="3" {value} oninput={(event) => oninput(event.currentTarget.value)}></textarea>
  {:else}
    <input id="{id}-value" class="field" type="text" autocomplete="off" {value} oninput={(event) => oninput(event.currentTarget.value)} />
  {/if}
</div>

<style>
  .slide-field {
    display: grid;
    gap: var(--space-1);
  }
  .head {
    display: flex;
    align-items: end;
    justify-content: space-between;
    gap: var(--space-2);
  }
  .bind {
    display: inline-flex;
    align-items: center;
    gap: var(--space-1);
    color: var(--text-muted);
    font-size: var(--text-sm);
  }
  .bind select {
    max-width: 12rem;
    background: var(--bg-base);
    border: 1px solid var(--border);
    border-radius: var(--radius-sm);
    color: var(--text-secondary);
    font-size: var(--text-sm);
  }
  .bound {
    margin: 0;
    padding: var(--space-1) var(--space-2);
    background: var(--bg-subtle);
    border: 1px dashed var(--border);
    border-radius: var(--radius-sm);
    color: var(--text-secondary);
    overflow-wrap: anywhere;
    white-space: pre-line;
  }
</style>
