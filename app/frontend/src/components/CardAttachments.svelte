<script lang="ts">
  import { Download, Eye, File, FileImage, FileText, FileVideo, Paperclip, Pencil, Trash2 } from 'lucide-svelte'
  import type { CardDetail, FileAttachment } from '../lib/api/contract.gen'
  import { askConfirm } from '../lib/confirm.svelte'
  import { fileKind, formatSize, type FileKind } from '../lib/files'
  import { t } from '../lib/i18n'
  import type { VaultStore } from '../lib/vault.svelte'
  import type { DocumentSource } from '../lib/workspace/document.svelte'
  import AttachmentDocumentViewer from './AttachmentDocumentViewer.svelte'
  import AttachmentOfflineMark from './AttachmentOfflineMark.svelte'
  import AttachmentPreview from './AttachmentPreview.svelte'

  // 1.0's attachments: each file with its icon, name and size, Preview
  // (Edit for a text file), Download and Remove shown while it is hovered,
  // and under them a dashed zone to click or drop files on. A text file
  // opens in the document editor and saves back to the card; anything
  // else opens in the preview. Files go up one at a time. On a card kept
  // offline, each file says whether it is on this device.
  interface Props {
    vault: VaultStore
    detail: CardDetail
  }
  let { vault, detail }: Props = $props()

  /** 1.0's icons, by what the file is. */
  const ICONS: Record<FileKind, typeof File> = { image: FileImage, video: FileVideo, audio: File, pdf: FileText, html: FileText, text: FileText, other: File }

  const attachments = $derived(detail.card.file_attachments ?? [])
  let picker = $state<HTMLInputElement | null>(null)
  let previewId = $state<string | null>(null)
  const previewing = $derived(attachments.find((attachment) => attachment.id === previewId))
  let editing = $state<{ name: string; source: DocumentSource } | null>(null)
  let over = $state(false)
  let uploading = $state(0)

  const editable = (attachment: FileAttachment) => fileKind(attachment.name, attachment.mime) === 'text'

  function open(attachment: FileAttachment): void {
    const source = editable(attachment) ? vault.attachmentDocument(attachment.id) : undefined
    if (source) editing = { name: attachment.name, source }
    else previewId = attachment.id
  }

  async function attach(files: FileList | null | undefined): Promise<void> {
    const list = [...(files ?? [])]
    if (list.length === 0) return
    uploading += list.length
    await vault.attachFiles(list)
    uploading -= list.length
  }

  function ondrop(event: DragEvent): void {
    over = false
    if (!event.dataTransfer?.files.length) return
    event.preventDefault()
    void attach(event.dataTransfer.files)
  }

  function ondragover(event: DragEvent): void {
    if (!event.dataTransfer?.types.includes('Files')) return
    event.preventDefault()
    over = true
  }

  // Signed afresh on each click: the address only works for a few minutes.
  async function download(attachment: FileAttachment): Promise<void> {
    const url = await vault.attachmentUrl(attachment.id)
    if (url) window.open(url, '_blank', 'noopener')
  }

  async function remove(attachment: FileAttachment): Promise<void> {
    const sure = await askConfirm({ title: t('attachments.remove_title', { name: attachment.name }), confirmLabel: t('attachments.remove') })
    if (sure) await vault.removeAttachment(attachment.id)
  }
</script>

