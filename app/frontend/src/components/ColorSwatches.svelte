<script lang="ts">
  // One colour out of a short fixed set, for things that should stay easy
  // to tell apart (card types, project tags), as 1.0's .color-swatch rows:
  // round for a card type, square for a tag, the chosen one ringed.
  // Anything that takes any colour at all uses ColorPicker instead.
  interface Props {
    colors: readonly string[]
    value: string
    /** What the colour is for: the group's name for assistive tech. */
    label: string
    onpick: (color: string) => void
    /** round: a card type's colour (1.0's type editor); square: a tag's (1.0's tag editor). */
    shape?: 'round' | 'square'
  }
  let { colors, value, label, onpick, shape = 'round' }: Props = $props()
</script>

<div class="color-palette {shape}" role="radiogroup" aria-label={label}>
  {#each colors as color (color)}
    <button type="button" class="color-swatch" class:active={color === value} role="radio" aria-checked={color === value} aria-label={color} title={color} style:background={color} onclick={() => onpick(color)}></button>
  {/each}
</div>

<style>
  .color-palette {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
  }
  .color-palette.square {
    gap: 0.3rem;
  }
  .color-swatch {
    width: 22px;
    height: 22px;
    padding: 0;
    border: 2px solid transparent;
    border-radius: 50%;
    cursor: pointer;
    transition: border-color var(--duration-normal), transform var(--duration-fast);
  }
  .square .color-swatch {
    border-radius: 4px;
  }
  .color-swatch:hover {
    transform: scale(1.15);
  }
  .color-swatch.active {
    border-color: var(--text-primary);
  }
  .square .color-swatch.active {
    border-color: var(--text-strong);
  }
  .color-swatch:focus-visible {
    outline: 2px solid var(--accent);
    outline-offset: 2px;
  }
</style>
