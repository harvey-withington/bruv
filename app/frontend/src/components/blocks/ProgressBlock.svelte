<script lang="ts">
  import { blockName } from '../../lib/blocks/kinds'
  import { asNumber } from '../../lib/blocks/values'
  import { t } from '../../lib/i18n'
  import type { BlockEditorProps } from './types'

  // How far along something is, 0 to 100. The bar and the figure follow
  // the slider as it is dragged; letting go saves.
  let { block, onchange }: BlockEditorProps = $props()

  const percent = (value: unknown) => Math.min(100, Math.max(0, Math.round(asNumber(value))))

  /** Where the slider is while it is being dragged. */
  let live = $state<number | null>(null)
  const stored = $derived(percent(block.value))
  const shown = $derived(live ?? stored)

  function save(value: string): void {
    live = null
    const next = percent(value)
    if (next !== stored) onchange({ value: next })
  }
</script>

<div class="progress">
  <div class="bar" aria-hidden="true"><div class="fill" style:width="{shown}%"></div></div>
  <input type="range" min="0" max="100" step="1" aria-label={blockName(block)} value={shown} oninput={(event) => (live = percent(event.currentTarget.value))} onchange={(event) => save(event.currentTarget.value)} />
  <span class="figure">{t('block.progress.percent', { value: shown })}</span>
</div>

<style>
  .progress {
    display: flex;
    align-items: center;
    gap: var(--space-3);
  }
  .bar {
    flex: 1;
    height: 8px;
    overflow: hidden;
    background: var(--bg-subtle);
    border-radius: 4px;
  }
  .fill {
    height: 100%;
    background: var(--accent);
    transition: width var(--duration-fast);
  }
  input {
    flex: 1;
    min-width: 0;
    accent-color: var(--accent);
  }
  .figure {
    min-width: 4ch;
    color: var(--text-secondary);
    font-variant-numeric: tabular-nums;
    text-align: right;
  }
</style>
