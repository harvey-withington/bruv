<script lang="ts">
  import type { CardDetail } from '../lib/api/contract.gen'
  import { cardSplit, MIN_PANE } from '../lib/cardSplit.svelte'
  import { chatPanel } from '../lib/chat/panel.svelte'
  import { cardTurnContext } from '../lib/chat/uncli'
  import { t } from '../lib/i18n'
  import type { VaultStore } from '../lib/vault.svelte'
  import { viewport } from '../lib/viewport.svelte'
  import ChatSurface from './chat/ChatSurface.svelte'
  import SlideOutPanel from './SlideOutPanel.svelte'
  import Splitter from './Splitter.svelte'

  // The open card's chat, sliding out beside it as 1.0's did. Its left edge
  // drags (or, focused, takes the arrow keys) to share the dialog's width
  // between the card and the chat. Its close button closes the card, as
  // 1.0's did; on a phone, where the chat takes the card's place, it goes
  // back to the card.
  interface Props {
    vault: VaultStore
    detail: CardDetail
    /** Closes the card. */
    onclose: () => void
  }
  let { vault, detail, onclose }: Props = $props()

  const phone = $derived(viewport.layout === 'phone')
  let pane = $state<HTMLElement | null>(null)
  const chat = $derived({ kind: 'card' as const, id: detail.card.id })
  const about = $derived(cardTurnContext({ ...detail.card, description: detail.card.description ?? '' }))
</script>

<SlideOutPanel width={phone ? null : cardSplit.chat}>
  {#if !phone}
    <Splitter
      label={t('card.chat_resize')}
      value={cardSplit.chat}
      min={MIN_PANE}
      max={cardSplit.maxChat}
      reversed
      at="0px"
      onresize={(width) => cardSplit.resizeChat(width)}
      ondrag={(x) => pane && cardSplit.resizeChat(pane.getBoundingClientRect().right - x)}
      onkeep={() => cardSplit.keep()}
    />
  {/if}
  <div class="chat" bind:this={pane}>
    {#if phone}
      <ChatSurface {vault} {chat} title={detail.card.title} {about} onclose={() => chatPanel.toggleCard()} />
    {:else}
      <ChatSurface {vault} {chat} title={detail.card.title} {about} closeLabel={t('card.close')} {onclose} />
    {/if}
  </div>
</SlideOutPanel>

<style>
  .chat {
    display: flex;
    flex: 1;
    flex-direction: column;
    min-height: 0;
    border-left: 1px solid var(--border-muted);
  }
</style>
