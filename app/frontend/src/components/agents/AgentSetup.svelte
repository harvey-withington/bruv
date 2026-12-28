<script lang="ts">
  import type { AgentEditor } from '../../lib/agents/agents.svelte'
  import { hasWebTool } from '../../lib/agents/tools'
  import type { AgentModelOption } from '../../lib/api/contract.gen'
  import { t } from '../../lib/i18n'
  import { ai } from '../../lib/llm/ai.svelte'
  import { isCLIRef, refLabel, type MoreChoices } from '../../lib/llm/refs'
  import ModelChoiceSelect from '../ai/ModelChoiceSelect.svelte'

  // 1.0's first step: the agent's goal, and the model it runs on. Left on
  // Default, it runs on the model set for agent runs. The server's CLIs
  // are among the choices when the AI settings allow agents on them.
  interface Props {
    editor: AgentEditor
    /** The CLIs it may run on (AgentOptions.clis); null while they are read. */
    clis: readonly AgentModelOption[] | null
  }
  let { editor, clis }: Props = $props()

  const inherited = $derived(t('llm.use.inherit', { label: refLabel(ai.routing.tasks.agent_run || ai.routing.default, ai.routing, t('llm.use.first_model')) }))
  const more = $derived<MoreChoices>({ label: t('agent.model_clis'), options: (clis ?? []).map((cli) => ({ value: cli.ref, label: cli.label })) })
  const onCLI = $derived(isCLIRef(editor.draft.llm))
  // Until the CLIs are read, a CLI chosen isn't called gone.
  const cli = $derived(onCLI ? (clis?.find((c) => c.ref === editor.draft.llm) ?? null) : null)
  const cliGone = $derived(onCLI && clis !== null && !cli)
  // It wouldn't start: the CLI has web tools of its own that can't be taken away.
  const needsWeb = $derived(!!cli?.needs_web && !hasWebTool(editor.draft.allowed_tools))
</script>

<div class="config-card">
  <label class="config-label" for="agent-goal">{t('agent.goal')}</label>
  <textarea id="agent-goal" class="agent-input" rows="8" placeholder={t('agent.goal_placeholder')} bind:value={editor.draft.goal}></textarea>
</div>

<div class="config-card">
  <span class="config-label">{t('agent.model')}</span>
  <ModelChoiceSelect value={editor.draft.llm ?? ''} routing={ai.routing} providers={ai.providers} label={t('agent.model')} inheritLabel={inherited} {more} onchange={(ref) => (editor.draft.llm = ref)} />
  {#if cliGone}
    <span class="model-hint warning" role="note">{t('agent.model_cli_gone')}</span>
  {:else if onCLI}
    {#if needsWeb}<span class="model-hint warning" role="note">{t('agent.model_cli_needs_web')}</span>{/if}
    {#if cli?.supports_tools === false}<span class="model-hint warning" role="note">{t('agent.model_cli_no_tools')}</span>{/if}
    <span class="model-hint">{t('agent.model_cli_hint')}</span>
  {:else if clis?.length === 0}
    <span class="model-hint">{t('agent.model_clis_off')}</span>
  {/if}
</div>

<style>
  .model-hint {
    display: block;
    margin-top: 0.4rem;
    color: var(--text-muted);
    font-size: 0.72rem;
    line-height: 1.35;
  }
  .warning {
    color: var(--warning);
  }
</style>
