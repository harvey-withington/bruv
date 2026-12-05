<script lang="ts">
  import { blockName } from '../../lib/blocks/kinds'
  import { asText, metaText } from '../../lib/blocks/values'
  import { isoToDateInput, isoToLocalInput, localInputToIso } from '../../lib/dateTimeInput'
  import { t } from '../../lib/i18n'
  import type { BlockEditorProps } from './types'

  // A day, kept as YYYY-MM-DD; or with `meta.format` "date-time" a moment,
  // shown in local time and kept as a UTC timestamp.
  let { block, onchange }: BlockEditorProps = $props()

  const withTime = $derived(metaText(block.meta, 'format') === 'date-time')
  const shown = $derived(withTime ? isoToLocalInput(asText(block.value)) : isoToDateInput(asText(block.value)))

  function save(entered: string): void {
    onchange({ value: withTime ? (localInputToIso(entered) ?? '') : entered })
  }
</script>

<div class="date">
  <input class="field" type={withTime ? 'datetime-local' : 'date'} aria-label={blockName(block)} value={shown} onchange={(event) => save(event.currentTarget.value)} />
  {#if !shown}<span class="hint">{t('block.date.empty')}</span>{/if}
</div>

<style>
  /* 1.0's date block. */
  .date {
    display: flex;
    align-items: center;
    gap: 8px;
  }
  .field {
    width: auto;
    min-height: 0;
    padding: 0.4rem 0.6rem;
    background: var(--bg-elevated);
    border-radius: 6px;
    font-size: 0.85rem;
  }
  .hint {
    color: var(--text-muted);
    font-size: 0.85em;
    font-style: italic;
  }
</style>
