<script lang="ts">
  import { X } from 'lucide-svelte'
  import { untrack } from 'svelte'
  import { gridKeys } from '../lib/actions'
  import { normalizeHex } from '../lib/color'
  import { loadRecents, rememberColor } from '../lib/colorRecents'
  import { t } from '../lib/i18n'
  import { DEFAULT_PICK, PALETTE } from '../lib/palette'
  import Dialog from './Dialog.svelte'

  // Choosing a colour for something that takes any colour (an icon), as
  // 1.0's picker: type a hex value, or pick from the colours applied lately
  // or the palette. A click previews, a double click applies.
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
  <button class="cp-swatch" class:selected={color === current} style:background={color} title={color} aria-label={color} aria-pressed={color === current} tabindex={color === stop ? 0 : -1} data-cell onclick={() => preview(color)} ondblclick={() => apply(color)}></button>
{/snippet}

<Dialog title={t('color.title')} size="picker" bare {onclose} {onenter}>
  <div class="color-picker">
    <header class="cp-header">
      <span class="cp-title">{t('color.title')}</span>
      <button class="cp-close" title={t('common.close')} aria-label={t('common.close')} onclick={onclose}><X size={16} /></button>
    </header>

    <div class="cp-body">
      <div class="cp-preview-row">
        <span class="cp-preview" style:background={current} role="img" aria-label={t('color.current')}></span>
        <input class="cp-hex" type="text" aria-label={t('color.hex')} maxlength="7" spellcheck="false" autocomplete="off" value={typed} oninput={(event) => onType(event.currentTarget.value)} data-autofocus />
      </div>

      {#if recents.length > 0}
        <div class="cp-recents">
          <div class="cp-section-label">{t('color.recent')}</div>
          <div class="cp-recents-row" role="group" aria-label={t('color.recent')} use:gridKeys>
            {#each recents as color (color)}
              {@render swatch(color, recentStop)}
            {/each}
          </div>
        </div>
      {/if}

      <div class="cp-palette" role="group" aria-label={t('color.palette')} use:gridKeys>
        {#each PALETTE as row (row.id)}
          <div class="cp-row">
            {#each row.shades as color (color)}
              {@render swatch(color, paletteStop)}
            {/each}
          </div>
        {/each}
      </div>
    </div>

    <div class="cp-footer">
      <button class="btn-secondary" onclick={onclose}>{t('common.close')}</button>
      <button class="btn-primary" onclick={() => apply()}>{t('common.apply')}</button>
    </div>
  </div>
</Dialog>

<style>
  /* 1.0's ColorPicker, as it rendered: --bg-main was never defined there,
     so the hex field and Close had no fill. */
  .color-picker {
    display: flex;
    flex-direction: column;
    width: 340px;
    max-width: 100%;
  }
  button,
  input {
    font-family: var(--font-control);
  }
  .cp-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 10px 12px;
    border-bottom: 1px solid var(--border);
  }
  .cp-title {
    color: var(--text-primary);
    font-size: 0.85rem;
    font-weight: 600;
  }
  .cp-close {
    display: inline-flex;
    padding: 4px;
    background: none;
    border: none;
    border-radius: 4px;
    color: var(--text-muted);
    cursor: pointer;
  }
  .cp-close:hover {
    color: var(--text-primary);
  }
  .cp-body {
    display: flex;
    flex-direction: column;
    gap: 12px;
    padding: 14px;
  }
  .cp-preview-row {
    display: flex;
    align-items: center;
    gap: 10px;
  }
  .cp-preview {
    flex-shrink: 0;
    width: 44px;
    height: 44px;
    border: 1px solid var(--border);
    border-radius: 6px;
  }
  .cp-hex {
    flex: 1;
    min-width: 0;
    padding: 8px 10px;
    background: none;
    border: 1px solid var(--border);
    border-radius: 6px;
    color: var(--text-primary);
    font-family: var(--font-mono);
    font-size: 0.85rem;
    text-transform: lowercase;
    outline: none;
  }
  .cp-hex:focus {
    border-color: var(--accent);
  }
  .cp-recents {
    display: flex;
    flex-direction: column;
    gap: 4px;
  }
  .cp-section-label {
    color: var(--text-muted);
    font-size: 0.65rem;
    letter-spacing: 0.05em;
    text-transform: uppercase;
  }
  .cp-recents-row {
    display: flex;
    flex-wrap: wrap;
    gap: 4px;
  }
  .cp-recents-row .cp-swatch {
    flex: 0 0 auto;
    width: 22px;
    height: 22px;
    aspect-ratio: auto;
  }
  .cp-palette {
    display: flex;
    flex-direction: column;
    gap: 4px;
  }
  .cp-row {
    display: flex;
    gap: 4px;
  }
  .cp-swatch {
    flex: 1;
    min-width: 0;
    aspect-ratio: 1;
    padding: 0;
    border: 1px solid var(--border);
    border-radius: 4px;
    cursor: pointer;
    transition: transform 0.08s, box-shadow 0.08s;
  }
  .cp-swatch:hover {
    z-index: 1;
    transform: scale(1.08);
  }
  .cp-swatch.selected {
    z-index: 2;
    box-shadow:
      0 0 0 2px var(--bg-surface),
      0 0 0 4px var(--accent);
  }
  /* On touch a recent colour is a full hit target; the palette already fills the width. */
  @media (pointer: coarse) {
    .cp-recents-row .cp-swatch {
      width: var(--hit);
      height: var(--hit);
    }
  }
  .cp-footer {
    display: flex;
    justify-content: flex-end;
    gap: 8px;
    padding: 10px 12px;
    border-top: 1px solid var(--border);
  }
  .btn-secondary,
  .btn-primary {
    padding: 6px 14px;
    border: 1px solid var(--border);
    border-radius: 6px;
    font-size: 0.82rem;
    cursor: pointer;
  }
  .btn-secondary {
    background: none;
    color: var(--text-primary);
  }
  .btn-secondary:hover {
    background: var(--bg-hover);
  }
  .btn-primary {
    background: var(--accent);
    border-color: var(--accent);
    color: var(--on-color);
  }
  .btn-primary:hover {
    filter: brightness(1.08);
  }
</style>
