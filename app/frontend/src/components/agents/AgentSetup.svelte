<script lang="ts">
  import type { AgentEditor } from '../../lib/agents/agents.svelte'
  import { t } from '../../lib/i18n'
  import { ai } from '../../lib/llm/ai.svelte'
  import { refLabel } from '../../lib/llm/refs'
  import ModelChoiceSelect from '../ai/ModelChoiceSelect.svelte'

  // 1.0's first step: the agent's goal, and the model it runs on. Left on
  // Default, it runs on the model set for agent runs.
  interface Props {
    editor: AgentEditor
  }
  let { editor }: Props = $props()

  const inherited = $derived(t('llm.use.inherit', { label: refLabel(ai.routing.tasks.agent_run || ai.routing.default, ai.routing, t('llm.use.first_model')) }))
</script>

<div class="config-card">
  <label class="config-label" for="agent-goal">{t('agent.goal')}</label>
  <textarea id="agent-goal" class="agent-input" rows="8" placeholder={t('agent.goal_placeholder')} bind:value={editor.draft.goal}></textarea>
</div>

<div class="config-card">
  <span class="config-label">{t('agent.model')}</span>
  <ModelChoiceSelect value={editor.draft.llm ?? ''} routing={ai.routing} providers={ai.providers} label={t('agent.model')} inheritLabel={inherited} onchange={(ref) => (editor.draft.llm = ref)} />
</div>
