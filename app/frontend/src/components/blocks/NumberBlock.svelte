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
  /* 1.0's number block. */
  .number {
    display: flex;
    align-items: center;
    gap: 6px;
  }
  .number :global(.field) {
    width: 120px;
    min-height: 0;
    padding: 6px 10px;
    background: var(--bg-surface);
    border-radius: 6px;
    font-size: 0.95em;
  }
  .suffix {
    color: var(--text-muted);
    font-size: 0.9em;
    white-space: nowrap;
  }
</style>
