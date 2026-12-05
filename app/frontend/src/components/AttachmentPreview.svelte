<script lang="ts">
  import { Download, X } from 'lucide-svelte'
  import type { FileAttachment } from '../lib/api/contract.gen'
  import { fileKind } from '../lib/files'
  import { t } from '../lib/i18n'
  import type { VaultStore } from '../lib/vault.svelte'
  import Dialog from './Dialog.svelte'
  import Spinner from './Spinner.svelte'

  // One attachment, shown over the card: an image, video, sound, PDF or
  // web page in place, text as text. Anything else can only be downloaded.
  // A web page runs in a sandbox with no access to BRUV. Laid out as 1.0's
  // preview: a header with the name and close, the file filling the rest.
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

<Dialog title={attachment.name} size="large" bare {onclose}>
  <div class="preview-modal">
    <header class="preview-header">
      <span class="preview-title" title={attachment.name}>{attachment.name}</span>
      <button class="preview-close-btn" title={t('common.close')} aria-label={t('common.close')} onclick={onclose}><X size={14} /></button>
    </header>
    <div class="preview-content">
      {#if kind === 'other'}
        <div class="preview-fallback">
          <p>{t('attachments.no_preview')}</p>
          <button class="btn" onclick={ondownload}><Download size={14} />{t('attachments.download_to_view')}</button>
        </div>
      {:else if content === undefined}
        <div class="preview-loader"><Spinner size={24} /><span>{t('attachments.preview_loading')}</span></div>
      {:else if content === null}
        <div class="preview-error-box"><p role="alert">{t('attachments.preview_failed')}</p></div>
      {:else if content.text !== undefined}
        <pre>{content.text}</pre>
      {:else if kind === 'image'}
        <div class="preview-image-container"><img src={content.url} alt={attachment.name} /></div>
      {:else if kind === 'video'}
        <!-- The empty track: a file the user attached comes with no captions. -->
        <div class="preview-image-container"><video src={content.url} controls><track kind="captions" /></video></div>
      {:else if kind === 'audio'}
        <div class="preview-loader"><audio src={content.url} controls></audio></div>
      {:else if kind === 'pdf'}
        <iframe src={content.url} title={attachment.name}></iframe>
      {:else}
        <iframe src={content.url} title={attachment.name} sandbox="allow-scripts"></iframe>
      {/if}
    </div>
  </div>
</Dialog>

<style>
  /* 1.0's attachment preview. */
  .preview-modal {
    display: flex;
    flex-direction: column;
    height: 85vh;
    max-height: 100%;
    overflow: hidden;
    border-radius: inherit;
  }
  .preview-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 0.75rem 1rem;
    background: var(--bg-elevated);
    border-bottom: 1px solid var(--border-muted);
  }
  .preview-title {
    max-width: 80%;
    overflow: hidden;
    color: var(--text-primary);
    font-size: 0.9rem;
    font-weight: 600;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .preview-close-btn {
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 0.25rem;
    background: none;
    border: none;
    border-radius: 4px;
    color: var(--text-muted);
    cursor: pointer;
    transition: background var(--duration-normal), color var(--duration-normal);
  }
  .preview-close-btn:hover {
    background: var(--bg-elevated);
    color: var(--text-primary);
  }
  .preview-content {
    position: relative;
    display: flex;
    flex: 1;
    flex-direction: column;
    min-height: 0;
    overflow: auto;
    background: var(--bg-surface);
  }
  .preview-loader,
  .preview-error-box,
  .preview-fallback {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 0.75rem;
    margin: auto;
    padding: 2rem;
    color: var(--text-secondary);
  }
  .preview-loader :global(.spinner) {
    color: var(--accent);
  }
  .preview-fallback p,
  .preview-error-box p {
    margin: 0;
  }
  .preview-error-box p {
    color: var(--danger);
    font-weight: 500;
  }
  .preview-image-container {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 100%;
    height: 100%;
    padding: 1rem;
  }
  .preview-image-container img,
  .preview-image-container video {
    max-width: 100%;
    max-height: 100%;
    object-fit: contain;
    border-radius: 4px;
    box-shadow: 0 4px 16px var(--shadow);
  }
  iframe {
    flex: 1;
    width: 100%;
    height: 100%;
    background: var(--on-color);
    border: none;
  }
  pre {
    margin: 0;
    padding: 1rem;
    color: var(--text-body);
    font-family: var(--font-mono);
    font-size: var(--text-sm);
    white-space: pre-wrap;
    overflow-wrap: anywhere;
  }
</style>
