<script lang="ts">
  import { Trash2 } from 'lucide-svelte'
  import type { AgentEditor } from '../../lib/agents/agents.svelte'
  import { askConfirm } from '../../lib/confirm.svelte'
  import { t } from '../../lib/i18n'
  import { ai } from '../../lib/llm/ai.svelte'
  import { errorMessage, showToast } from '../../lib/toast.svelte'
  import type { VaultStore } from '../../lib/vault.svelte'
  import LoadError from '../LoadError.svelte'
  import Tabs from '../Tabs.svelte'
  import AgentLimits from './AgentLimits.svelte'
  import AgentRuns from './AgentRuns.svelte'
  import AgentSchedule from './AgentSchedule.svelte'
  import AgentSetup from './AgentSetup.svelte'
  import AgentStatusBar from './AgentStatusBar.svelte'
  import AgentToolPicker from './AgentToolPicker.svelte'

  // The open card's agent, on the card's Agent and Runs tabs as in 1.0: a
  // goal the AI works at on a schedule, with the tools it is given. The
  // settings are a draft until Save (the card asks before closing on
  // one); running, stopping and the history act on the agent as it was
  // last saved.
  interface Props {
    vault: VaultStore
    editor: AgentEditor
    cardTitle: string
    view: 'agent' | 'runs'
  }
  let { vault, editor, cardTitle, view }: Props = $props()

  type Step = 'setup' | 'schedule' | 'tools' | 'limits'
  const STEPS: readonly Step[] = ['setup', 'schedule', 'tools', 'limits']
  let step = $state<Step>('setup')

  void ai.ensure()

  async function save(): Promise<void> {
    try {
      await editor.save()
      showToast(t('agent.saved'), 'success')
    } catch (error) {
      showToast(t('agent.error.save', { error: errorMessage(error) }), 'error')
    }
  }

  async function remove(): Promise<void> {
    const sure = await askConfirm({ title: t('agent.remove_title'), message: t('agent.remove_message', { title: cardTitle }), confirmLabel: t('agent.remove'), danger: true })
    if (!sure) return
    try {
      await editor.remove()
      showToast(t('agent.removed'), 'success')
    } catch (error) {
      showToast(t('agent.error.remove', { error: errorMessage(error) }), 'error')
    }
  }
</script>

{#if editor.state === 'error'}
  <LoadError message={t('agent.error.load', { error: editor.error })} onretry={() => void editor.load()} />
{:else if editor.state !== 'ready' || !editor.agent}
  <p class="empty-note">{t('common.loading')}</p>
{:else if view === 'runs'}
  <AgentRuns {editor} {cardTitle} />
{:else}
  {@const exists = editor.agent.exists}
  <div class="agent">
    <AgentStatusBar {editor} />
    {#if ai.configured === false}
      <p class="form-warning" role="note">{t('agent.no_model')}</p>
    {/if}
    <Tabs tabs={STEPS.map((id) => ({ id, label: t(`agent.tab.${id}`) }))} active={step} label={t('agent.tabs')} onselect={(id) => (step = id as Step)} />
    <div class="pane" role="tabpanel" aria-label={t(`agent.tab.${step}`)}>
      {#if step === 'setup'}
        <AgentSetup {editor} options={vault.agents.options} />
      {:else if step === 'schedule'}
        <AgentSchedule {editor} preview={(schedule) => vault.agents.preview(schedule)} />
      {:else if step === 'tools'}
        <AgentToolPicker options={vault.agents.options?.tools ?? null} failure={vault.agents.optionsError} allowed={editor.draft.allowed_tools} onchange={(allowed) => (editor.draft.allowed_tools = allowed)} />
      {:else}
        <AgentLimits {editor} />
      {/if}
    </div>
    <div class="actions">
      <button class="btn danger" disabled={!exists || editor.running} title={t(!exists ? 'agent.remove_none' : editor.running ? 'agent.remove_running' : 'agent.remove_hint')} onclick={() => void remove()}><Trash2 size={14} />{t('agent.remove')}</button>
      <span class="unsaved" aria-live="polite">{editor.dirty ? t('agent.unsaved') : ''}</span>
      <button class="btn" disabled={!editor.dirty || editor.saving} onclick={() => editor.revert()}>{t('agent.revert')}</button>
      <button class="btn primary" disabled={!editor.dirty || editor.saving} onclick={() => void save()}>{t('common.save')}</button>
    </div>
  </div>
{/if}

<style>
  .agent {
    display: flex;
    flex-direction: column;
    gap: var(--space-3);
  }
  .pane {
    min-height: 18rem;
  }
  .actions {
    display: flex;
    align-items: center;
    gap: var(--space-2);
  }
  .unsaved {
    flex: 1;
    color: var(--text-muted);
    font-size: var(--text-sm);
    text-align: right;
  }
</style>
