<script lang="ts">
  import type { AgentEditor } from '../../lib/agents/agents.svelte'
  import { channelsOf, toggled } from '../../lib/agents/config'
  import type { AgentOptions } from '../../lib/api/contract.gen'
  import { autoGrow } from '../../lib/actions'
  import { t } from '../../lib/i18n'
  import { ai } from '../../lib/llm/ai.svelte'
  import ModelChoiceSelect from '../ai/ModelChoiceSelect.svelte'
  import Toggle from '../Toggle.svelte'

  // What the agent is for: whether it runs at all, its goal, the model it
  // runs on, and when and where it tells the user how a run went.
  interface Props {
    editor: AgentEditor
    /** What the settings may be chosen from; null until it is read. */
    options: AgentOptions | null
  }
  let { editor, options }: Props = $props()

  const draft = $derived(editor.draft)
  const channels = $derived(channelsOf(draft.notify_channel))
</script>

<div class="form">
  <Toggle checked={draft.enabled} label={t('agent.enabled')} text={t('agent.enabled')} onchange={(on) => (editor.draft.enabled = on)} />
  <p class="form-hint">{t('agent.enabled_hint')}</p>

  <label class="form-label" for="agent-goal">{t('agent.goal')}</label>
  <textarea id="agent-goal" class="field" rows="4" placeholder={t('agent.goal_placeholder')} bind:value={editor.draft.goal} use:autoGrow={draft.goal}></textarea>
  <p class="form-hint">{t('agent.goal_hint')}</p>

  <span class="form-label">{t('agent.model')}</span>
  <ModelChoiceSelect value={draft.llm ?? ''} routing={ai.routing} providers={ai.providers} label={t('agent.model')} inheritLabel={t('agent.model_default')} onchange={(ref) => (editor.draft.llm = ref)} />
  <p class="form-hint">{t('agent.model_hint')}</p>

  <fieldset>
    <legend class="form-label">{t('agent.notify_on')}</legend>
    {#each options?.notify_on ?? [] as trigger (trigger)}
      <label class="check"><input type="checkbox" checked={(draft.notify_on ?? []).includes(trigger)} onchange={(event) => (editor.draft.notify_on = toggled(draft.notify_on ?? [], trigger, event.currentTarget.checked))} />{t(`agent.notify.${trigger}`)}</label>
    {/each}
  </fieldset>
  <fieldset>
    <legend class="form-label">{t('agent.notify_channels')}</legend>
    <label class="check"><input type="checkbox" checked disabled />{t('agent.channel.in_app')}</label>
    {#each options?.notify_channels ?? [] as channel (channel)}
      <label class="check"><input type="checkbox" checked={channels.includes(channel)} onchange={(event) => (editor.draft.notify_channel = toggled(channels, channel, event.currentTarget.checked).join(','))} />{t(`agent.channel.${channel}`)}</label>
    {/each}
  </fieldset>
  <p class="form-hint">{t('agent.notify_hint')}</p>
</div>

<style>
  fieldset {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-1) var(--space-4);
    margin: 0;
    padding: 0;
    border: none;
  }
  legend {
    width: 100%;
    padding: 0;
  }
  .check {
    display: inline-flex;
    align-items: center;
    gap: var(--space-2);
    min-height: var(--hit);
  }
</style>
