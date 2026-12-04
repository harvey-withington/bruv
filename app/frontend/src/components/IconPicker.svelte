<script lang="ts">
  import { Droplet, X } from 'lucide-svelte'
  import { untrack } from 'svelte'
  import { t } from '../lib/i18n'
  import { isImageIcon, parseIconValue, withIconColor } from '../lib/iconValue'
  import { bakeIcon, CENTRED, failureOf, loadImageUrl, type ImageView, type LoadedImage } from '../lib/imageIcon'
  import { DEFAULT_PICK } from '../lib/palette'
  import { showToast } from '../lib/toast.svelte'
  import ColorPicker from './ColorPicker.svelte'
  import Dialog from './Dialog.svelte'
  import IconGrid from './IconGrid.svelte'
  import ImageIconEditor from './ImageIconEditor.svelte'

  // Choosing an entity's icon: one of the built-in icons or an image of
  // the user's own, either in a colour. Nothing changes until Apply.
  interface Props {
    /** The icon now, as lib/iconValue.ts writes it; '' for none. */
    value: string
    /** The chosen icon value; '' removes the icon. Followed by onclose. */
    onapply: (value: string) => void
    onclose: () => void
  }
  let { value, onapply, onclose }: Props = $props()

  const TABS = ['builtin', 'image'] as const
  type Tab = (typeof TABS)[number]

  const initial = untrack(() => parseIconValue(value))
  const startsOnImage = isImageIcon(initial.inner)

  let tab = $state<Tab>(startsOnImage ? 'image' : 'builtin')
  let color = $state(initial.color)
  let choosingColor = $state(false)
  let name = $state(startsOnImage ? '' : initial.inner)
  let image = $state.raw<LoadedImage | null>(null)
  let view = $state.raw<ImageView>(CENTRED)

  const canApply = $derived(tab === 'builtin' ? name !== '' : image !== null)

  // An image icon opens with its stored image in the frame, to be placed again.
  if (startsOnImage) {
    loadImageUrl(initial.inner).then(
      (loaded) => (image ??= loaded),
      (error: unknown) => showToast(t(`icon.image_error.${failureOf(error)}`), 'error'),
    )
  }

  function finish(next: string): void {
    onapply(next)
    onclose()
  }

  function apply(): void {
    if (!canApply) return
    if (tab === 'builtin') return finish(withIconColor(name, color))
    if (!image) return
    try {
      finish(withIconColor(bakeIcon(image, view), color))
    } catch (error) {
      showToast(t(`icon.image_error.${failureOf(error)}`), 'error')
    }
  }

  function applyIcon(picked: string): void {
    name = picked
    apply()
  }

  // Ctrl+Enter applies from anywhere. Plain Enter applies from the search
  // field, and on a button presses it (an icon cell selects, a tab opens):
  // done here so the key never reaches a layer underneath.
  function onenter(event: KeyboardEvent): void {
    if (!event.ctrlKey && !event.metaKey && event.target instanceof HTMLButtonElement) event.target.click()
    else apply()
  }
</script>

<Dialog title={t('icon.title')} size="small" {onclose} {onenter}>
  {#snippet heading()}
    <div class="tabs" role="tablist" aria-label={t('icon.title')}>
      {#each TABS as id (id)}
        <button class="tab" class:active={tab === id} role="tab" aria-selected={tab === id} onclick={() => (tab = id)}>{t(`icon.tab.${id}`)}</button>
      {/each}
    </div>
  {/snippet}

  {#if tab === 'builtin'}
    <IconGrid selected={name} {color} onselect={(picked) => (name = picked)} onapply={applyIcon} />
  {:else}
    <ImageIconEditor {image} {view} {color} onimage={(next) => (image = next)} onview={(next) => (view = next)} />
  {/if}

  <div class="toolbar">
    <span class="label">{t('icon.color')}</span>
    <button class="swatch" title={t(color ? 'icon.color_change' : 'icon.color_default')} aria-label={t(color ? 'icon.color_change' : 'icon.color_default')} onclick={() => (choosingColor = true)}>
      {#if color}
        <span class="chip" style:background={color}></span>
      {:else}
        <Droplet size={14} />
      {/if}
    </button>
    <button class="icon-btn small" disabled={!color} title={t('icon.color_reset')} aria-label={t('icon.color_reset')} onclick={() => (color = null)}><X size={14} /></button>
  </div>

  {#snippet footer()}
    <button class="btn remove" disabled={!value} title={value ? undefined : t('icon.remove_none')} onclick={() => finish('')}>{t('icon.remove')}</button>
    <button class="btn" onclick={onclose}>{t('common.cancel')}</button>
    <button class="btn primary" disabled={!canApply} onclick={apply}>{t('common.apply')}</button>
  {/snippet}
</Dialog>

{#if choosingColor}
  <ColorPicker value={color ?? DEFAULT_PICK} onapply={(picked) => (color = picked)} onclose={() => (choosingColor = false)} />
{/if}

<style>
  .tabs {
    display: flex;
    gap: var(--space-1);
  }
  .tab {
    min-height: var(--hit);
    padding: 0 var(--space-3);
    background: none;
    border: none;
    border-bottom: 2px solid transparent;
    color: var(--text-muted);
    font-weight: 500;
    cursor: pointer;
  }
  .tab:hover {
    color: var(--text-primary);
  }
  .tab.active {
    border-bottom-color: var(--accent);
    color: var(--accent);
  }
  .toolbar {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    margin-top: var(--space-3);
    padding-top: var(--space-3);
    border-top: 1px solid var(--border-muted);
  }
  .label {
    font-size: var(--text-sm);
    color: var(--text-muted);
  }
  .swatch {
    display: grid;
    place-items: center;
    width: var(--hit);
    height: var(--hit);
    padding: 0;
    background: var(--bg-elevated);
    border: 1px solid var(--border);
    border-radius: var(--radius-sm);
    color: var(--text-muted);
    cursor: pointer;
  }
  .swatch:hover {
    border-color: var(--border-hover);
  }
  .chip {
    width: 18px;
    height: 18px;
    border-radius: 3px;
  }
  /* Apart from Cancel and Apply: it is not one of the ways to finish choosing. */
  .remove {
    margin-right: auto;
  }
</style>
