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

  // Choosing an entity's icon, as 1.0's picker: tabs for a built-in icon
  // or an image of the user's own, the colour under them, then Cancel and
  // Apply. Nothing changes until Apply.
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

<Dialog title={t('icon.title')} size="picker" bare {onclose} {onenter}>
  <div class="icon-picker">
    <header class="ip-tabs" role="tablist" aria-label={t('icon.title')}>
      {#each TABS as id (id)}
        <button class="ip-tab" class:active={tab === id} role="tab" aria-selected={tab === id} onclick={() => (tab = id)}>{t(`icon.tab.${id}`)}</button>
      {/each}
      <div class="ip-tabs-spacer"></div>
      <button class="ip-close" title={t('common.close')} aria-label={t('common.close')} onclick={onclose}><X size={16} /></button>
    </header>

    <div class="ip-tab-body">
      {#if tab === 'builtin'}
        <IconGrid selected={name} {color} onselect={(picked) => (name = picked)} onapply={applyIcon} />
      {:else}
        <ImageIconEditor {image} {view} {color} onimage={(next) => (image = next)} onview={(next) => (view = next)} />
      {/if}
    </div>

    <div class="ip-toolbar">
      <div class="ip-color-group">
        <span class="ip-toolbar-label">{t('icon.color')}</span>
        <button class="ip-color" title={t(color ? 'icon.color_change' : 'icon.color_pick')} aria-label={t(color ? 'icon.color_change' : 'icon.color_pick')} onclick={() => (choosingColor = true)}>
          {#if color}
            <span class="ip-color-swatch" style:background={color}></span>
          {:else}
            <span class="ip-color-swatch ip-color-swatch-default" title={t('icon.color_default')}><Droplet size={12} /></span>
          {/if}
        </button>
        <!-- 1.0 showed this only with a colour; here it stays, off, saying there is none to reset. -->
        <button class="ip-color-clear" disabled={!color} title={t('icon.color_reset')} aria-label={t('icon.color_reset')} onclick={() => (color = null)}><X size={12} /></button>
      </div>
      <!-- 1.0 showed this only with an icon; here it stays, off, saying there is none. -->
      <button class="ip-remove-btn" disabled={!value} title={value ? undefined : t('icon.remove_none')} onclick={() => finish('')}>{t('icon.remove')}</button>
    </div>

    <div class="ip-footer">
      <button class="btn-secondary" onclick={onclose}>{t('common.cancel')}</button>
      <button class="btn-primary" disabled={!canApply} onclick={apply}>{t('common.apply')}</button>
    </div>
  </div>
</Dialog>

{#if choosingColor}
  <ColorPicker value={color ?? DEFAULT_PICK} onapply={(picked) => (color = picked)} onclose={() => (choosingColor = false)} />
{/if}

<style>
  /* 1.0's IconPicker, as it rendered: --bg-main was never defined there, so
     the search field, toolbar and secondary buttons had no fill. */
  .icon-picker {
    display: flex;
    flex-direction: column;
    width: 440px;
    max-width: 100%;
    max-height: 600px;
    min-height: 0;
  }
  button {
    font-family: var(--font-control);
  }
  .ip-tabs {
    display: flex;
    align-items: stretch;
    gap: 2px;
    padding: 0 6px;
    border-bottom: 1px solid var(--border);
  }
  .ip-tab {
    margin-bottom: -1px;
    padding: 12px 14px;
    background: none;
    border: none;
    border-bottom: 2px solid transparent;
    color: var(--text-muted);
    font-size: 0.82rem;
    font-weight: 500;
    cursor: pointer;
  }
  .ip-tab:hover {
    color: var(--text-primary);
  }
  .ip-tab.active {
    border-bottom-color: var(--accent);
    color: var(--accent);
  }
  .ip-tabs-spacer {
    flex: 1;
  }
  .ip-close {
    align-self: center;
    display: inline-flex;
    padding: 8px;
    background: none;
    border: none;
    border-radius: 4px;
    color: var(--text-muted);
    cursor: pointer;
  }
  .ip-close:hover {
    color: var(--text-primary);
  }
  .ip-tab-body {
    display: flex;
    flex: 1;
    flex-direction: column;
    min-height: 0;
    padding: 12px;
    overflow: hidden;
  }
  .ip-toolbar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    padding: 8px 12px;
    border-top: 1px solid var(--border);
  }
  .ip-color-group {
    display: flex;
    align-items: center;
    gap: 6px;
  }
  .ip-toolbar-label {
    font-size: 0.75rem;
    color: var(--text-muted);
  }
  .ip-color {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    padding: 3px;
    background: none;
    border: 1px solid var(--border);
    border-radius: 4px;
    cursor: pointer;
  }
  .ip-color:hover {
    border-color: var(--accent);
  }
  .ip-color-swatch {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 18px;
    height: 18px;
    border-radius: 3px;
  }
  .ip-color-swatch-default {
    color: var(--text-muted);
  }
  .ip-color-clear {
    display: inline-flex;
    padding: 2px;
    background: none;
    border: none;
    border-radius: 4px;
    color: var(--text-muted);
    cursor: pointer;
  }
  .ip-color-clear:hover:not(:disabled) {
    color: var(--danger);
  }
  .ip-remove-btn {
    padding: 4px 8px;
    background: none;
    border: 1px solid var(--border);
    border-radius: 4px;
    color: var(--text-muted);
    font-size: 0.75rem;
    cursor: pointer;
  }
  .ip-remove-btn:hover:not(:disabled) {
    border-color: var(--danger);
    color: var(--danger);
  }
  .ip-color-clear:disabled,
  .ip-remove-btn:disabled {
    opacity: 0.4;
    cursor: not-allowed;
  }
  .ip-footer {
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
  .btn-primary:hover:not(:disabled) {
    filter: brightness(1.08);
  }
  .btn-primary:disabled {
    opacity: 0.4;
    cursor: not-allowed;
  }
</style>
