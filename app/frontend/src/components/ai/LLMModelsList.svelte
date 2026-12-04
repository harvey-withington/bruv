<script lang="ts">
  import { Search } from 'lucide-svelte'
  import { untrack } from 'svelte'
  import type { DiscoveredModel, LLMAccount, LLMModel } from '../../lib/api/contract.gen'
  import { askConfirm } from '../../lib/confirm.svelte'
  import { t } from '../../lib/i18n'
  import { modelLabel } from '../../lib/llm/refs'
  import type { LLMSettings } from '../../lib/llm/settings.svelte'
  import AddRow from '../AddRow.svelte'
  import LLMModelRow from './LLMModelRow.svelte'
  import ModelDiscovery from './ModelDiscovery.svelte'

  // The models set up on one provider: change, test and delete each; add
  // one by name, or ask the provider what it offers (Find models).
  interface Props {
    llm: LLMSettings
    account: LLMAccount
    /** Open on Find models: the provider was only just added. */
    discover?: boolean
  }
  let { llm, account, discover = false }: Props = $props()

  let finding = $state(untrack(() => discover))
  const models = $derived(llm.modelsOf(account.id))
  const example = $derived(llm.kind(account)?.default_model || t('llm.model.name_example'))

  async function remove(model: LLMModel): Promise<void> {
    const confirmed = await askConfirm({ title: t('llm.model.delete_title', { name: modelLabel(model) }), message: t('llm.model.delete_message'), confirmLabel: t('common.delete') })
    if (confirmed) void llm.removeModel(model.id)
  }

  function addFound(found: DiscoveredModel[]): void {
    finding = false
    void llm.addModels(
      account.id,
      found.map((model) => ({ name: model.id, label: model.label && model.label !== model.id ? model.label : undefined, tier: model.tier })),
    )
  }
</script>

<h4>{t('llm.model.title')}</h4>
{#if models.length === 0}
  <p class="form-warning" role="status">{t('llm.model.empty')}</p>
{:else}
  <ul>
    {#each models as model (model.id)}
      <LLMModelRow {model} test={llm.tests[model.id]} onchange={(patch) => void llm.updateModel(model.id, patch)} ontest={() => void llm.testModel(model.id)} ondelete={() => void remove(model)} />
    {/each}
  </ul>
{/if}

{#if finding}
  <ModelDiscovery load={() => llm.discover(account.id)} existing={models.map((model) => model.name)} onadd={addFound} onclose={() => (finding = false)} />
{:else}
  <div class="add">
    <button class="btn" title={t('llm.discover.hint')} onclick={() => (finding = true)}><Search size={14} />{t('llm.discover.title')}</button>
    <div class="by-name">
      <AddRow label={t('llm.model.add')} placeholder={t('llm.model.add_placeholder', { example })} singleLine onadd={(name) => void llm.addModels(account.id, [{ name, tier: 'balanced' }])} />
    </div>
  </div>
{/if}

<style>
  h4 {
    margin: var(--space-3) 0 var(--space-1);
    color: var(--text-secondary);
    font-size: var(--text-sm);
    font-weight: 600;
  }
  ul {
    display: grid;
    gap: var(--space-2);
    margin: 0 0 var(--space-2);
    padding: 0;
    list-style: none;
  }
  .add {
    display: flex;
    flex-wrap: wrap;
    align-items: flex-start;
    gap: var(--space-2);
  }
  .by-name {
    flex: 1 1 14rem;
    min-width: 0;
  }
  .by-name :global(.field) {
    flex: 1;
  }
</style>
