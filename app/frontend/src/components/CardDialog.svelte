<script lang="ts">
  import { ClipboardList, History, Timer } from 'lucide-svelte'
  import { untrack } from 'svelte'
  import type { CardDetail, PromotedProject } from '../lib/api/contract.gen'
  import { agentScreens } from '../lib/agents/dialog.svelte'
  import type { BlockType } from '../lib/blocks/kinds'
  import { newBlock } from '../lib/blocks/ops'
  import { chatPanel } from '../lib/chat/panel.svelte'
  import { askConfirm } from '../lib/confirm.svelte'
  import { t } from '../lib/i18n'
  import { offline } from '../lib/offline.svelte'
  import { route } from '../lib/route.svelte'
  import { viewport } from '../lib/viewport.svelte'
  import type { VaultStore } from '../lib/vault.svelte'
  import CardDetails from './CardDetails.svelte'
  import CardFooter from './CardFooter.svelte'
  import CardHeader from './CardHeader.svelte'
  import CardMetaPanel from './CardMetaPanel.svelte'
  import CardTabBar from './CardTabBar.svelte'
  import Dialog from './Dialog.svelte'
  import LoadError from './LoadError.svelte'
  import OfflineCardNotice from './OfflineCardNotice.svelte'
  import PinPanel from './PinPanel.svelte'
  import PromoteCardDialog from './PromoteCardDialog.svelte'
  import CardAgent from './agents/CardAgent.svelte'
  import SlideOutPanel from './SlideOutPanel.svelte'
  import ChatPanel from './chat/ChatPanel.svelte'

  // The open card, laid out as 1.0's: its type and title, where it is
  // pinned, the Details, Agent and Runs tabs, attachments and comments
  // below, and the footer; the chat about it opens to the right. Enter
  // commits an edit, Escape cancels it (and only then closes the card),
  // Ctrl+Enter commits and closes.
  interface Props {
    vault: VaultStore
    onclose: () => void
    /** A project was made of the card: go and show it. */
    onpromoted: (promoted: PromotedProject) => void
  }
  let { vault, onclose, onpromoted }: Props = $props()

  type Tab = 'details' | 'agent' | 'runs'
  let tab = $state<Tab>('details')
  /** The agent's tabs stay mounted once seen, so a draft survives a look at the details. */
  let agentSeen = $state(false)
  let renaming = $state(false)
  let freshBlockId = $state<string | null>(null)
  let promoting = $state(false)
  let touched = false

  const detail = $derived(vault.card)
  const cardId = $derived(detail?.card.id ?? null)
  /** Working offline: what needs the server (where the card is pinned, its type, agent, chat, sharing) is left out. */
  const away = $derived(offline.working)
  const fresh = $derived(detail !== null && vault.freshCardId === detail.card.id)
  const editor = $derived(vault.agents.editor)
  const chatting = $derived(chatPanel.card && !away)
  const phone = $derived(viewport.layout === 'phone')
  /** The chat beside the card, as wide as 1.0's. */
  const CHAT_WIDTH = 480

  // Each card opens on its details, its agent read so the tab can say whether it has one.
  $effect(() => {
    const id = cardId
    tab = 'details'
    agentSeen = false
    if (!id || away) return
    untrack(() => vault.agents.edit(id))
    return () => vault.agents.close()
  })

  // Asked for from the agents overview: the card opens on its agent, once it is the card on show.
  $effect(() => {
    if (agentScreens.card && !away && cardId !== null && cardId === route.card) {
      show('agent')
      agentScreens.closeCard()
    }
  })

  // A card just created opens with its title ready to type over.
  $effect(() => {
    if (fresh && !touched) renaming = true
  })

  function show(next: Tab): void {
    tab = next
    if (next !== 'details') agentSeen = true
  }

  function rename(title: string): void {
    renaming = false
    touched = true
    if (title) void vault.editCard({ title }, 'error.rename')
  }

  // Escape on a new card nobody typed into means it was not wanted.
  // Leaving the title as it is (a click on the description, say) keeps it.
  function cancelRename(escaped: boolean): void {
    renaming = false
    if (escaped && fresh && !touched) void discard()
    touched = true
  }

  function describe(description: string): void {
    touched = true
    void vault.editCard({ description })
  }

  function addBlock(type: BlockType): void {
    const block = newBlock(type, t(`block.type.${type}`))
    touched = true
    freshBlockId = block.id
    show('details')
    void vault.editBlocks((blocks) => [...blocks, block], 'error.create')
  }

  async function discard(): Promise<void> {
    const id = detail?.card.id
    if (!id) return
    leave()
    await vault.attempt('error.delete', (api) => api.deleteCard(id))
  }

  async function remove(current: CardDetail): Promise<void> {
    const sure = await askConfirm({ title: t('card.delete_title'), message: t('card.delete_message', { title: current.card.title }), confirmLabel: t('common.delete') })
    if (sure) await discard()
  }

  /** What was typed into the agent and not saved is not thrown away without asking. */
  async function close(): Promise<void> {
    if (editor?.dirty && !(await askConfirm({ title: t('agent.discard_title'), message: t('agent.discard_message'), confirmLabel: t('agent.discard'), danger: true }))) return
    leave()
  }

  function leave(): void {
    vault.freshCardId = null
    onclose()
  }

  // Ctrl+Enter anywhere in the card closes it; an edit in progress has
  // already committed on the way (it is the layer above).
  function onenter(event: KeyboardEvent): boolean | void {
    if (!(event.ctrlKey || event.metaKey)) return false
    void close()
  }

  const tabs = $derived([
    { id: 'details', label: t('card.tab.details'), icon: ClipboardList },
    { id: 'agent', label: t('card.tab.agent'), icon: Timer, dot: editor?.running ? ('running' as const) : editor?.agent?.exists ? ('set' as const) : undefined },
    { id: 'runs', label: t('card.tab.runs'), icon: History },
  ])
