<script lang="ts">
  import { Trash2, Zap } from 'lucide-svelte'
  import type { LLMModel, ModelTier } from '../../lib/api/contract.gen'
  import { t } from '../../lib/i18n'
  import { modelLabel, TIERS } from '../../lib/llm/refs'
  import type { ModelTestResult } from '../../lib/llm/settings.svelte'
  import DraftField from '../DraftField.svelte'
  import Spinner from '../Spinner.svelte'
  import Toggle from '../Toggle.svelte'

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

<li class="model" class:off={!model.enabled}>
  <div class="line">
    <Toggle checked={model.enabled} label={t('llm.model.enabled_named', { name })} onchange={(enabled) => onchange({ enabled })} />
    <div class="label"><DraftField value={model.label ?? ''} label={t('llm.model.label_named', { name: model.name })} placeholder={t('llm.model.label_placeholder')} oncommit={(label) => onchange({ label })} /></div>
    <!-- A model with no name can't be saved: an emptied name goes back to what it was. -->
    <div class="name"><DraftField value={model.name} label={t('llm.model.name_named', { name })} placeholder={t('llm.model.name_placeholder')} oncommit={(next) => next && onchange({ name: next })} /></div>
  </div>
  <div class="line">
    <select class="field" aria-label={t('llm.model.tier_named', { name })} title={t('llm.model.tier_hint')} value={model.tier} onchange={(event) => onchange({ tier: event.currentTarget.value as ModelTier })}>
      {#each TIERS as tier (tier)}
        <option value={tier}>{t(`llm.tier.${tier}`)}</option>
      {/each}
    </select>
    <label class="tools" title={t('llm.model.tools_hint')}>
      <input type="checkbox" checked={model.supports_tools} onchange={(event) => onchange({ supports_tools: event.currentTarget.checked })} />
      {t('llm.model.tools')}
    </label>
    <button class="btn" disabled={running} title={t(running ? 'llm.model.testing' : 'llm.model.test_hint')} aria-label={t('llm.model.test_named', { name })} onclick={ontest}>
      {#if running}<Spinner />{:else}<Zap size={14} />{/if}{t('llm.model.test')}
    </button>
    <span class="result" role="status">
      {#if test?.phase === 'ok'}
        <span class="ok">{t('llm.model.test_ok', { model: test.model })}</span>
      {:else if test?.phase === 'failed'}
        <span class="failed">{t('llm.model.test_failed', { error: test.error })}</span>
      {/if}
    </span>
    <button class="icon-btn danger" title={t('llm.model.delete_hint')} aria-label={t('llm.model.delete_named', { name })} onclick={ondelete}><Trash2 size={16} /></button>
  </div>
</li>

<style>
  .model {
    display: grid;
    gap: var(--space-1);
    padding: var(--space-2);
    background: var(--bg-elevated);
    border: 1px solid var(--border-muted);
    border-radius: var(--radius-sm);
  }
  .line {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-2);
  }
  .label,
  .name {
    flex: 1 1 9rem;
    min-width: 0;
  }
  .label :global(.field),
  .name :global(.field) {
    width: 100%;
  }
  .name :global(.field) {
    font-family: monospace;
  }
  .off .label,
  .off .name {
    opacity: 0.6;
  }
  .tools {
    display: inline-flex;
    align-items: center;
    gap: var(--space-1);
    min-height: var(--hit);
    cursor: pointer;
  }
  .tools input {
    margin: 0;
    accent-color: var(--accent);
  }
  .result {
    flex: 1 1 8rem;
    min-width: 0;
    font-size: var(--text-sm);
    overflow-wrap: anywhere;
  }
  .ok {
    color: var(--success);
  }
  .failed {
    color: var(--danger);
  }
</style>
