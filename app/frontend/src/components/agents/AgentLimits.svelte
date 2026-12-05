<script lang="ts">
  import type { AgentEditor } from '../../lib/agents/agents.svelte'
  import { DEFAULT_MAX_TURNS, DEFAULT_MIN_INTERVAL, DEFAULT_TOKEN_BUDGET, wholeNumber } from '../../lib/agents/config'
  import { costText } from '../../lib/agents/runs'
  import type { AgentConfig } from '../../lib/api/contract.gen'
  import { askConfirm } from '../../lib/confirm.svelte'
  import { t } from '../../lib/i18n'
  import { errorMessage, showToast } from '../../lib/toast.svelte'

  // How far the agent may go: turns and tokens a run, how often it runs,
  // how it retries, and what it may spend before it is switched off. An
  // empty field is the default, shown as the placeholder.
  interface Props {
    editor: AgentEditor
  }
  let { editor }: Props = $props()

  type Limit = 'max_turns' | 'max_tokens_budget' | 'min_interval_minutes' | 'max_retries' | 'retry_backoff_minutes'
  const LIMITS: readonly { key: Limit; fallback: number }[] = [
    { key: 'max_turns', fallback: DEFAULT_MAX_TURNS },
    { key: 'max_tokens_budget', fallback: DEFAULT_TOKEN_BUDGET },
    { key: 'min_interval_minutes', fallback: DEFAULT_MIN_INTERVAL },
    { key: 'max_retries', fallback: 0 },
    { key: 'retry_backoff_minutes', fallback: DEFAULT_MIN_INTERVAL },
  ]

  const draft = $derived<AgentConfig>(editor.draft)
  const spent = $derived(editor.agent?.config.cost_spent_usd ?? 0)

  function setBudget(text: string): void {
    const value = Number(text)
    editor.draft.cost_budget_usd = Number.isFinite(value) && value > 0 ? value : 0
  }

  async function reset(): Promise<void> {
    const sure = await askConfirm({ title: t('agent.cost_reset_title'), message: t('agent.cost_reset_message', { cost: costText(spent) }), confirmLabel: t('agent.cost_reset') })
    if (!sure) return
    try {
      await editor.resetCost()
    } catch (error) {
      showToast(t('agent.error.cost_reset', { error: errorMessage(error) }), 'error')
    }
  }
</script>

<div class="limits">
  {#each LIMITS as limit (limit.key)}
    <label class="form-label">
      {t(`agent.limit.${limit.key}`)}
      <input class="field" type="number" min="0" step="1" placeholder={String(limit.fallback)} value={draft[limit.key] || ''} onchange={(event) => (editor.draft[limit.key] = wholeNumber(event.currentTarget.value))} />
      <span class="form-hint">{t(`agent.limit_hint.${limit.key}`)}</span>
    </label>
  {/each}
  <label class="form-label">
    {t('agent.cost_budget')}
    <input class="field" type="number" min="0" step="0.01" placeholder={t('agent.cost_budget_none')} value={draft.cost_budget_usd || ''} onchange={(event) => setBudget(event.currentTarget.value)} />
    <span class="form-hint">{t('agent.cost_budget_hint')}</span>
  </label>
</div>
<div class="spent">
  <span>{t('agent.cost_spent', { cost: costText(spent) })}</span>
  <button class="btn" disabled={spent <= 0} title={t(spent > 0 ? 'agent.cost_reset_hint' : 'agent.cost_reset_nothing')} onclick={() => void reset()}>{t('agent.cost_reset')}</button>
</div>

<style>
  .limits {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(14rem, 1fr));
    gap: var(--space-2) var(--space-4);
  }
  label {
    display: grid;
    align-content: start;
    gap: var(--space-1);
  }
  .form-hint {
    font-weight: 400;
  }
  .spent {
    display: flex;
    align-items: center;
    gap: var(--space-3);
    margin-top: var(--space-4);
    padding-top: var(--space-3);
    border-top: 1px solid var(--border-muted);
  }
</style>
