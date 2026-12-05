<script lang="ts">
  import { BotMessageSquare, X } from 'lucide-svelte'
  import type { CardDetail } from '../lib/api/contract.gen'
  import { chatPanel } from '../lib/chat/panel.svelte'
  import { t } from '../lib/i18n'
  import { offline } from '../lib/offline.svelte'
  import type { VaultStore } from '../lib/vault.svelte'
  import CardTypePicker from './CardTypePicker.svelte'
  import InlineEdit from './InlineEdit.svelte'
  import OfflineMark from './OfflineMark.svelte'

  // The open card's top strip, as 1.0 had it: the type badge, the title
  // (click it to rename), and at the right the chat toggle and close.
  // With the chat open, the close button is the chat's, at the far right
  // of the dialog: there is only ever one. Working offline there is no
  // type or chat: both need the server. The strip is the dialog's title
  // bar: dragged where nothing is to be clicked (beside the title), it
  // moves the card.
  interface Props {
    vault: VaultStore
    detail: CardDetail
    renaming: boolean
    onstartrename: () => void
    onrename: (title: string) => void
    oncancelrename: (escaped: boolean) => void
    onclose: () => void
  }
  let { vault, detail, renaming, onstartrename, onrename, oncancelrename, onclose }: Props = $props()
</script>

<header>
  {#if !offline.working}<CardTypePicker {vault} {detail} />{/if}
  <OfflineMark cardId={detail.card.id} size={14} />
  <div class="title">
    {#if renaming}
      <InlineEdit value={detail.card.title} label={t('card.title')} oncommit={onrename} oncancel={oncancelrename} />
    {:else}
      <button class="name" title={t('card.edit_title')} onclick={onstartrename}>{detail.card.title}</button>
    {/if}
  </div>
  <div class="actions">
    {#if !offline.working}
      <button class="action" class:active={chatPanel.card} aria-pressed={chatPanel.card} title={t('card.toggle_chat')} aria-label={t('card.toggle_chat')} onclick={() => chatPanel.toggleCard()}><BotMessageSquare size={16} /></button>
    {/if}
    {#if !chatPanel.card || offline.working}
      <button class="action" title={t('card.close')} aria-label={t('card.close')} onclick={onclose}><X size={18} /></button>
    {/if}
  </div>
</header>

<style>
  header {
    display: flex;
    flex-shrink: 0;
    align-items: center;
    gap: 0.75rem;
    padding: 1rem 1.25rem;
    border-bottom: 1px solid var(--border-muted);
    cursor: grab;
  }
  .title {
    display: flex;
    flex: 1;
    min-width: 0;
  }
  .name {
    flex: 0 1 auto;
    min-width: 0;
    padding: 0;
    background: none;
    border: none;
    color: var(--text-primary);
    font-size: 1.1rem;
    font-weight: 600;
    line-height: 1.3;
    text-align: left;
    cursor: text;
  }
  .name:hover {
    color: var(--accent-light);
  }
  .title :global(.field) {
    padding: 0.3rem 0.5rem;
    background: var(--bg-elevated);
    font-size: 1.1rem;
    font-weight: 600;
  }
  .actions {
    display: flex;
    flex-shrink: 0;
    align-items: center;
    gap: 4px;
    align-self: flex-start;
    margin: -0.45rem -0.5rem 0 0;
  }
  .action {
    display: grid;
    place-items: center;
    padding: 0.25rem;
    background: none;
    border: none;
    border-radius: 4px;
    color: var(--text-muted);
    cursor: pointer;
  }
  .action:hover {
    color: var(--text-primary);
  }
  .action.active {
    color: var(--accent);
  }
  @media (max-width: 640px) {
    header {
      cursor: auto;
    }
  }
</style>
