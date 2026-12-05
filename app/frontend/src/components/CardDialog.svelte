<script lang="ts">
  import { Bot, BotMessageSquare, FolderUp, Trash2 } from 'lucide-svelte'
  import type { CardDetail, PromotedProject } from '../lib/api/contract.gen'
  import { agentScreens } from '../lib/agents/dialog.svelte'
  import type { BlockType } from '../lib/blocks/kinds'
  import { newBlock } from '../lib/blocks/ops'
  import { chatPanel } from '../lib/chat/panel.svelte'
  import { askConfirm } from '../lib/confirm.svelte'
  import { isoToDateInput } from '../lib/dateTimeInput'
  import { t } from '../lib/i18n'
  import { offline } from '../lib/offline.svelte'
  import type { VaultStore } from '../lib/vault.svelte'
  import CardAttachments from './CardAttachments.svelte'
  import CardComments from './CardComments.svelte'
  import CardShareMenu from './CardShareMenu.svelte'
  import CardTypePicker from './CardTypePicker.svelte'
  import Dialog from './Dialog.svelte'
  import InlineEdit from './InlineEdit.svelte'
  import LoadError from './LoadError.svelte'
  import MarkdownField from './MarkdownField.svelte'
  import OfflineCardNotice from './OfflineCardNotice.svelte'
  import OfflineToggle from './OfflineToggle.svelte'
  import PinPanel from './PinPanel.svelte'
  import PromoteCardDialog from './PromoteCardDialog.svelte'
  import SaveIndicator from './SaveIndicator.svelte'
  import TagsField from './TagsField.svelte'
  import AgentDialog from './agents/AgentDialog.svelte'
  import ChatPanel from './chat/ChatPanel.svelte'
  import BlockPicker from './blocks/BlockPicker.svelte'
  import CardBlocks from './blocks/CardBlocks.svelte'

  // The open card: its title, its description and its blocks, all edited
  // in place. Enter commits, Escape cancels the edit (and only then closes
  // the card), Ctrl+Enter commits and closes.
  interface Props {
    vault: VaultStore
    onclose: () => void
    /** A project was made of the card: go and show it. */
    onpromoted: (promoted: PromotedProject) => void
  }
  let { vault, onclose, onpromoted }: Props = $props()

  let renaming = $state(false)
  let freshBlockId = $state<string | null>(null)
  let promoting = $state(false)
  let touched = false

  const detail = $derived(vault.card)
  /** Working offline: what needs the server (where the card is filed, its type, chat, agents, sharing) is left out. */
  const away = $derived(offline.working)
  const fresh = $derived(detail !== null && vault.freshCardId === detail.card.id)

  // A card just created opens with its title ready to type over.
  $effect(() => {
    if (fresh && !touched) renaming = true
  })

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

  /** The due date is a day; it is kept as that day's first moment, UTC. */
  function setDue(day: string): void {
    void vault.editCard({ due_date: day ? `${day}T00:00:00Z` : '' })
  }

  function addBlock(type: BlockType): void {
    const block = newBlock(type, t(`block.type.${type}`))
    touched = true
    freshBlockId = block.id
    void vault.editBlocks((blocks) => [...blocks, block], 'error.create')
  }

  async function discard(): Promise<void> {
    const id = detail?.card.id
    if (!id) return
    close()
    await vault.attempt('error.delete', (api) => api.deleteCard(id))
  }

  async function remove(current: CardDetail): Promise<void> {
    const sure = await askConfirm({ title: t('card.delete_title'), message: t('card.delete_message', { title: current.card.title }), confirmLabel: t('common.delete') })
    if (sure) await discard()
  }

  function close(): void {
    vault.freshCardId = null
    agentScreens.closeCard()
    onclose()
  }

  // Ctrl+Enter anywhere in the card closes it; an edit in progress has
  // already committed on the way (it is the layer above).
  function onenter(event: KeyboardEvent): boolean | void {
    if (!(event.ctrlKey || event.metaKey)) return false
    close()
  }
</script>

