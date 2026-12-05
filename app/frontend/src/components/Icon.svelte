<script lang="ts">
  import { ICON_MAP } from '../lib/icons'
  import { isImageIcon, parseIconValue } from '../lib/iconValue'
  import { t } from '../lib/i18n'

  interface Props {
    /** An entity's icon value: see lib/iconValue.ts. */
    value: string
    size?: number
  }
  let { value, size = 16 }: Props = $props()

  const parsed = $derived(parseIconValue(value))
  const image = $derived(isImageIcon(parsed.inner))
  const Glyph = $derived(image ? undefined : ICON_MAP[parsed.inner])
</script>

{#if image && parsed.color}
  <!-- An image in a chosen colour: the colour painted through its alpha. -->
  <span class="icon tinted" style:--size="{size}px" style:--mask="url('{parsed.inner}')" style:color={parsed.color} aria-hidden="true"></span>
{:else if image}
  <img class="icon" src={parsed.inner} alt="" width={size} height={size} draggable="false" />
{:else if Glyph}
  <span class="icon" style:color={parsed.color} aria-hidden="true"><Glyph {size} /></span>
{:else if parsed.inner}
  <!-- A name this build doesn't know: shown, so it can be reported. -->
  <span class="icon unknown" style:--size="{size}px" title={t('icon.unknown', { name: parsed.inner })} role="img" aria-label={t('icon.unknown', { name: parsed.inner })}>?</span>
{/if}

<style>
  .icon {
    display: inline-flex;
    flex: none;
    align-items: center;
    justify-content: center;
  }
  img.icon {
    object-fit: contain;
  }
  .tinted {
    width: var(--size);
    height: var(--size);
    background-color: currentColor;
    mask: var(--mask) center / contain no-repeat;
  }
  .unknown {
    width: var(--size);
    height: var(--size);
    border: 1px dashed currentColor;
    border-radius: 3px;
    font-size: calc(var(--size) * 0.7);
    font-weight: 700;
    line-height: 1;
    opacity: 0.6;
    cursor: help;
  }
</style>
