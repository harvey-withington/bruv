<script lang="ts">
  import { BotMessageSquare, X } from 'lucide-svelte'
  import type { ModelRef } from '../../lib/api/contract.gen'
  import { CONTEXT_LEVELS, chatPanel } from '../../lib/chat/panel.svelte'
  import { t } from '../../lib/i18n'
  import { ai } from '../../lib/llm/ai.svelte'
  import { refLabel } from '../../lib/llm/refs'
  import ModelChoiceSelect from '../ai/ModelChoiceSelect.svelte'

  // The top of a chat, as 1.0's: its title and how many messages it has,
  // in a project's chat how much of the board the AI is told, and the
  // model this chat uses as a chip. The close button is 2.0's, in a card's
  // chat only: the chat's own, or (an open card's chat) the card's. A
  // project's chat is closed from the side panel's tab bar, as 1.0's.
  interface Props {
    project: boolean
    count: number
    model: ModelRef
    /** The model can't be changed now. */
    locked: boolean
    onmodel: (model: ModelRef) => void
    onclose?: () => void
    closeLabel?: string
  }
  let { project, count, model, locked, onmodel, onclose, closeLabel }: Props = $props()

  // "Default · Opus": the model the chat follows when it has none of its own.
  const inherited = $derived.by(() => {
    const ref = ai.routing.tasks[project ? 'project_chat' : 'card_chat'] || ai.routing.default
    return t('chat.model.default', { label: refLabel(ref, ai.routing, t('chat.model.first')) })
  })
</script>

<div class="chat-header">
  <span class="chat-title"><BotMessageSquare size={15} /> {t(project ? 'chat.project_title' : 'chat.title')}{count > 0 ? ` (${count})` : ''}</span>
  {#if project}
    <div class="ctx-selector" role="group" aria-label={t('chat.context.label')}>
      <span class="ctx-selector-label">{t('chat.context.label')}</span>
      <div class="ctx-segments">
        {#each CONTEXT_LEVELS as level (level)}
          <button class="ctx-segment" class:active={chatPanel.contextLevel === level} aria-pressed={chatPanel.contextLevel === level} title={t(`chat.context.${level}_hint`)} onclick={() => (chatPanel.contextLevel = level)}>{t(`chat.context.${level}`)}</button>
        {/each}
      </div>
    </div>
  {/if}
  <div class="chat-model" title={t('chat.model.label')}>
    <ModelChoiceSelect value={model} routing={ai.routing} providers={ai.providers} label={t('chat.model.label')} inheritLabel={inherited} tiers variant="chip" disabled={locked} onchange={onmodel} />
  </div>
  {#if onclose}
    <button class="icon-btn" title={closeLabel ?? t('chat.close')} aria-label={closeLabel ?? t('chat.close')} onclick={onclose}><X size={16} /></button>
  {/if}
</div>

<style>
  .chat-header {
    display: flex;
    flex-shrink: 0;
    flex-wrap: wrap;
    align-items: center;
    gap: 0.5rem;
    padding: 0.65rem 0.75rem 0.65rem 1rem;
    border-bottom: 1px solid var(--border-muted);
  }
  .chat-title {
    display: flex;
    align-items: center;
    gap: 0.4rem;
    color: var(--text-strong);
    font-size: 0.82rem;
    font-weight: 600;
  }
  /* A card's chat: the chip takes the right edge. A project's: the context
     selector does, and the chip follows it. */
  .chat-title + .chat-model {
    margin-left: auto;
  }
  .chat-model {
    display: flex;
    min-width: 0;
  }
  .chat-model :global(select.field) {
    width: auto;
    max-width: 11rem;
    padding: 0.1rem 0.35rem;
    border: 1px solid var(--border-muted);
    border-radius: 999px;
    background: transparent;
    color: var(--text-muted);
    font-size: 0.7rem;
    text-overflow: ellipsis;
    cursor: pointer;
  }
  .chat-model :global(select.field:hover:not(:disabled)) {
    border-color: var(--border);
    color: var(--text-primary);
  }
  .chat-model :global(select.field:focus) {
    border-color: var(--accent);
    outline: none;
  }
  .chat-model :global(option),
  .chat-model :global(optgroup) {
    background-color: var(--bg-elevated);
    color: var(--text-primary);
  }
  .ctx-selector {
    display: flex;
    align-items: center;
    gap: 0.4rem;
    margin-left: auto;
  }
  .ctx-selector-label {
    color: var(--text-muted);
    font-size: 0.65rem;
    letter-spacing: 0.04em;
    text-transform: uppercase;
  }
  .ctx-segments {
    display: inline-flex;
    overflow: hidden;
    border: 1px solid var(--border);
    border-radius: 4px;
    background: var(--bg-base);
  }
  .ctx-segment {
    padding: 3px 8px;
    border: none;
    border-right: 1px solid var(--border);
    background: none;
    color: var(--text-muted);
    font-size: 0.7rem;
    font-weight: 500;
    cursor: pointer;
    transition:
      background 0.12s,
      color 0.12s;
  }
  .ctx-segment:last-child {
    border-right: none;
  }
  .ctx-segment:hover:not(.active) {
    background: var(--bg-hover);
    color: var(--text-primary);
  }
  .ctx-segment.active {
    background: var(--accent);
    color: var(--on-color);
  }
</style>
