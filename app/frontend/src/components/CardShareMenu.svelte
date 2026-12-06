<script lang="ts">
  import { Copy, Download, FileInput, FileJson, Share2 } from 'lucide-svelte'
  import { downloadText, fileStem, pickTextFile } from '../lib/download'
  import { t } from '../lib/i18n'
  import { errorMessage, showToast } from '../lib/toast.svelte'
  import { cardDocumentText, parseCardDocument } from '../lib/transfer/cardJson'
  import { cardToMarkdown } from '../lib/transfer/cardMarkdown'
  import { isMergeNoop } from '../lib/transfer/cardMerge'
  import { exportOpenCard, fileErrorKey, mergeIntoOpenCard } from '../lib/transfer/cardTransfer'
  import type { VaultStore } from '../lib/vault.svelte'
  import Popover from './Popover.svelte'
  import Spinner from './Spinner.svelte'

  // The open card's way out and back in: a copy of it as Markdown, to the
  // clipboard or a file; the card as a BRUV card file, attachments and
  // comments included; and a card file merged into this card. Writing a
  // card file reads every attachment and merging may upload some, so the
  // button shows that it is busy until either is done.
  interface Props {
    vault: VaultStore
  }
  let { vault }: Props = $props()

  let open = $state(false)
  let busy = $state(false)
  let button = $state<HTMLElement | null>(null)

  /** The open card's title as a file name. */
  const stem = (): string => fileStem(vault.card?.card.title ?? '', 'card')

  function markdown(): string | null {
    const card = vault.card?.card
    return card ? cardToMarkdown(card, vault.comments) : null
  }

  async function copyMarkdown(): Promise<void> {
    const text = markdown()
    if (text === null) return
    try {
      await navigator.clipboard.writeText(text)
      showToast(t('transfer.copy_done'), 'success')
    } catch (error) {
      showToast(t('transfer.copy_error', { error: errorMessage(error) }), 'error')
    }
  }

  function saveMarkdown(): void {
    const text = markdown()
    if (text === null) return
    downloadText(`${stem()}.md`, text, 'text/markdown;charset=utf-8')
    showToast(t('transfer.save_markdown_done'), 'success')
  }

  async function saveJson(): Promise<void> {
    try {
      const exported = await exportOpenCard(vault)
      if (!exported) return
      downloadText(`${stem()}.bruv-card.json`, cardDocumentText(exported), 'application/json;charset=utf-8')
      showToast(t('transfer.save_json_done'), 'success')
    } catch (error) {
      showToast(t('transfer.save_json_error', { error: errorMessage(error) }), 'error')
    }
  }

  async function merge(): Promise<void> {
    const text = await pickTextFile('.json,application/json')
    if (text === null) return
    const file = parseCardDocument(text)
    if (!file.ok) {
      showToast(t(file.error === 'trello' ? 'transfer.merge_trello' : fileErrorKey(file.error)), 'error')
      return
    }
    busy = true
    const outcome = await mergeIntoOpenCard(vault, file.document, { mergedSuffix: t('transfer.merged_suffix'), mergedHeading: t('transfer.merged_heading') })
    if (!outcome) return
    const { summary } = outcome
    if (isMergeNoop(summary) && outcome.attachmentsAdded + outcome.commentsAdded === 0) showToast(t('transfer.merge_nothing'), 'info')
    else showToast(t('transfer.merge_done', { merged: summary.blocksMerged + summary.blocksAdded, copies: summary.blocksCopied, items: summary.itemsAdded }), 'success')
    if (outcome.partial) showToast(t('transfer.merge_partial'), 'error')
  }

  /** Closes the menu and runs what was picked, busy for as long as the slow ones take. */
  async function run(action: () => void | Promise<void>, slow = false): Promise<void> {
    open = false
    busy = slow
    try {
      await action()
    } finally {
      busy = false
    }
  }
</script>

<button class="share" bind:this={button} disabled={busy} aria-haspopup="menu" aria-expanded={open} title={t(busy ? 'transfer.busy' : 'transfer.share_hint')} aria-label={t('transfer.share')} onclick={() => (open = !open)}>
  {#if busy}<Spinner />{:else}<Share2 size={14} />{/if}<span class="label">{t('transfer.share')}</span>
</button>

{#if open}
  <Popover anchor={button} label={t('transfer.share_hint')} role="menu" onclose={() => (open = false)}>
    <button class="menu-item" role="menuitem" onclick={() => void run(copyMarkdown)}><Copy size={14} />{t('transfer.copy_markdown')}</button>
    <button class="menu-item" role="menuitem" onclick={() => void run(saveMarkdown)}><Download size={14} />{t('transfer.save_markdown')}</button>
    <button class="menu-item" role="menuitem" onclick={() => void run(saveJson, true)}><FileJson size={14} />{t('transfer.save_json')}</button>
    <button class="menu-item" role="menuitem" onclick={() => void run(merge)}><FileInput size={14} />{t('transfer.merge')}</button>
  </Popover>
{/if}

<style>
  /* 1.0's footer button: muted text that lights up on hover. */
  .share {
    display: inline-flex;
    align-items: center;
    gap: 0.35rem;
    padding: 0.3rem 0.7rem;
    background: transparent;
    border: none;
    border-radius: 4px;
    color: var(--text-muted);
    font-size: 0.8rem;
    cursor: pointer;
  }
  .share:hover:not(:disabled),
  .share:focus-visible {
    background: var(--bg-elevated);
    color: var(--text-primary);
  }
  .share:disabled {
    cursor: default;
  }
</style>
