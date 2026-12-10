<script lang="ts">
  import { Upload } from 'lucide-svelte'
  import { fileDrop } from '../../lib/actions'
  import { t } from '../../lib/i18n'
  import type { BlockHost, UploadedFile } from './types'

  // A picture or clip from this device, for an image or media block: a
  // dashed zone to click or drop files on, as the card's attachments have.
  // Each file becomes one of the card's attachments and the block shows it
  // by reference. A template has no card to keep files on, so there the
  // zone is shown disabled, saying so.
  interface Props {
    /** The card the block is on. Left out in a template. */
    host?: BlockHost
    /** What the file picker offers, e.g. `image/*`. */
    accept: string
    multiple?: boolean
    /** The zone's text while nothing is uploading. */
    hint: string
    /** Each file attached: its reference, and what kind of file it is. */
    onuploaded: (uploads: UploadedFile[]) => void
  }
  let { host, accept, multiple = false, hint, onuploaded }: Props = $props()

  let picker = $state<HTMLInputElement | null>(null)
  let over = $state(false)
  let uploading = $state(0)

  async function upload(files: readonly File[]): Promise<void> {
    if (!host || files.length === 0) return
    const chosen = multiple ? files : files.slice(0, 1)
    uploading += chosen.length
    const uploads: UploadedFile[] = []
    for (const file of chosen) {
      const [ref] = await host.vault.attachFiles([file])
      if (ref) uploads.push({ ref, mime: file.type })
    }
    uploading -= chosen.length
    if (uploads.length > 0) onuploaded(uploads)
  }
</script>

<div class="upload" class:over use:fileDrop={{ onfiles: (files) => void upload(files), onover: (now) => (over = host !== undefined && now) }}>
  <button class="zone" disabled={!host || uploading > 0} onclick={() => picker?.click()}>
    <Upload size={14} />
    <span>{!host ? t('block.upload.on_card') : uploading > 0 ? t('block.upload.uploading', { count: uploading }) : hint}</span>
  </button>
  <input bind:this={picker} class="visually-hidden" type="file" {accept} {multiple} tabindex="-1" aria-label={hint} onchange={(event) => void upload([...(event.currentTarget.files ?? [])]).then(() => picker && (picker.value = ''))} />
</div>

<style>
  .zone {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 0.4rem;
    width: 100%;
    padding: 0.6rem;
    background: none;
    border: 1px dashed var(--border);
    border-radius: 6px;
    color: var(--text-muted);
    font-size: 0.8rem;
    cursor: pointer;
    transition:
      border-color var(--duration-fast),
      color var(--duration-fast);
  }
  .zone:hover:not(:disabled),
  .over .zone {
    border-color: var(--accent);
    color: var(--text-primary);
  }
  .zone:disabled {
    cursor: default;
    opacity: 0.7;
  }
</style>