</script>

<Dialog title={detail?.card.title ?? t('card.title')} size="card" bare onclose={() => void close()} {onenter}>
  <div class="split" class:chatting>
    <div class="main">
      {#if vault.cardState === 'error'}
        <LoadError message={t('card.error', { error: vault.cardError })} onretry={leave} />
      {:else if !detail}
        <p class="loading">{t('common.loading')}</p>
      {:else}
        <CardHeader {vault} {detail} {renaming} onstartrename={() => (renaming = true)} onrename={rename} oncancelrename={cancelRename} onclose={() => void close()} />
        <OfflineCardNotice {vault} cardId={detail.card.id} />
        {#if !away}
          <PinPanel {vault} {detail} />
          <div class="tabs"><CardTabBar {tabs} active={tab} label={t('card.tabs')} onselect={(id) => show(id as Tab)} /></div>
          {#if agentSeen && editor}
            <div class="body" hidden={tab === 'details'} role="tabpanel" aria-label={t(`card.tab.${tab}`)}>
              <CardAgent {vault} {editor} cardTitle={detail.card.title} view={tab === 'runs' ? 'runs' : 'agent'} />
            </div>
          {/if}
        {/if}
        <div class="body" hidden={!away && tab !== 'details'}>
          <CardDetails {vault} {detail} {freshBlockId} ondescribe={describe} />
        </div>
        {#if away || tab === 'details'}
          {#key detail.card.id}
            <CardMetaPanel {vault} {detail} onaddblock={addBlock} />
          {/key}
        {/if}
        <CardFooter {vault} {detail} onpromote={() => (promoting = true)} ondelete={() => void remove(detail)} />
      {/if}
    </div>
    {#if chatting && detail}
      <!-- The chat's close button closes the card, as 1.0's did; on a phone, where the chat hides the card, it goes back to the card. -->
      <SlideOutPanel width={phone ? null : CHAT_WIDTH}>
        <div class="chat">
          {#if phone}
            <ChatPanel {vault} chat={{ kind: 'card', id: detail.card.id }} subject={detail.card.title} onclose={() => chatPanel.toggleCard()} />
          {:else}
            <ChatPanel {vault} chat={{ kind: 'card', id: detail.card.id }} subject={detail.card.title} closeLabel={t('card.close')} onclose={() => void close()} />
          {/if}
        </div>
      </SlideOutPanel>
    {/if}
  </div>
</Dialog>

{#if promoting && detail}
  <PromoteCardDialog
    {vault}
    card={detail.card}
    onclose={() => (promoting = false)}
    onpromoted={(promoted) => {
      promoting = false
      onpromoted(promoted)
    }}
  />
{/if}

<style>
  .split {
    display: flex;
    height: 100%;
    min-height: 0;
  }
  /* The card keeps its width; the chat slides out beside it and the dialog grows to hold both. */
  .main {
    display: flex;
    flex: 0 1 880px;
    flex-direction: column;
    width: 880px;
    min-width: 350px;
    overflow: hidden;
  }
  .chat {
    display: flex;
    flex: 1;
    flex-direction: column;
    min-height: 0;
    border-left: 1px solid var(--border-muted);
  }
  .loading {
    margin: 0;
    padding: 2rem;
    color: var(--text-muted);
    text-align: center;
  }
  .tabs {
    flex-shrink: 0;
    padding: 0 1.25rem;
    border-bottom: 1px solid var(--border-muted);
  }
  .body {
    position: relative;
    display: flex;
    flex: 1;
    flex-direction: column;
    gap: 0.75rem;
    min-height: 0;
    padding: 1rem 1.25rem;
    overflow-y: auto;
  }
  .body[hidden] {
    display: none;
  }
  /* On a phone there is no room for both: the chat takes the card's place until it is closed. */
  @media (max-width: 640px) {
    .main {
      flex: 1;
      width: auto;
      min-width: 0;
    }
    .split.chatting .main {
      display: none;
    }
  }
</style>
