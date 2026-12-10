<script lang="ts">
  import { ChevronDown, ChevronRight, MessageSquare, Paperclip } from 'lucide-svelte'
  import type { CardDetail } from '../lib/api/contract.gen'
  import type { BlockType } from '../lib/blocks/kinds'
  import { t } from '../lib/i18n'
  import type { VaultStore } from '../lib/vault.svelte'
  import CardAttachments from './CardAttachments.svelte'
  import CardComments from './CardComments.svelte'
  import CardTabBar from './CardTabBar.svelte'
  import BlockPicker from './blocks/BlockPicker.svelte'

  // 1.0's strip between the card's body and its footer: the card's
  // attachments and comments on two tabs, folded away each time a card
  // opens, and the "Add a block" button riding on its top edge.
  interface Props {
    vault: VaultStore
    detail: CardDetail
    onaddblock: (type: BlockType) => void
  }
  let { vault, detail, onaddblock }: Props = $props()

  let folded = $state(true)
  let tab = $state<'attachments' | 'comments'>('attachments')

  const tabs = $derived([
    { id: 'attachments', label: t('attachments.title'), icon: Paperclip, count: detail.card.file_attachments?.length ?? 0 },
    { id: 'comments', label: t('comments.title'), icon: MessageSquare, count: vault.comments.length },
  ])

  function show(id: string): void {
    tab = id === 'comments' ? 'comments' : 'attachments'
    folded = false
  }
</script>

<div class="meta" class:folded>
  <div class="header">
    <button class="fold" title={t(folded ? 'card.meta_expand' : 'card.meta_collapse')} aria-label={t(folded ? 'card.meta_expand' : 'card.meta_collapse')} aria-expanded={!folded} onclick={() => (folded = !folded)}>
      {#if folded}<ChevronRight size={14} />{:else}<ChevronDown size={14} />{/if}
    </button>
    <CardTabBar {tabs} active={tab} label={t('card.meta_tabs')} onselect={show} />
    <div class="add"><BlockPicker onpick={onaddblock} /></div>
  </div>
  {#if !folded}
    <div class="content" role="tabpanel" aria-label={t(`${tab}.title`)}>
      {#if tab === 'attachments'}
        <CardAttachments {vault} {detail} />
      {:else}
        <CardComments {vault} />
      {/if}
    </div>
  {/if}
</div>

<style>
  .meta {
    position: relative;
    z-index: 1;
    display: flex;
    flex-direction: column;
    flex-shrink: 0;
    gap: 0.25rem;
    padding: 0.5rem 1.25rem 0.75rem;
    background: var(--bg-surface);
    border-top: 1px solid var(--border-muted);
    box-shadow: 0 -4px 12px var(--shadow);
  }
  .meta.folded {
    padding-bottom: 0.5rem;
  }
  .header {
    position: relative;
    display: flex;
    align-items: center;
    border-bottom: 1px solid var(--border-muted);
  }
  .fold {
    display: flex;
    flex-shrink: 0;
    align-items: center;
    justify-content: center;
    margin-right: 0.15rem;
    padding: 0.25rem;
    background: none;
    border: none;
    border-radius: 4px;
    color: var(--text-muted);
    line-height: 1;
    cursor: pointer;
    transition:
      background var(--duration-fast),
      color var(--duration-fast);
  }
  .fold:hover {
    background: var(--bg-elevated);
    color: var(--text-primary);
  }
  /* The button rides on the strip's top edge, as in 1.0, pinned to the
     right and out of the tabs' row, so on a phone it never pushes past the screen. */
  .add {
    position: absolute;
    top: -1.1rem;
    right: 0;
  }
  .content {
    display: flex;
    flex-direction: column;
    height: 12rem;
    min-height: 0;
    overflow-y: auto;
  }
</style>
