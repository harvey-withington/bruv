<script lang="ts">
  import { blockName } from '../../lib/blocks/kinds'
  import { asNumber, metaNumber, metaText } from '../../lib/blocks/values'
  import DraftField from '../DraftField.svelte'
  import type { BlockEditorProps } from './types'

  // A number, with the unit the block names after it. The limits are the
  // spinner's, not a rule: a number typed past them is kept as typed.
  let { block, onchange }: BlockEditorProps = $props()

  const number = $derived(asNumber(block.value))
  const suffix = $derived(metaText(block.meta, 'suffix'))

  function save(text: string): void {
    const next = asNumber(text)
    if (next !== number) onchange({ value: next })
  }
</script>

<div class="number">
  <DraftField value={String(number)} label={blockName(block)} type="number" min={metaNumber(block.meta, 'min')} max={metaNumber(block.meta, 'max')} oncommit={save} />
  {#if suffix}<span class="suffix">{suffix}</span>{/if}
</div>

<style>
  .number {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    max-width: 240px;
  }
  .suffix {
    color: var(--text-secondary);
    white-space: nowrap;
  }
</style>
