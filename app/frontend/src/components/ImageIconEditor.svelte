<script lang="ts">
  import { ImagePlus, RotateCcw, Upload, X } from 'lucide-svelte'
  import { isArrowKey } from '../lib/gridNav'
  import { t } from '../lib/i18n'
  import { ACCEPTED_IMAGE_TYPES, CENTRED, EDITOR_FRAME, failureOf, loadImageFile, MAX_SCALE, MIN_SCALE, placeImage, type ImageView, type LoadedImage } from '../lib/imageIcon'
  import { showToast } from '../lib/toast.svelte'

  // An image as an icon: with none, somewhere to drop, paste or browse
  // for one; with one, a square frame to move it around in (by dragging,
  // or with the arrow keys) and a slider to scale it.
  // Whoever shows this owns the image and its view, and bakes them.
  interface Props {
    image: LoadedImage | null
    view: ImageView
    /** The colour the image is tinted with, through its alpha; null shows it as it is. */
    color: string | null
    onimage: (image: LoadedImage | null) => void
    onview: (view: ImageView) => void
  }
  let { image, view, color, onimage, onview }: Props = $props()

  let fileInput = $state<HTMLInputElement | null>(null)
  let loading = $state(false)
  let over = $state(false)
  /** Where a drag of the image began: the pointer, and the view's offset then. */
  let pan = $state<{ x: number; y: number; offsetX: number; offsetY: number } | null>(null)

  const box = $derived(image ? placeImage(image, view, EDITOR_FRAME) : null)

  async function load(file: File | null | undefined): Promise<void> {
    if (!file) return
    loading = true
    try {
      onimage(await loadImageFile(file))
      onview(CENTRED)
    } catch (error) {
      showToast(t(`icon.image_error.${failureOf(error)}`), 'error')
    } finally {
      loading = false
    }
  }

  function clear(): void {
    onimage(null)
    onview(CENTRED)
  }

  function onChosen(event: Event & { currentTarget: HTMLInputElement }): void {
    void load(event.currentTarget.files?.[0])
    // So choosing the same file again is still a change.
    event.currentTarget.value = ''
  }

  function onPaste(event: ClipboardEvent): void {
    const file = [...(event.clipboardData?.files ?? [])].find((pasted) => pasted.type.startsWith('image/'))
    if (!file) return
    event.preventDefault()
    void load(file)
  }

  const carriesFiles = (event: DragEvent) => event.dataTransfer?.types.includes('Files') ?? false

  function onDragOver(event: DragEvent): void {
    if (!carriesFiles(event)) return
    event.preventDefault()
    over = true
  }

  function onDrop(event: DragEvent): void {
    event.preventDefault()
    over = false
    void load(event.dataTransfer?.files[0])
  }

  function startPan(event: PointerEvent): void {
    if (event.button !== 0) return
    pan = { x: event.clientX, y: event.clientY, offsetX: view.offsetX, offsetY: view.offsetY }
  }

  function onPanMove(event: PointerEvent): void {
    if (pan) onview({ ...view, offsetX: pan.offsetX + event.clientX - pan.x, offsetY: pan.offsetY + event.clientY - pan.y })
  }

  /** The arrows move the image a pixel at a time, ten with Shift. */
  function nudge(event: KeyboardEvent): void {
    if (!isArrowKey(event.key)) return
    event.preventDefault()
    const by = event.shiftKey ? 10 : 1
    const x = event.key === 'ArrowLeft' ? -by : event.key === 'ArrowRight' ? by : 0
    const y = event.key === 'ArrowUp' ? -by : event.key === 'ArrowDown' ? by : 0
    onview({ ...view, offsetX: view.offsetX + x, offsetY: view.offsetY + y })
  }
</script>

<svelte:window onpaste={onPaste} onpointermove={onPanMove} onpointerup={() => (pan = null)} onpointercancel={() => (pan = null)} />

