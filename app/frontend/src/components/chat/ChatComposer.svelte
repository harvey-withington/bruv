<script lang="ts">
  import { Send, Sparkles } from 'lucide-svelte'
  import { autoGrow } from '../../lib/actions'
  import type { ProjectChatContextLevel } from '../../lib/api/contract.gen'
  import { CONTEXT_LEVELS, chatPanel } from '../../lib/chat/panel.svelte'
  import type { ChatSession, SendOptions } from '../../lib/chat/session.svelte'
  import { t } from '../../lib/i18n'
  import { viewport } from '../../lib/viewport.svelte'

  // Where a message to the AI is typed. Enter sends and Shift+Enter is a
  // new line; on a phone Enter is a new line and the button sends. What is
  // typed is kept until it is sent. When the chat can't be used the field
  // stays, off, with a line saying what is missing.
  interface Props {
    session: ChatSession
    /** Why nothing can be sent; '' when it can. */
    blocked?: string
    onsend: (options: SendOptions) => void
  }
  let { session, blocked = '', onsend }: Props = $props()

  const id = $props.id()
  const project = $derived(session.ref.kind === 'project')
  const off = $derived(blocked !== '' || session.running || session.sending)
  const ready = $derived(!off && session.draft.trim() !== '')

  function send(populate = false): void {
    if (!ready) return
    onsend(project ? { contextLevel: chatPanel.contextLevel } : populate ? { populate: true } : {})
  }

  function onkeydown(event: KeyboardEvent): void {
    if (event.key !== 'Enter' || event.isComposing) return
    const submit = event.ctrlKey || event.metaKey || (!event.shiftKey && viewport.layout !== 'phone')
    if (!submit) return
    event.preventDefault()
    // The dialog or panel around the field has its own use for Enter.
    event.stopPropagation()
    send()
  }
</script>

<div class="composer">
  {#if blocked}
    <p class="form-hint" id="{id}-why">{blocked}</p>
  {/if}
  <textarea
    class="field"
    rows="1"
    aria-label={t('chat.compose.label')}
    aria-describedby={blocked ? `${id}-why` : undefined}
    placeholder={t(project ? 'chat.compose.placeholder_project' : 'chat.compose.placeholder_card')}
    disabled={blocked !== ''}
    bind:value={session.draft}
    use:autoGrow={session.draft}
    {onkeydown}
  ></textarea>
  <div class="row">
    {#if project}
      <label class="context">
        <span>{t('chat.context.label')}</span>
        <select class="field" value={chatPanel.contextLevel} title={t('chat.context.hint')} onchange={(event) => (chatPanel.contextLevel = event.currentTarget.value as ProjectChatContextLevel)}>
          {#each CONTEXT_LEVELS as level (level)}
            <option value={level}>{t(`chat.context.${level}`)}</option>
          {/each}
        </select>
      </label>
    {:else}
      <button class="btn" disabled={!ready} title={t('chat.populate_hint')} onclick={() => send(true)}><Sparkles size={14} />{t('chat.populate')}</button>
    {/if}
    <span class="grow"></span>
    <button class="btn primary" disabled={!ready} title={t('chat.send_hint')} onclick={() => send()}><Send size={14} />{t('chat.send')}</button>
  </div>
</div>

<style>
  .composer {
    display: grid;
    gap: var(--space-2);
    padding: var(--space-2) var(--space-3) var(--space-3);
    border-top: 1px solid var(--border);
  }
  .form-hint {
    margin: 0;
  }
  textarea {
    resize: none;
  }
  .row {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-2);
  }
  .grow {
    flex: 1;
  }
  .context {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    color: var(--text-muted);
    font-size: var(--text-sm);
  }
  .context select {
    width: auto;
  }
</style>
