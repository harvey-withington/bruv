<script lang="ts">
  import { untrack } from 'svelte'
  import { gridKeys } from '../lib/actions'
  import { normalizeHex } from '../lib/color'
  import { loadRecents, rememberColor } from '../lib/colorRecents'
  import { t } from '../lib/i18n'
  import { DEFAULT_PICK, PALETTE } from '../lib/palette'
  import Dialog from './Dialog.svelte'

  // Choosing a colour for something that takes any colour (an icon): type
  // a hex value, or pick from the palette or from the colours applied
  // lately. A click previews, a double click applies.
  interface Props {
    /** The colour to start on, "#rrggbb". */
    value: string
    /** The chosen colour, "#rrggbb" in lower case. Followed by onclose. */
    onapply: (color: string) => void
    onclose: () => void
  }
  let { value, onapply, onclose }: Props = $props()

  let current = $state(untrack(() => normalizeHex(value)) ?? DEFAULT_PICK)
  let typed = $state(untrack(() => current))
  const recents = loadRecents()

  /** The one palette swatch Tab stops on; the arrows reach the rest. */
  const paletteStop = $derived(PALETTE.some((row) => row.shades.includes(current)) ? current : PALETTE[0]?.shades[0])
  const recentStop = $derived(recents.includes(current) ? current : recents[0])

  function onType(text: string): void {
    typed = text
    current = normalizeHex(text) ?? current
  }

  function preview(color: string): void {
    current = color
    typed = color
  }

  function apply(color: string = current): void {
    rememberColor(color)
    onapply(color)
    onclose()
  }

  // Ctrl+Enter applies from anywhere. Plain Enter applies from the hex
  // field, and on a button presses it (a swatch previews, Close closes):
  // done here so the key never reaches a layer underneath.
  function onenter(event: KeyboardEvent): void {
    if (!event.ctrlKey && !event.metaKey && event.target instanceof HTMLButtonElement) event.target.click()
    else apply()
  }
</script>

{#snippet swatch(color: string, stop: string | undefined)}
  <button class="swatch" class:selected={color === current} style:background={color} title={color} aria-label={color} aria-pressed={color === current} tabindex={color === stop ? 0 : -1} data-cell onclick={() => preview(color)} ondblclick={() => apply(color)}></button>
{/snippet}

<Dialog title={t('color.title')} size="small" {onclose} {onenter}>
  <div class="picker">
    <div class="preview-row">
      <span class="preview" style:background={current}></span>
      <input class="field hex" type="text" aria-label={t('color.hex')} maxlength="7" spellcheck="false" autocomplete="off" value={typed} oninput={(event) => onType(event.currentTarget.value)} data-autofocus />
    </div>

    {#if recents.length > 0}
      <section>
        <h3>{t('color.recent')}</h3>
        <div class="recents" role="group" aria-label={t('color.recent')} use:gridKeys>
          {#each recents as color (color)}
            {@render swatch(color, recentStop)}
          {/each}
        </div>
      </section>
    {/if}

    <div class="palette" role="group" aria-label={t('color.palette')} use:gridKeys>
      {#each PALETTE as row (row.id)}
        {#each row.shades as color (color)}
          {@render swatch(color, paletteStop)}
        {/each}
      {/each}
    </div>
  </div>
  {#snippet footer()}
    <button class="btn" onclick={onclose}>{t('common.close')}</button>
    <button class="btn primary" onclick={() => apply()}>{t('common.apply')}</button>
  {/snippet}
</Dialog>

<style>
  .picker {
    display: flex;
    flex-direction: column;
    gap: var(--space-3);
  }
  .preview-row {
    display: flex;
    align-items: center;
    gap: var(--space-3);
  }
  .preview {
    flex: none;
    width: 44px;
    height: 44px;
    border: 1px solid var(--border);
    border-radius: var(--radius-sm);
  }
  .hex {
    font-family: ui-monospace, monospace;
    text-transform: lowercase;
  }
  section {
    display: flex;
    flex-direction: column;
    gap: var(--space-1);
  }
  h3 {
    margin: 0;
    font-size: var(--text-sm);
    font-weight: 500;
    color: var(--text-muted);
  }
  .recents {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-1);
  }
  .palette {
    display: grid;
    grid-template-columns: repeat(8, 22px);
    gap: var(--space-1);
    justify-content: space-between;
  }
  .swatch {
    width: 22px;
    height: 22px;
    padding: 0;
    border: 1px solid var(--border);
    border-radius: var(--radius-sm);
    cursor: pointer;
  }
  .swatch:hover {
    transform: scale(1.1);
  }
  .swatch.selected {
    box-shadow:
      0 0 0 2px var(--bg-surface),
      0 0 0 4px var(--accent);
  }
  /* On touch a swatch is a full hit target, and the palette fills the width. */
  @media (pointer: coarse) {
    .palette {
      grid-template-columns: repeat(8, 1fr);
    }
    .palette .swatch {
      width: 100%;
      height: auto;
      aspect-ratio: 1;
    }
    .recents .swatch {
      width: var(--hit);
      height: var(--hit);
    }
  }
</style>
