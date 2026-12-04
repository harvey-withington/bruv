<script lang="ts">
  import { Download } from 'lucide-svelte'
  import type { FileAttachment } from '../lib/api/contract.gen'
  import { fileKind } from '../lib/files'
  import { t } from '../lib/i18n'
  import type { VaultStore } from '../lib/vault.svelte'
  import Dialog from './Dialog.svelte'

  // One attachment, shown over the card: an image, video, sound, PDF or
  // web page in place, text as text. Anything else can only be downloaded.
  // A web page runs in a sandbox with no access to BRUV.
  interface Props {
    vault: VaultStore
    attachment: FileAttachment
    ondownload: () => void
    onclose: () => void
  }
  let { vault, attachment, ondownload, onclose }: Props = $props()

  const kind = $derived(fileKind(attachment.name, attachment.mime))
  // Loaded once per attachment; undefined while loading, null when it failed.
  let content = $state<{ url?: string; text?: string } | null | undefined>(undefined)

  $effect(() => {
    const { id } = attachment
    content = undefined
    if (kind === 'other') return
    let stale = false
    const load = kind === 'text' ? vault.attachmentText(id).then((text) => (text === undefined ? null : { text })) : vault.attachmentUrl(id).then((url) => (url === undefined ? null : { url }))
    void load.then((loaded) => {
      if (!stale) content = loaded
    })
    return () => {
      stale = true
    }
  })
</script>

<Dialog title={attachment.name} size="large" {onclose}>
  <div class="preview">
    {#if kind === 'other'}
      <p class="note">{t('attachments.no_preview')}</p>
    {:else if content === undefined}
      <p class="note">{t('common.loading')}</p>
    {:else if content === null}
      <p class="note" role="alert">{t('attachments.preview_failed')}</p>
    {:else if content.text !== undefined}
      <pre>{content.text}</pre>
    {:else if kind === 'image'}
      <img src={content.url} alt={attachment.name} />
    {:else if kind === 'video'}
      <!-- The empty track: a file the user attached comes with no captions. -->
      <video src={content.url} controls><track kind="captions" /></video>
    {:else if kind === 'audio'}
      <audio src={content.url} controls></audio>
    {:else if kind === 'pdf'}
      <iframe src={content.url} title={attachment.name}></iframe>
    {:else}
      <iframe src={content.url} title={attachment.name} sandbox="allow-scripts"></iframe>
    {/if}
  </div>
  {#snippet footer()}
    <button class="btn" onclick={ondownload}><Download size={14} />{t('attachments.download')}</button>
    <button class="btn primary" onclick={onclose}>{t('common.close')}</button>
  {/snippet}
</Dialog>

<style>
  .preview {
    display: grid;
    min-height: 240px;
    place-items: center;
  }
  .note {
    margin: 0;
    color: var(--text-muted);
  }
  img,
  video {
    max-width: 100%;
    max-height: 70vh;
    object-fit: contain;
  }
  iframe {
    width: 100%;
    height: 70vh;
    background: var(--bg-base);
    border: 1px solid var(--border-muted);
    border-radius: var(--radius-sm);
  }
  pre {
    width: 100%;
    max-height: 70vh;
    margin: 0;
    padding: var(--space-3);
    overflow: auto;
    background: var(--bg-subtle);
    border-radius: var(--radius-sm);
    font-family: var(--font-mono);
    font-size: var(--text-sm);
    white-space: pre-wrap;
    overflow-wrap: anywhere;
  }
</style>
