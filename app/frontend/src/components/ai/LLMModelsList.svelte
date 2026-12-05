<script lang="ts">
  import { Plus, Search, TriangleAlert } from 'lucide-svelte'
  import { untrack } from 'svelte'
  import type { DiscoveredModel, LLMModel } from '../../lib/api/contract.gen'
  import { askConfirm } from '../../lib/confirm.svelte'
  import { t } from '../../lib/i18n'
  import { modelLabel } from '../../lib/llm/refs'
  import type { LLMSettings, ProviderDraft } from '../../lib/llm/settings.svelte'
  import AddRow from '../AddRow.svelte'
  import LLMModelRow from './LLMModelRow.svelte'
  import ModelDiscovery from './ModelDiscovery.svelte'

  // The models set up on one provider, as 1.0's: change, test and delete
  // each; ask the provider what it offers (Find models), or add one by
  // hand. A model has to have a name, so Add manually asks for it first.
  // The server answers Find models and Test from what it has, so they
  // save the AI providers and models first, as 1.0's did.
  interface Props {
    llm: LLMSettings
    account: ProviderDraft
    /** Open on Find models: the provider was only just added. */
    discover?: boolean
  }
  let { llm, account, discover = false }: Props = $props()

  let finding = $state(untrack(() => discover))
  let manual = $state(false)
  const models = $derived(llm.modelsOf(account.id))
  const example = $derived(llm.kind(account.fields.provider)?.default_model || t('llm.model.name_example'))

  async function remove(model: LLMModel): Promise<void> {
    const confirmed = await askConfirm({ title: t('llm.model.delete_title', { name: modelLabel(model) }), message: t('llm.model.delete_message'), confirmLabel: t('common.delete') })
    if (confirmed) llm.removeModel(model.id)
  }

  function addFound(found: DiscoveredModel[]): void {
    finding = false
    llm.addModels(
      account.id,
      found.map((model) => ({ name: model.id, label: model.label && model.label !== model.id ? model.label : undefined, tier: model.tier })),
    )
  }
</script>

<div class="models">
  <div class="models-title">{t('llm.model.title')}</div>
  {#if models.length === 0 && !finding}
    <div class="models-empty" role="status"><TriangleAlert size={14} /><span>{t('llm.model.empty')}</span></div>
  {/if}
  {#if models.length > 0}
    <ul>
      {#each models as model (model.id)}
        <LLMModelRow {model} test={llm.tests[model.id]} onchange={(patch) => llm.updateModel(model.id, patch)} ontest={() => void llm.testModel(model.id)} ondelete={() => void remove(model)} />
      {/each}
    </ul>
  {/if}

  {#if finding}
    <ModelDiscovery load={() => llm.discover(account)} existing={models.map((model) => model.name)} onadd={addFound} onclose={() => (finding = false)} />
  {:else if manual}
    <div class="by-name">
      <AddRow label={t('llm.model.add')} placeholder={t('llm.model.add_placeholder', { example })} singleLine onadd={(name) => { manual = false; llm.addModels(account.id, [{ name, tier: 'balanced' }]) }} />
      <button class="btn subtle" onclick={() => (manual = false)}>{t('common.cancel')}</button>
    </div>
  {:else}
    <div class="models-actions">
      <button class="btn" title={t('llm.discover.hint')} onclick={() => (finding = true)}><Search size={12} /> {t('llm.discover.title')}</button>
      <button class="btn subtle" onclick={() => (manual = true)}><Plus size={12} /> {t('llm.model.add')}</button>
    </div>
  {/if}
</div>

<style>
  .models {
    display: flex;
    flex-direction: column;
    gap: 0.4rem;
    padding-top: 0.5rem;
    border-top: 1px solid var(--border-muted);
  }
  .models-title {
    color: var(--text-secondary);
    font-size: 0.75rem;
    font-weight: 600;
  }
  .models-empty {
    display: flex;
    align-items: flex-start;
    gap: 0.4rem;
    padding: 0.45rem 0.55rem;
    background: color-mix(in srgb, var(--warning) 10%, transparent);
    border: 1px solid var(--warning-border);
    border-radius: 6px;
    color: var(--text-primary);
    font-size: 0.78rem;
  }
  .models-empty :global(svg) {
    flex-shrink: 0;
    margin-top: 1px;
    color: var(--warning);
  }
  ul {
    display: flex;
    flex-direction: column;
    gap: 0.4rem;
    margin: 0;
    padding: 0;
    list-style: none;
  }
  .models-actions,
  .by-name {
    display: flex;
    align-items: flex-start;
    gap: 0.4rem;
  }
  .by-name :global(.add-row) {
    flex: 1;
    min-width: 0;
  }
  .by-name :global(.field) {
    flex: 1;
    min-height: 0;
    padding: 0.3rem 0.45rem;
    border-radius: 5px;
    font-size: 0.8rem;
  }
  .btn {
    min-height: 0;
    padding: 0.35rem 0.75rem;
    border-radius: 6px;
    font-size: 0.78rem;
  }
  .btn.subtle {
    background: none;
    border-color: transparent;
    color: var(--text-muted);
  }
</style>
