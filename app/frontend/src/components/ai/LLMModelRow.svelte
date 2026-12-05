<script lang="ts">
  import { Trash2, Zap } from 'lucide-svelte'
  import type { LLMModel, ModelTier } from '../../lib/api/contract.gen'
  import { t } from '../../lib/i18n'
  import { modelLabel, TIERS } from '../../lib/llm/refs'
  import type { ModelTestResult } from '../../lib/llm/settings.svelte'
  import DraftField from '../DraftField.svelte'

  // One model set up on a provider: on or off, its label, the name the
  // provider knows it by, its tier, whether it takes tools, and a test
  // that sends it a small prompt.
  interface Props {
    model: LLMModel
    test?: ModelTestResult
    onchange: (patch: Partial<LLMModel>) => void
    ontest: () => void
    ondelete: () => void
  }
  let { model, test, onchange, ontest, ondelete }: Props = $props()

  const name = $derived(modelLabel(model))
  const running = $derived(test?.phase === 'running')
</script>

<li class="model-row" class:disabled={!model.enabled}>
  <div class="model-line">
    <input type="checkbox" checked={model.enabled} title={t('llm.model.enabled')} aria-label={t('llm.model.enabled_named', { name })} onchange={(event) => onchange({ enabled: event.currentTarget.checked })} />
    <div class="model-label"><DraftField value={model.label ?? ''} label={t('llm.model.label_named', { name: model.name })} placeholder={t('llm.model.label_placeholder')} oncommit={(label) => onchange({ label })} /></div>
    <!-- A model with no name can't be saved: an emptied name goes back to what it was. -->
    <div class="model-name"><DraftField value={model.name} label={t('llm.model.name_named', { name })} placeholder={t('llm.model.name_placeholder')} oncommit={(next) => next && onchange({ name: next })} /></div>
  </div>
  <div class="model-line">
    <select aria-label={t('llm.model.tier_named', { name })} title={t('llm.model.tier_hint')} value={model.tier} onchange={(event) => onchange({ tier: event.currentTarget.value as ModelTier })}>
      {#each TIERS as tier (tier)}
        <option value={tier}>{t(`llm.tier.${tier}`)}</option>
      {/each}
    </select>
    <label class="model-tools" title={t('llm.model.tools_hint')}>
      <input type="checkbox" checked={model.supports_tools} onchange={(event) => onchange({ supports_tools: event.currentTarget.checked })} />
      {t('llm.model.tools')}
    </label>
    <button class="btn subtle" disabled={running} title={t(running ? 'llm.model.testing' : 'llm.model.test_hint')} aria-label={t('llm.model.test_named', { name })} onclick={ontest}>
      <Zap size={12} /> {t(running ? 'llm.model.testing' : 'llm.model.test')}
    </button>
    <span class="test-result" class:ok={test?.phase === 'ok'} role="status">
      {#if test?.phase === 'ok'}
        {t('llm.model.test_ok', { model: test.model })}
      {:else if test?.phase === 'failed'}
        {t('llm.model.test_failed', { error: test.error })}
      {/if}
    </span>
    <button class="btn subtle model-delete" title={t('llm.model.delete_hint')} aria-label={t('llm.model.delete_named', { name })} onclick={ondelete}><Trash2 size={12} /> {t('common.delete')}</button>
  </div>
</li>

<style>
  .model-row {
    display: flex;
    flex-direction: column;
    gap: 0.3rem;
    padding: 0.4rem;
    background: var(--bg-surface);
    border: 1px solid var(--border-muted);
    border-radius: 6px;
  }
  .model-line {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 0.4rem;
  }
  .model-label {
    flex: 1 1 8rem;
    min-width: 0;
  }
  .model-name {
    flex: 1 1 10rem;
    min-width: 0;
  }
  .model-row.disabled .model-label,
  .model-row.disabled .model-name {
    opacity: 0.55;
  }
  .model-row :global(.field),
  select {
    width: 100%;
    min-height: 0;
    padding: 0.3rem 0.45rem;
    background: var(--bg-base);
    border: 1px solid var(--border);
    border-radius: 5px;
    color: var(--text-primary);
    font-size: 0.8rem;
    outline: none;
  }
  select {
    width: auto;
  }
  select:focus {
    border-color: var(--accent);
  }
  .model-name :global(.field) {
    font-family: monospace;
  }
  .model-tools {
    display: flex;
    align-items: center;
    gap: 0.25rem;
    color: var(--text-secondary);
    font-size: 0.75rem;
    cursor: pointer;
  }
  .model-tools input {
    margin: 0;
  }
  .test-result {
    color: var(--danger);
    font-size: 0.72rem;
    overflow-wrap: anywhere;
  }
  .test-result.ok {
    color: var(--success);
  }
  .test-result:empty {
    display: none;
  }
  .btn.subtle {
    min-height: 0;
    padding: 0.35rem 0.75rem;
    background: none;
    border-color: transparent;
    border-radius: 6px;
    color: var(--text-muted);
    font-size: 0.78rem;
  }
  .model-delete {
    margin-left: auto;
  }
  .model-delete:hover:not(:disabled) {
    color: var(--danger);
  }
</style>
