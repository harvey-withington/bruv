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
  <div class="controls">
    <input type="range" min="0" max="100" step="1" aria-label={blockName(block)} value={shown} oninput={(event) => (live = percent(event.currentTarget.value))} onchange={(event) => save(event.currentTarget.value)} />
    <span class="figure">{t('block.progress.percent', { value: shown })}</span>
  </div>
</div>

<style>
  /* 1.0's progress block: the bar, and under it the slider and figure. */
  .progress {
    display: flex;
    flex-direction: column;
    gap: 6px;
  }
  .bar {
    height: 8px;
    overflow: hidden;
    background: var(--border);
    border-radius: 4px;
  }
  .fill {
    height: 100%;
    background: var(--accent);
    border-radius: 4px;
    transition: width var(--duration-moderate) ease;
  }
  .controls {
    display: flex;
    align-items: center;
    gap: 8px;
  }
  input {
    flex: 1;
    min-width: 0;
    height: 4px;
    background: var(--border);
    border-radius: 2px;
    outline: none;
    -webkit-appearance: none;
    appearance: none;
  }
  input::-webkit-slider-thumb {
    width: 14px;
    height: 14px;
    background: var(--accent);
    border-radius: 50%;
    cursor: pointer;
    -webkit-appearance: none;
  }
  input::-moz-range-thumb {
    width: 14px;
    height: 14px;
    background: var(--accent);
    border: none;
    border-radius: 50%;
    cursor: pointer;
  }
  input:focus-visible {
    outline: 2px solid var(--accent);
    outline-offset: 4px;
  }
  .figure {
    min-width: 36px;
    color: var(--text-primary);
    font-size: 0.85em;
    text-align: right;
  }
</style>
