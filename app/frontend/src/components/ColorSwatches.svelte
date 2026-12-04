<script lang="ts">
  import { Check } from 'lucide-svelte'
  import { isLight } from '../lib/color'

  // One colour out of a short fixed set, for things that should stay easy
  // to tell apart (card types). Anything that takes any colour at all uses
  // ColorPicker instead.
  interface Props {
    colors: readonly string[]
    value: string
    /** What the colour is for: the group's name for assistive tech. */
    label: string
    onpick: (color: string) => void
  }
  let { colors, value, label, onpick }: Props = $props()
</script>

<div class="swatches" role="radiogroup" aria-label={label}>
  {#each colors as color (color)}
    <button type="button" class="swatch" class:light={isLight(color)} role="radio" aria-checked={color === value} aria-label={color} title={color} style:--swatch={color} onclick={() => onpick(color)}>
      {#if color === value}<Check size={14} />{/if}
    </button>
  {/each}
</div>

<style>
  .swatches {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-1);
  }
  .swatch {
    display: grid;
    place-items: center;
    width: 28px;
    height: 28px;
    padding: 0;
    background: var(--swatch);
    border: 2px solid transparent;
    border-radius: var(--radius-sm);
    color: var(--on-color);
    cursor: pointer;
  }
  .swatch.light {
    color: var(--on-light);
  }
  .swatch[aria-checked='true'] {
    border-color: var(--text-primary);
  }
  .swatch:focus-visible {
    outline: 2px solid var(--accent);
    outline-offset: 2px;
  }
</style>
