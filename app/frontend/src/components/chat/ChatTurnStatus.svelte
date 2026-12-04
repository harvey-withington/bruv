<script lang="ts">
  import { Square } from 'lucide-svelte'
  import type { ChatTurn } from '../../lib/api/contract.gen'
  import { elapsedText } from '../../lib/chat/labels'
  import { t } from '../../lib/i18n'
  import Spinner from '../Spinner.svelte'

  // The answer in progress: what has been written so far, how long it has
  // taken, how much of its budget it has used, and the way to stop it.
  interface Props {
    turn: ChatTurn
    onstop: () => void
  }
  let { turn, onstop }: Props = $props()

  let now = $state(Date.now())
  $effect(() => {
    const timer = setInterval(() => (now = Date.now()), 1000)
    return () => clearInterval(timer)
  })
</script>

<div class="turn" role="status" aria-label={t('chat.turn.title')}>
  {#if turn.text}
    <p class="text">{turn.text}</p>
  {/if}
  <div class="line">
    <Spinner size={14} />
    <span>{t(turn.call > 1 ? 'chat.turn.working' : 'chat.turn.thinking')}</span>
    <span class="meta">{elapsedText(turn.started_at, now)}</span>
    {#if turn.budget > 0}
      <span class="meta" class:over={turn.over_budget}>{t('chat.turn.budget', { used: turn.used.toLocaleString(), budget: turn.budget.toLocaleString() })}</span>
    {:else if turn.used > 0}
      <span class="meta">{t('chat.usage.tokens', { count: turn.used.toLocaleString() })}</span>
    {/if}
    <button class="btn stop" onclick={onstop}><Square size={12} />{t('chat.stop')}</button>
  </div>
</div>

<style>
  .turn {
    display: grid;
    gap: var(--space-1);
  }
  .text {
    margin: 0;
    padding: var(--space-2) var(--space-3);
    background: var(--bg-subtle);
    border: 1px solid var(--border);
    border-radius: 10px;
    overflow-wrap: anywhere;
    white-space: pre-wrap;
  }
  .line {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-2);
    color: var(--text-muted);
    font-size: var(--text-sm);
  }
  .meta.over {
    color: var(--warning);
  }
  .stop {
    margin-left: auto;
  }
</style>