<Dialog title={detail?.card.title ?? t('card.title')} size={chatPanel.card ? 'wide' : 'large'} onclose={close} {onenter}>
  {#if vault.cardState === 'error'}
    <LoadError message={t('card.error', { error: vault.cardError })} onretry={close} />
  {:else if !detail}
    <p class="note">{t('common.loading')}</p>
  {:else}
    <div class="split" class:chatting={chatPanel.card}>
    <div class="card">
      {#if renaming}
        <InlineEdit value={detail.card.title} label={t('card.title')} oncommit={rename} oncancel={cancelRename} />
      {:else}
        <button class="title" title={t('card.edit_title')} onclick={() => (renaming = true)}>{detail.card.title}</button>
      {/if}

      <OfflineCardNotice {vault} cardId={detail.card.id} />
      {#if !away}<PinPanel {vault} {detail} />{/if}

      <div class="fields">
        <label>
          <span>{t('card.due')}</span>
          <input class="field" type="date" value={isoToDateInput(detail.card.due_date)} onchange={(event) => setDue(event.currentTarget.value)} />
        </label>
        <div class="tags">
          <span>{t('card.tags')}</span>
          <TagsField tags={detail.card.tags} projectTags={vault.view?.tags} tagColors={vault.tagColors} onchange={(tags) => void vault.editCard({ tags })} />
        </div>
      </div>

      <h3>{t('card.description')}</h3>
      <MarkdownField value={detail.card.description ?? ''} label={t('card.description')} placeholder={t('card.description_placeholder')} onsave={describe} />

      {#key detail.card.id}
        <CardBlocks {vault} {detail} {freshBlockId} />
      {/key}

      <CardAttachments {vault} {detail} />
      <CardComments {vault} />
    </div>
    {#if chatPanel.card}
      <div class="chat">
        <ChatPanel {vault} chat={{ kind: 'card', id: detail.card.id }} subject={detail.card.title} onclose={() => chatPanel.toggleCard()} />
      </div>
    {/if}
    </div>
  {/if}
  {#snippet heading()}
    {#if detail && !away}
      <CardTypePicker {vault} {detail} />
    {/if}
  {/snippet}
  {#snippet footer()}
    {#if detail}
      <BlockPicker onpick={addBlock} />
      <span class="created">{t('card.created', { date: detail.card.created_at.slice(0, 10) })}</span>
      <SaveIndicator saving={vault.cardSaving} />
      <OfflineToggle cardId={detail.card.id} title={detail.card.title} />
      {#if !away}
        <button class="icon-btn" aria-pressed={chatPanel.card} title={t('chat.open_card')} aria-label={t('chat.open_card')} onclick={() => chatPanel.toggleCard()}><BotMessageSquare size={16} /></button>
        <button class="icon-btn" title={t('agent.open')} aria-label={t('agent.open')} onclick={() => agentScreens.openCard()}><Bot size={16} /></button>
        <CardShareMenu {vault} />
        <button class="icon-btn" title={t('promote.open')} aria-label={t('promote.open')} onclick={() => (promoting = true)}><FolderUp size={16} /></button>
        <button class="btn danger" title={t('card.delete_hint')} onclick={() => void remove(detail)}><Trash2 size={14} />{t('common.delete')}</button>
      {/if}
    {/if}
  {/snippet}
</Dialog>

{#if agentScreens.card && detail}
  {#key detail.card.id}
    <AgentDialog {vault} cardId={detail.card.id} cardTitle={detail.card.title} onclose={() => agentScreens.closeCard()} />
  {/key}
{/if}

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
  .split.chatting {
    display: grid;
    grid-template-columns: minmax(0, 1fr) minmax(280px, 400px);
    gap: var(--space-4);
    align-items: start;
  }
  /* The chat stays in view while the card beside it scrolls. */
  .chat {
    position: sticky;
    top: 0;
    height: min(70vh, 680px);
    border: 1px solid var(--border);
    border-radius: var(--radius-sm);
  }
  @media (max-width: 600px) {
    /* No room for both: the chat takes the card's place until it is closed. */
    .split.chatting {
      display: block;
    }
    .split.chatting .card {
      display: none;
    }
    /* The footer has no room for the date beside its buttons. */
    .created {
      display: none;
    }
  }
  .note {
    margin: 0;
    color: var(--text-muted);
  }
  .card {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: var(--space-2);
  }
  .fields {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-2) var(--space-4);
    width: 100%;
  }
  .fields label,
  .tags {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    color: var(--text-muted);
    font-size: var(--text-sm);
  }
  .tags {
    flex: 1;
    min-width: 12rem;
  }
  .fields input {
    width: auto;
  }
  .title {
    width: 100%;
    padding: var(--space-1);
    background: none;
    border: 1px solid transparent;
    border-radius: var(--radius-sm);
    color: var(--text-primary);
    font-size: var(--text-lg);
    font-weight: 600;
    text-align: left;
    cursor: text;
  }
  .title:hover {
    border-color: var(--border);
  }
  h3 {
    margin: var(--space-3) 0 0;
    color: var(--text-muted);
    font-size: var(--text-sm);
    font-weight: 600;
  }
  .created {
    margin: 0 auto 0 var(--space-2);
    color: var(--text-muted);
    font-size: var(--text-sm);
  }
</style>