{#if image && box}
  <div class="editor">
    <button class="frame" class:panning={pan !== null} aria-label={t('icon.frame')} style:--frame="{EDITOR_FRAME}px" style:color onpointerdown={startPan} onkeydown={nudge}>
      {#if color}
        <!-- In a chosen colour: the colour painted through the image's alpha, as Icon draws it. -->
        <span class="placed tinted" style:--mask="url('{image.src}')" style:left="{box.left}px" style:top="{box.top}px" style:width="{box.width}px" style:height="{box.height}px"></span>
      {:else}
        <img class="placed" src={image.src} alt="" draggable="false" style:left="{box.left}px" style:top="{box.top}px" style:width="{box.width}px" style:height="{box.height}px" />
      {/if}
    </button>
    <label class="scale">
      {t('icon.scale')}
      <input type="range" min={MIN_SCALE} max={MAX_SCALE} step="0.01" value={view.scale} oninput={(event) => onview({ ...view, scale: event.currentTarget.valueAsNumber })} />
    </label>
    <div class="actions">
      <button class="btn" title={t('icon.reset_hint')} onclick={() => onview(CENTRED)}><RotateCcw size={14} />{t('icon.reset')}</button>
      <button class="btn" title={t('icon.replace_hint')} onclick={() => fileInput?.click()}><Upload size={14} />{t('icon.replace')}</button>
      <button class="btn" onclick={clear}><X size={14} />{t('icon.clear_image')}</button>
    </div>
    <p class="hint">{t('icon.editor_hint')}</p>
  </div>
{:else}
  <button class="dropzone" class:over ondragenter={onDragOver} ondragover={onDragOver} ondragleave={() => (over = false)} ondrop={onDrop} onclick={() => fileInput?.click()}>
    <ImagePlus size={36} />
    <span class="title">{t('icon.drop_title')}</span>
    <span class="hint">{t('icon.drop_hint')}</span>
    {#if loading}
      <span class="loading" role="status">{t('common.loading')}</span>
    {/if}
  </button>
{/if}
<input type="file" accept={ACCEPTED_IMAGE_TYPES.join(',')} hidden tabindex="-1" bind:this={fileInput} onchange={onChosen} />

<style>
  .editor {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: var(--space-3);
  }
  .frame {
    position: relative;
    flex: none;
    width: var(--frame);
    height: var(--frame);
    padding: 0;
    overflow: hidden;
    /* A chequerboard, so the image's transparent parts show as such. */
    background: repeating-conic-gradient(var(--bg-hover) 0% 25%, var(--bg-base) 0% 50%) 50% / 20px 20px;
    border: 1px solid var(--border);
    border-radius: var(--radius);
    cursor: grab;
    touch-action: none;
    user-select: none;
  }
  .frame.panning {
    cursor: grabbing;
  }
  .placed {
    position: absolute;
    max-width: none;
    pointer-events: none;
    user-select: none;
  }
  .tinted {
    background-color: currentColor;
    mask: var(--mask) center / 100% 100% no-repeat;
  }
  .scale {
    display: flex;
    align-items: center;
    gap: var(--space-3);
    width: 100%;
    font-size: var(--text-sm);
    color: var(--text-muted);
  }
  .scale input {
    flex: 1;
    accent-color: var(--accent);
  }
  .actions {
    display: flex;
    flex-wrap: wrap;
    justify-content: center;
    gap: var(--space-2);
  }
  .hint {
    margin: 0;
    font-size: var(--text-sm);
    color: var(--text-muted);
    text-align: center;
  }
  .dropzone {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: var(--space-2);
    width: 100%;
    min-height: 240px;
    padding: var(--space-5);
    background: none;
    border: 2px dashed var(--border);
    border-radius: var(--radius);
    color: var(--text-muted);
    cursor: pointer;
  }
  .dropzone:hover,
  .dropzone.over {
    border-color: var(--accent);
    background: var(--bg-subtle);
  }
  /* The zone itself is the only drag target: leaving a child is not leaving it. */
  .dropzone > :global(*) {
    pointer-events: none;
  }
  .title {
    font-weight: 600;
    color: var(--text-primary);
  }
  .loading {
    font-size: var(--text-sm);
    color: var(--accent);
  }
</style>
