<script lang="ts">
  import type { ChatRef } from '../../lib/api/contract.gen'
  import { chatEngine } from '../../lib/chat/engine.svelte'
  import { runsOnFor } from '../../lib/chat/uncli'
  import { devicePreferences } from '../../lib/devicePreferences.svelte'
  import { t } from '../../lib/i18n'
  import { ai } from '../../lib/llm/ai.svelte'
  import { session } from '../../lib/session.svelte'
  import type { VaultStore } from '../../lib/vault.svelte'
  import ChatPanel from './ChatPanel.svelte'
  import UncliChat from './UncliChat.svelte'

  // A card's or a project's chat, on its engine (lib/chat/engine): BRUV's
  // own (ChatPanel), or a CLI through UNCLI (UncliChat): in the desktop
  // app this computer's or the server's, as the device chose; in a
  // browser the server's, when it offers it. A chat that should be on
  // UNCLI but can't now has BRUV's own, with a line saying why.
  interface Props {
    vault: VaultStore
    chat: ChatRef
    /** The chat's name, a new UNCLI session's title. */
    title: string
    /** What the chat is about, told to a CLI with each turn. */
    about: string
    onclose?: () => void
    closeLabel?: string
  }
  let { vault, chat, title, about, onclose, closeLabel }: Props = $props()

  $effect(() => {
    const shell = session.shell
    const server = session.server
    const reach = { url: session.serverUrl, token: session.token }
    if (shell) void chatEngine.loadDevice(shell, devicePreferences.value, server, reach)
    else if (server) void chatEngine.loadServer(server, reach)
  })
  const choice = $derived(chatEngine.choice)
  const onServer = $derived(choice.engine === 'uncli' && choice.place.host === 'server')
  // The server's choice of CLI for new chats, for a chat on its UNCLI.
  $effect(() => {
    if (onServer) void ai.ensure()
  })
</script>

<!-- A chat on the server's UNCLI waits for the server's choice of CLI, or its first session opens on UNCLI's default. -->
{#if choice.engine === 'pending' || (onServer && !ai.known)}
  <p class="pending">{t('common.loading')}</p>
{:else if choice.engine === 'uncli'}
  <UncliChat {vault} {chat} place={choice.place} {title} {about} runsOn={runsOnFor(chat.kind, choice.place.host === 'device' ? devicePreferences.value : ai.uncliChoice)} {onclose} {closeLabel} />
{:else}
  <div class="chat-surface">
    {#if choice.engine === 'builtin' && choice.fallback}
      <p class="fallback" role="status">{t(`uncli.fallback.${choice.host === 'server' ? 'server_' : ''}${choice.fallback}`, { account: choice.detail, error: choice.detail })}</p>
    {/if}
    <div class="panel"><ChatPanel {vault} {chat} {onclose} {closeLabel} /></div>
  </div>
{/if}

<style>
  .chat-surface {
    display: flex;
    flex-direction: column;
    height: 100%;
    min-height: 0;
  }
  .panel {
    flex: 1;
    min-height: 0;
  }
  .pending {
    margin: 1rem;
    color: var(--text-muted);
    font-size: 0.8rem;
  }
  .fallback {
    flex-shrink: 0;
    margin: 0;
    padding: 0.5rem 0.75rem;
    border-bottom: 1px solid var(--border-muted);
    background: var(--bg-elevated);
    color: var(--text-muted);
    font-size: 0.75rem;
    line-height: 1.4;
  }
</style>
