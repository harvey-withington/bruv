<script lang="ts">
  import type { AgentEditor } from '../../lib/agents/agents.svelte'
  import { DEFAULT_MAX_TURNS, DEFAULT_MIN_INTERVAL, DEFAULT_TOKEN_BUDGET, wholeNumber } from '../../lib/agents/config'
  import type { AgentConfig } from '../../lib/api/contract.gen'
  import { askConfirm } from '../../lib/confirm.svelte'
  import { t } from '../../lib/i18n'
  import { errorMessage, showToast } from '../../lib/toast.svelte'

  // 1.0's Safety & Limits stack: tokens and turns a run, how often it
  // runs, how it retries, and what it may spend before it is switched
  // off. An empty field is the default, shown as the placeholder.
  interface Props {
    editor: AgentEditor
  }
  let { editor }: Props = $props()

  type Limit = 'max_tokens_budget' | 'max_turns' | 'min_interval_minutes' | 'max_retries' | 'retry_backoff_minutes'
  const LIMITS: readonly { key: Limit; fallback: number; max?: number }[] = [
    { key: 'max_tokens_budget', fallback: DEFAULT_TOKEN_BUDGET },
    { key: 'max_turns', fallback: DEFAULT_MAX_TURNS, max: 100 },
    { key: 'min_interval_minutes', fallback: DEFAULT_MIN_INTERVAL },
    { key: 'max_retries', fallback: 0, max: 10 },
    { key: 'retry_backoff_minutes', fallback: DEFAULT_MIN_INTERVAL },
  ]

  const draft = $derived<AgentConfig>(editor.draft)
  const spent = $derived(editor.agent?.config.cost_spent_usd ?? 0)

  function setBudget(text: string): void {
    const value = Number(text)
    editor.draft.cost_budget_usd = Number.isFinite(value) && value > 0 ? value : 0
  }

  async function reset(): Promise<void> {
    if (!(await askConfirm({ message: t('agent.cost_reset_confirm') }))) return
    try {
      await editor.resetCost()
      showToast(t('agent.cost_reset_done'), 'success')
    } catch (error) {
      showToast(t('agent.error.cost_reset', { error: errorMessage(error) }), 'error')
    }
  }
</script>

<div class="safety-stack">
  {#each LIMITS as limit (limit.key)}
    <label class="safety-field">
      <span class="safety-label">{t(`agent.limit.${limit.key}`)}</span>
      <input class="agent-input" type="number" min="0" max={limit.max} step={limit.key === 'max_tokens_budget' ? 1000 : 1} placeholder={String(limit.fallback)} value={draft[limit.key] || ''} onchange={(event) => (editor.draft[limit.key] = wholeNumber(event.currentTarget.value))} />
      <span class="safety-hint">{t(`agent.limit_hint.${limit.key}`)}</span>
    </label>
  {/each}
  <div class="safety-field">
    <label class="safety-field">
      <span class="safety-label">{t('agent.cost_budget')}</span>
      <input class="agent-input" type="number" min="0" step="0.01" placeholder={(0).toFixed(2)} value={draft.cost_budget_usd || ''} onchange={(event) => setBudget(event.currentTarget.value)} />
      <span class="safety-hint">{t('agent.cost_budget_hint')}</span>
    </label>
    {#if spent > 0}
      <span class="cost-spent-row">
        <span class="cost-spent-label">{t('agent.cost_spent', { cost: `$${spent.toFixed(4)}` })}</span>
        <button type="button" class="cost-reset-btn" onclick={() => void reset()}>{t('agent.cost_reset')}</button>
      </span>
    {/if}
  </div>
</div>

<style>
  .safety-stack {
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
  }
  .safety-field {
    display: flex;
    flex-direction: column;
    gap: 0.2rem;
  }
  .safety-label {
    color: var(--text-body);
    font-size: 0.7rem;
    font-weight: 500;
  }
  .safety-hint {
    color: var(--text-muted);
    font-size: 0.6rem;
    line-height: 1.3;
  }
  .cost-spent-row {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    margin-top: 0.2rem;
  }
  .cost-spent-label {
    color: var(--text-body);
    font-family: monospace;
    font-size: 0.68rem;
  }
  .cost-reset-btn {
    padding: 0.1rem 0.4rem;
    background: var(--bg-surface);
    border: 1px solid var(--border-muted);
    border-radius: 4px;
    color: var(--text-body);
    font-size: 0.62rem;
    cursor: pointer;
    transition: border-color var(--duration-normal);
  }
  .cost-reset-btn:hover {
    border-color: var(--accent);
  }
</style>
