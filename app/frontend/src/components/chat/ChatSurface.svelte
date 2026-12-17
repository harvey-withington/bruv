<script lang="ts">
  import type { ChatRef } from '../../lib/api/contract.gen'
  import { chatEngine } from '../../lib/chat/engine.svelte'
  import { devicePreferences } from '../../lib/devicePreferences.svelte'
  import { t } from '../../lib/i18n'
  import { session } from '../../lib/session.svelte'
  import type { VaultStore } from '../../lib/vault.svelte'
  import ChatPanel from './ChatPanel.svelte'
  import UncliChat from './UncliChat.svelte'

  // A card's or a project's chat, on the engine this device chose
  // (lib/chat/engine): BRUV's own (ChatPanel), or a CLI of this computer
  // through UNCLI (UncliChat). A device that chose UNCLI but can't run it
  // now has BRUV's own, with a line saying why.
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
    void chatEngine.load(session.shell, devicePreferences.value)
  })
  const choice = $derived(chatEngine.choice)
</script>

{#if choice.engine === 'pending'}
  <p class="pending">{t('common.loading')}</p>
{:else if choice.engine === 'uncli' && session.shell}
  <UncliChat {vault} {chat} shell={session.shell} local={choice.local} {title} {about} runsOn={devicePreferences.value?.uncli_runs_on ?? null} {onclose} {closeLabel} />
{:else}
  <div class="chat-surface">
    {#if choice.engine === 'builtin' && choice.fallback}
      <p class="fallback" role="status">{t(`uncli.fallback.${choice.fallback}`, { account: choice.detail, error: choice.detail })}</p>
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
