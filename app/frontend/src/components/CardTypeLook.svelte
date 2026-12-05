<script lang="ts">
  import { Smile } from 'lucide-svelte'
  import { t } from '../lib/i18n'
  import { TYPE_COLORS } from '../lib/swatches'
  import Icon from './Icon.svelte'
  import IconPicker from './IconPicker.svelte'

  // A card type's look, as 1.0's type editors had it: a row of colour
  // dots with the badge it makes under them, and the icon. Shared by the
  // type editor and Create card type from card.
  interface Props {
    color: string
    icon: string
    /** What the badge preview says. */
    preview: string
  }
  let { color = $bindable(), icon = $bindable(), preview }: Props = $props()

  let choosingIcon = $state(false)
</script>

<div class="field-row">
  <span class="field-label">{t('types.color')}</span>
  <div class="color-palette">
    {#each TYPE_COLORS as swatch (swatch)}
      <button type="button" class="color-swatch" class:active={color === swatch} style:background={swatch} aria-label={swatch} aria-pressed={color === swatch} onclick={() => (color = swatch)}></button>
    {/each}
  </div>
  <div class="color-preview">
    <span class="type-badge-preview" style:background={color}>
      {#if icon}<span class="badge-icon"><Icon value={icon} size={12} /></span>{/if}
      {preview}
    </span>
  </div>
</div>

<div class="field-row">
  <span class="field-label">{t('types.icon')}</span>
  <div class="icon-picker-row">
    <button type="button" class="icon-picker-btn" onclick={() => (choosingIcon = true)}>
      {#if icon}
        <Icon value={icon} size={16} />
        <span class="icon-name">{icon}</span>
      {:else}
        <Smile size={16} />
        <span class="icon-name muted">{t('types.icon_none')}</span>
      {/if}
    </button>
  </div>
</div>

{#if choosingIcon}
  <IconPicker value={icon} onapply={(picked) => (icon = picked)} onclose={() => (choosingIcon = false)} />
{/if}

<style>
  .field-row { display: flex; flex-direction: column; gap: 0.35rem; }
  .field-label { font-size: 0.85rem; font-weight: 500; color: var(--text-muted); }

  .color-palette { display: flex; flex-wrap: wrap; gap: 6px; }
  .color-swatch {
    width: 22px;
    height: 22px;
    padding: 0;
    border-radius: 50%;
    border: 2px solid transparent;
    cursor: pointer;
    transition: transform 0.1s;
  }
  .color-swatch:hover { transform: scale(1.15); }
  .color-swatch.active { border-color: var(--text-primary); }

  .color-preview { display: flex; align-items: center; gap: 8px; margin-top: 4px; }
  .type-badge-preview {
    display: inline-flex;
    align-items: center;
    max-width: 200px;
    padding: 2px 10px;
    border-radius: 999px;
    color: var(--on-color);
    font-size: 0.7rem;
    font-weight: 600;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .badge-icon { display: inline-flex; margin-right: 2px; }

  .icon-picker-row { display: flex; align-items: center; }
  .icon-picker-btn {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    padding: 0.4rem 0.6rem;
    background: var(--bg-elevated);
    border: 1px solid var(--border);
    border-radius: 6px;
    color: var(--text-primary);
    font-size: 0.85rem;
    cursor: pointer;
  }
  .icon-picker-btn:hover { border-color: var(--accent); }
  .icon-name { font-size: 0.8rem; }
  .icon-name.muted { color: var(--text-muted); }
</style>
