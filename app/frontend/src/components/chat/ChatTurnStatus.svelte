<script lang="ts">
  import { Square, TriangleAlert } from 'lucide-svelte'
  import type { ChatTurn } from '../../lib/api/contract.gen'
  import { elapsedText } from '../../lib/chat/labels'
  import { t } from '../../lib/i18n'

  // The answer in progress, as 1.0's bubble: how long it has taken, the
  // tokens so far, a warning once it passes the budget, and Stop. What has
  // been written so far sits above it, as the answer will.
  interface Props {
    turn: ChatTurn
    /** Stop was pressed and the server has yet to end the turn. */
    stopping?: boolean
    onstop: () => void
  }
  let { turn, stopping = false, onstop }: Props = $props()

  let now = $state(Date.now())
  $effect(() => {
    const timer = setInterval(() => (now = Date.now()), 1000)
    return () => clearInterval(timer)
  })
</script>

{#if turn.text}
  <div class="written">{turn.text}</div>
{/if}
<div class="turn-status" role="status" aria-label={t('chat.thinking')}>
  <div class="turn-line">
    <span class="dots" aria-hidden="true"><span class="dot"></span><span class="dot"></span><span class="dot"></span></span>
    <span class="turn-meta">
      {elapsedText(turn.started_at, now)}
      {#if turn.used > 0}· {t('chat.turn_tokens', { count: turn.used.toLocaleString() })}{/if}
    </span>
    <button class="turn-stop" onclick={onstop} disabled={stopping} title={t('chat.stop_hint')}>
      <Square size={9} />
      {t(stopping ? 'chat.stopping' : 'chat.stop')}
    </button>
  </div>
  {#if turn.over_budget}
    <div class="turn-over">
      <TriangleAlert size={11} />
      {t('chat.turn_over_budget', { budget: turn.budget.toLocaleString() })}
    </div>
  {/if}
</div>

<style>
  .written {
    align-self: flex-start;
    max-width: 90%;
    padding: 6px 10px;
    border-radius: 8px;
    background: var(--bg-elevated);
    color: var(--text-primary);
    font-size: 0.85rem;
    line-height: 1.4;
    overflow-wrap: anywhere;
    white-space: pre-wrap;
  }
  .turn-status {
    align-self: flex-start;
    max-width: 85%;
    padding: 8px 12px;
    border-radius: 10px;
    background: var(--bg-elevated);
    color: var(--text-muted);
    font-size: 0.75rem;
  }
  .turn-line {
    display: flex;
    align-items: center;
    gap: 10px;
  }
  .dots {
    display: inline-flex;
    gap: 4px;
  }
  .dot {
    width: 6px;
    height: 6px;
    border-radius: 50%;
    background: var(--text-muted);
    animation: bounce 1.2s infinite;
  }
  .dot:nth-child(2) {
    animation-delay: 0.2s;
  }
  .dot:nth-child(3) {
    animation-delay: 0.4s;
  }
  @keyframes bounce {
    0%,
    60%,
    100% {
      transform: translateY(0);
      opacity: 0.4;
    }
    30% {
      transform: translateY(-4px);
      opacity: 1;
    }
  }
  .turn-meta {
    font-variant-numeric: tabular-nums;
  }
  .turn-stop {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    margin-left: auto;
    padding: 2px 8px;
    border: 1px solid var(--border);
    border-radius: 5px;
    background: none;
    color: var(--text-secondary);
    font-size: 0.7rem;
    cursor: pointer;
  }
  .turn-stop:hover:not(:disabled) {
    border-color: var(--danger-border);
    color: var(--danger-light);
  }
  .turn-stop:disabled {
    opacity: 0.6;
    cursor: default;
  }
  .turn-over {
    display: flex;
    align-items: center;
    gap: 5px;
    margin-top: 6px;
    color: var(--warning);
  }
</style>