<section class="attachments-body" class:drag-over={over} aria-label={t('attachments.title')} {ondragover} ondragleave={() => (over = false)} {ondrop}>
  {#if attachments.length > 0}
    <ul class="attachments-list">
      {#each attachments as attachment (attachment.id)}
        {@const KindIcon = ICONS[fileKind(attachment.name, attachment.mime)]}
        {@const text = editable(attachment)}
        <li class="attachment-item action-reveal-parent">
          <KindIcon size={14} />
          <button class="attachment-name" title={t('attachments.preview_named', { name: attachment.name })} onclick={() => open(attachment)}>{attachment.name}</button>
          <span class="attachment-size">{formatSize(attachment.size)}</span>
          <AttachmentOfflineMark cardId={detail.card.id} attachmentId={attachment.id} />
          {#if text}
            <button class="action-reveal" title={t('attachments.edit')} aria-label={t('attachments.edit_named', { name: attachment.name })} onclick={() => open(attachment)}><Pencil size={11} /></button>
          {:else}
            <button class="action-reveal" title={t('attachments.preview')} aria-label={t('attachments.preview_named', { name: attachment.name })} onclick={() => open(attachment)}><Eye size={11} /></button>
          {/if}
          <button class="action-reveal" title={t('attachments.download')} aria-label={t('attachments.download_named', { name: attachment.name })} onclick={() => void download(attachment)}><Download size={11} /></button>
          <button class="action-reveal action-reveal--danger" title={t('attachments.remove')} aria-label={t('attachments.remove_named', { name: attachment.name })} onclick={() => void remove(attachment)}><Trash2 size={11} /></button>
        </li>
      {/each}
    </ul>
  {/if}
  <button class="attachment-drop-zone" onclick={() => picker?.click()}><Paperclip size={14} /><span>{uploading > 0 ? t('attachments.uploading', { count: uploading }) : t('attachments.drop_hint')}</span></button>
  <input bind:this={picker} class="visually-hidden" type="file" multiple tabindex="-1" aria-label={t('attachments.pick')} onchange={(event) => void attach(event.currentTarget.files).then(() => picker && (picker.value = ''))} />
</section>

{#if previewing}
  <AttachmentPreview {vault} attachment={previewing} ondownload={() => void download(previewing)} onclose={() => (previewId = null)} />
{/if}

{#if editing}
  <AttachmentDocumentViewer name={editing.name} source={editing.source} onclose={() => (editing = null)} />
{/if}

<style>
  /* 1.0's attachments. */
  .attachments-body {
    display: flex;
    flex-direction: column;
    gap: 0.35rem;
    width: 100%;
    padding: 0.35rem 0;
    border-radius: 6px;
    transition: background var(--duration-normal);
  }
  .attachments-body.drag-over {
    background: color-mix(in srgb, var(--accent) 8%, transparent);
    outline: 2px dashed var(--accent);
    outline-offset: -2px;
  }
  .attachments-list {
    display: flex;
    flex-direction: column;
    gap: 0.15rem;
    margin: 0 0 0.35rem;
    padding: 0 0.25rem 0 0;
    list-style: none;
  }
  .attachment-item {
    display: flex;
    align-items: center;
    gap: 0.35rem;
    padding: 0.25rem 0.4rem;
    border-radius: 4px;
    color: var(--text-body);
    font-size: 0.8rem;
  }
  .attachment-item:hover {
    background: var(--bg-elevated);
  }
  .attachment-name {
    flex: 1;
    min-width: 0;
    padding: 0;
    overflow: hidden;
    background: none;
    border: none;
    color: inherit;
    font: inherit;
    text-align: left;
    text-overflow: ellipsis;
    white-space: nowrap;
    cursor: pointer;
    transition: color var(--duration-fast);
  }
  .attachment-name:hover {
    color: var(--accent);
    text-decoration: underline;
  }
  .attachment-size {
    flex-shrink: 0;
    color: var(--text-faint);
    font-size: 0.7rem;
  }
  .attachment-item .action-reveal {
    display: flex;
    align-items: center;
  }
  .attachment-drop-zone {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 0.4rem;
    padding: 0.5rem;
    background: none;
    border: 1px dashed var(--border);
    border-radius: 6px;
    color: var(--text-muted);
    font-size: 0.75rem;
    cursor: pointer;
    transition: border-color var(--duration-normal), color var(--duration-normal);
  }
  .attachment-drop-zone:hover {
    border-color: var(--accent);
    color: var(--accent);
  }
</style>
