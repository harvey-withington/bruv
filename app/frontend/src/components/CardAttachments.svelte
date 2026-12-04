<script lang="ts">
  import { Download, Eye, File, FileText, Film, Image, Music, Paperclip, Trash2 } from 'lucide-svelte'
  import type { CardDetail, FileAttachment } from '../lib/api/contract.gen'
  import { askConfirm } from '../lib/confirm.svelte'
  import { fileKind, formatSize, type FileKind } from '../lib/files'
  import { t } from '../lib/i18n'
  import type { VaultStore } from '../lib/vault.svelte'
  import AttachmentPreview from './AttachmentPreview.svelte'

  // The files attached to the open card: add by picking or dropping,
  // look at one, download it, remove it. Files go up one at a time.
  interface Props {
    vault: VaultStore
    detail: CardDetail
  }
  let { vault, detail }: Props = $props()

  const ICONS: Record<FileKind, typeof File> = { image: Image, video: Film, audio: Music, pdf: FileText, html: FileText, text: FileText, other: File }

  const attachments = $derived(detail.card.file_attachments ?? [])
  let picker = $state<HTMLInputElement | null>(null)
  let previewId = $state<string | null>(null)
  const previewing = $derived(attachments.find((attachment) => attachment.id === previewId))
  let over = $state(false)
  let uploading = $state(0)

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

<section class:over aria-label={t('attachments.title')} {ondragover} ondragleave={() => (over = false)} {ondrop}>
  <h3>{t('attachments.title')}{#if attachments.length > 0}<span class="count">{attachments.length}</span>{/if}</h3>
  {#if attachments.length > 0}
    <ul>
      {#each attachments as attachment (attachment.id)}
        {@const KindIcon = ICONS[fileKind(attachment.name, attachment.mime)]}
        <li>
          <KindIcon size={14} />
          <button class="name" title={t('attachments.preview_named', { name: attachment.name })} onclick={() => (previewId = attachment.id)}>{attachment.name}</button>
          <span class="size">{formatSize(attachment.size)}</span>
          <button class="icon-btn small" title={t('attachments.preview')} aria-label={t('attachments.preview_named', { name: attachment.name })} onclick={() => (previewId = attachment.id)}><Eye size={14} /></button>
          <button class="icon-btn small" title={t('attachments.download')} aria-label={t('attachments.download_named', { name: attachment.name })} onclick={() => void download(attachment)}><Download size={14} /></button>
          <button class="icon-btn small danger" title={t('attachments.remove')} aria-label={t('attachments.remove_named', { name: attachment.name })} onclick={() => void remove(attachment)}><Trash2 size={14} /></button>
        </li>
      {/each}
    </ul>
  {/if}
  <button class="drop" onclick={() => picker?.click()}><Paperclip size={14} />{uploading > 0 ? t('attachments.uploading', { count: uploading }) : t('attachments.add')}</button>
  <input bind:this={picker} class="visually-hidden" type="file" multiple tabindex="-1" aria-label={t('attachments.pick')} onchange={(event) => void attach(event.currentTarget.files).then(() => picker && (picker.value = ''))} />
</section>

{#if previewing}
  <AttachmentPreview {vault} attachment={previewing} ondownload={() => void download(previewing)} onclose={() => (previewId = null)} />
{/if}

<style>
  section {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
    width: 100%;
    border-radius: var(--radius-sm);
  }
  section.over {
    outline: 2px dashed var(--accent);
    outline-offset: 4px;
  }
  h3 {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    margin: var(--space-3) 0 0;
    color: var(--text-muted);
    font-size: var(--text-sm);
    font-weight: 600;
  }
  .count {
    padding: 0 var(--space-1);
    background: var(--bg-subtle);
    border-radius: var(--radius-sm);
    font-weight: 400;
  }
  ul {
    margin: 0;
    padding: 0;
    list-style: none;
  }
  li {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    min-height: var(--hit);
    color: var(--text-muted);
  }
  .name {
    flex: 1;
    min-width: 0;
    padding: 0;
    overflow: hidden;
    background: none;
    border: none;
    color: var(--text-body);
    text-align: left;
    text-overflow: ellipsis;
    white-space: nowrap;
    cursor: pointer;
  }
  .name:hover {
    color: var(--link);
    text-decoration: underline;
  }
  .size {
    flex: none;
    font-size: var(--text-sm);
  }
  .drop {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: var(--space-2);
    min-height: var(--hit);
    background: none;
    border: 1px dashed var(--border);
    border-radius: var(--radius-sm);
    color: var(--text-muted);
    cursor: pointer;
  }
  .drop:hover {
    background: var(--bg-hover);
    color: var(--text-body);
  }
</style>
