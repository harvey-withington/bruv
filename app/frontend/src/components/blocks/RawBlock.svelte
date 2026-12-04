<script lang="ts">
  import { t } from '../../lib/i18n'
  import type { BlockEditorProps } from './types'

  // A block this version has no editor for: one from a newer BRUV, or an
  // old type. What it holds is shown as it is stored and left untouched,
  // so nothing is lost; it can still be renamed, moved and deleted.
  let { block }: Pick<BlockEditorProps, 'block'> = $props()

  const shown = $derived(typeof block.value === 'string' ? block.value : JSON.stringify(block.value, null, 2))
</script>

<p class="empty-note">{t('block.raw.note', { type: block.type })}</p>
{#if shown && shown !== 'null'}
  <pre>{shown}</pre>
{/if}

<style>
  pre {
    max-height: 200px;
    overflow: auto;
    margin: var(--space-1) 0 0;
    padding: var(--space-2);
    background: var(--bg-subtle);
    border-radius: var(--radius-sm);
    color: var(--text-secondary);
    font-family: var(--font-mono);
    font-size: var(--text-sm);
    white-space: pre-wrap;
  }
</style>
