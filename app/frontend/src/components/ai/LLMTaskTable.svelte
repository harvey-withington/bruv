<script lang="ts">
  import { t } from '../../lib/i18n'
  import { refLabel, TASKS } from '../../lib/llm/refs'
  import type { LLMSettings } from '../../lib/llm/settings.svelte'
  import ModelChoiceSelect from './ModelChoiceSelect.svelte'

  // Use for, as 1.0's: which model or router serves each AI task. A task
  // left on Default follows the Default row; that row left empty means the
  // first model there is. With no model yet there is nothing to choose.
  interface Props {
    llm: LLMSettings
  }
  let { llm }: Props = $props()

  const none = $derived(llm.routing.models.length === 0)
  const defaultLabel = $derived(refLabel(llm.routing.default, llm.routing, t('llm.use.first_model')))
</script>

{#if none}
  <p class="use-for-empty">{t('llm.use.empty')}</p>
{:else}
  <div class="use-for">
    <span class="use-for-label">{t('llm.use.default')}</span>
    <ModelChoiceSelect value={llm.routing.default ?? ''} routing={llm.routing} providers={llm.providers} label={t('llm.use.default')} inheritLabel={t('llm.use.first_model')} onchange={(ref) => void llm.setDefault(ref)} />
    <span class="use-for-hint">{t('llm.use.default_hint')}</span>
    {#each TASKS as task (task)}
      <span class="use-for-label">{t(`llm.task.${task}`)}</span>
      <ModelChoiceSelect
        value={llm.routing.tasks[task] ?? ''}
        routing={llm.routing}
        providers={llm.providers}
        label={t(`llm.task.${task}`)}
        inheritLabel={t('llm.use.inherit', { label: defaultLabel })}
        onchange={(ref) => void llm.setTask(task, ref)}
      />
      <span class="use-for-hint">{t(`llm.task_hint.${task}`)}</span>
    {/each}
  </div>
{/if}

<style>
  .use-for {
    display: grid;
    grid-template-columns: max-content minmax(0, 1fr);
    align-items: center;
    gap: 0.3rem 0.75rem;
  }
  .use-for-label {
    color: var(--text-secondary);
    font-size: 0.8rem;
    font-weight: 500;
  }
  .use-for-hint {
    grid-column: 2;
    margin-top: -0.15rem;
    margin-bottom: 0.3rem;
    color: var(--text-muted);
    font-size: 0.7rem;
  }
  .use-for-empty {
    margin: 0;
    color: var(--text-muted);
    font-size: 0.8rem;
    font-style: italic;
  }
</style>
