<script lang="ts">
  import { t } from '../../lib/i18n'
  import { refLabel, TASKS } from '../../lib/llm/refs'
  import type { LLMSettings } from '../../lib/llm/settings.svelte'
  import ModelChoiceSelect from './ModelChoiceSelect.svelte'

  // Use for: which model or router serves each kind of AI work. A task
  // left on Default follows the Default row; that row left empty means the
  // first model there is.
  interface Props {
    llm: LLMSettings
  }
  let { llm }: Props = $props()

  const none = $derived(llm.routing.models.length === 0)
  const defaultLabel = $derived(refLabel(llm.routing.default, llm.routing, t('llm.use.first_model')))
</script>

{#if none}
  <p class="form-hint">{t('llm.use.empty')}</p>
{/if}
<div class="rows">
  <div class="row">
    <div class="what">
      <span class="name">{t('llm.use.default')}</span>
      <span class="form-hint">{t('llm.use.default_hint')}</span>
    </div>
    <ModelChoiceSelect value={llm.routing.default ?? ''} routing={llm.routing} providers={llm.providers} label={t('llm.use.default')} inheritLabel={t('llm.use.first_model')} disabled={none} onchange={(ref) => void llm.setDefault(ref)} />
  </div>
  {#each TASKS as task (task)}
    <div class="row">
      <div class="what">
        <span class="name">{t(`llm.task.${task}`)}</span>
        <span class="form-hint">{t(`llm.task_hint.${task}`)}</span>
      </div>
      <ModelChoiceSelect
        value={llm.routing.tasks[task] ?? ''}
        routing={llm.routing}
        providers={llm.providers}
        label={t(`llm.task.${task}`)}
        inheritLabel={t('llm.use.inherit', { label: defaultLabel })}
        disabled={none}
        onchange={(ref) => void llm.setTask(task, ref)}
      />
    </div>
  {/each}
</div>

<style>
  .rows {
    display: grid;
    gap: var(--space-2);
    margin-top: var(--space-2);
  }
  .row {
    display: grid;
    grid-template-columns: minmax(0, 1fr) minmax(0, 14rem);
    align-items: center;
    gap: var(--space-3);
  }
  .what {
    display: grid;
  }
  .name {
    color: var(--text-body);
    font-weight: 500;
  }
  @media (max-width: 640px) {
    .row {
      grid-template-columns: minmax(0, 1fr);
      gap: var(--space-1);
    }
  }
</style>
