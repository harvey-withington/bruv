<script lang="ts">
  import { Download, Timer, Trash2 } from 'lucide-svelte'
  import type { AgentEditor } from '../../lib/agents/agents.svelte'
  import { askConfirm } from '../../lib/confirm.svelte'
  import { downloadText, fileStem } from '../../lib/download'
  import { t } from '../../lib/i18n'
  import { ai } from '../../lib/llm/ai.svelte'
  import { isCLIRef } from '../../lib/llm/refs'
  import { errorMessage, showToast } from '../../lib/toast.svelte'
  import type { VaultStore } from '../../lib/vault.svelte'
  import LoadError from '../LoadError.svelte'
  import AgentLimits from './AgentLimits.svelte'
  import AgentNotify from './AgentNotify.svelte'
  import AgentRuns from './AgentRuns.svelte'
  import AgentSchedule from './AgentSchedule.svelte'
  import AgentSetup from './AgentSetup.svelte'
  import AgentStatusBar from './AgentStatusBar.svelte'
  import AgentToolPicker from './AgentToolPicker.svelte'

  // The open card's agent, on the card's Agent and Runs tabs, laid out as
  // 1.0's Agent tab: the header, three numbered steps (Setup, Schedule,
  // Permissions), and Export history and Remove under them. The settings
  // are a draft until Save (the card asks before closing on one); running,
  // stopping and the history act on the agent as it was last saved.
  interface Props {
    vault: VaultStore
    editor: AgentEditor
    cardTitle: string
    view: 'agent' | 'runs'
  }
  let { vault, editor, cardTitle, view }: Props = $props()

  type Step = 'setup' | 'schedule' | 'tools'
  const STEPS: readonly Step[] = ['setup', 'schedule', 'tools']
  let step = $state<Step>('setup')

  void ai.ensure()

  function exportHistory(): void {
    downloadText(`${fileStem(cardTitle, 'agent')}-runs.json`, JSON.stringify(editor.agent?.runs ?? [], null, 2))
    showToast(t('agent.history_exported'), 'success')
  }

  async function remove(): Promise<void> {
    if (!(await askConfirm({ message: t('agent.remove_confirm'), danger: true }))) return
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
  <div class="agent-loading"><Timer size={24} strokeWidth={1.5} /><span>{t('common.loading')}</span></div>
{:else if view === 'runs'}
  <AgentRuns {editor} />
{:else}
  {@const exists = editor.agent.exists}
  <div class="agent-tab agent-form">
    <!-- An agent on a CLI needs no API model. -->
    {#if ai.configured === false && !isCLIRef(editor.draft.llm)}
      <p class="agent-banner" role="note">{t('agent.no_model')}</p>
    {/if}
    <AgentStatusBar {editor} />

    <div class="step-nav" role="tablist" aria-label={t('agent.tabs')}>
      {#each STEPS as id, index (id)}
        <button class="step-pill" class:active={step === id} role="tab" aria-selected={step === id} onclick={() => (step = id)}>
          <span class="step-num" aria-hidden="true">{index + 1}</span>
          <span class="step-label">{t(`agent.tab.${id}`)}</span>
        </button>
      {/each}
    </div>

    <div class="step-content" role="tabpanel" aria-label={t(`agent.tab.${step}`)}>
      {#if step === 'setup'}
        <AgentSetup {editor} clis={vault.agents.options?.clis ?? null} />
      {:else if step === 'schedule'}
        <AgentSchedule {editor} preview={(schedule) => vault.agents.preview(schedule)} />
      {:else}
        <div class="config-row">
          <div class="config-card perm-column">
            <div class="config-label">{t('agent.tools')}</div>
            <div class="perm-scroll">
              <AgentToolPicker options={vault.agents.options?.tools ?? null} failure={vault.agents.optionsError} allowed={editor.draft.allowed_tools} onchange={(allowed) => (editor.draft.allowed_tools = allowed)} />
            </div>
          </div>
          <div class="config-card perm-column">
            <div class="config-label">{t('agent.safety')}</div>
            <div class="perm-scroll"><AgentLimits {editor} /></div>
          </div>
        </div>
        <AgentNotify {editor} options={vault.agents.options} />
      {/if}
    </div>

    <div class="remove-row">
      <button class="export-btn" disabled={!exists} title={exists ? undefined : t('agent.remove_none')} onclick={exportHistory}><Download size={13} />{t('agent.export_history')}</button>
      <button class="remove-btn" disabled={!exists || editor.running} title={t(!exists ? 'agent.remove_none' : editor.running ? 'agent.remove_running' : 'agent.remove_hint')} onclick={() => void remove()}><Trash2 size={13} />{t('agent.remove')}</button>
    </div>
  </div>
{/if}

<style>
  .agent-loading {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 0.5rem;
    padding: 2rem;
    color: var(--text-muted);
  }
  .agent-tab {
    display: flex;
    flex-direction: column;
    gap: 0.75rem;
    padding: 1rem 1.25rem;
  }
  .agent-banner {
    margin: 0;
    padding: 0.5rem 0.75rem;
    background: color-mix(in srgb, var(--accent) 8%, var(--bg-elevated));
    border: 1px solid var(--border-muted);
    border-radius: 6px;
    color: var(--text-body);
    font-size: 0.8rem;
    line-height: 1.4;
  }
  .step-nav {
    display: flex;
    gap: 0.25rem;
  }
  .step-pill {
    display: flex;
    flex: 1;
    align-items: center;
    justify-content: center;
    gap: 0.35rem;
    padding: 0.3rem 0.75rem;
    background: none;
    border: 1px solid var(--border-muted);
    border-radius: 6px;
    color: var(--text-muted);
    font-size: 0.75rem;
    cursor: pointer;
    transition: all var(--duration-normal);
  }
  .step-pill:hover {
    border-color: var(--accent);
    color: var(--text-primary);
  }
  .step-pill.active {
    background: color-mix(in srgb, var(--accent) 12%, transparent);
    border-color: var(--accent);
    color: var(--accent);
  }
  .step-num {
    display: flex;
    flex-shrink: 0;
    align-items: center;
    justify-content: center;
    width: 18px;
    height: 18px;
    background: var(--border-muted);
    border-radius: 50%;
    color: var(--text-muted);
    font-size: 0.65rem;
    font-weight: 700;
  }
  .step-pill.active .step-num {
    background: var(--accent);
    color: var(--on-color);
  }
  .step-label {
    white-space: nowrap;
  }
  .perm-column {
    min-width: 0;
  }
  .perm-scroll {
    max-height: 30vh;
    overflow-y: auto;
  }
  .remove-row {
    display: flex;
    align-items: center;
    justify-content: flex-end;
    gap: 0.5rem;
    padding-top: 0.5rem;
    border-top: 1px solid var(--border-muted);
  }
  .export-btn,
  .remove-btn {
    display: flex;
    align-items: center;
    gap: 0.3rem;
    padding: 0.25rem 0.6rem;
    background: var(--bg-surface);
    border: 1px solid var(--border-muted);
    border-radius: 5px;
    color: var(--text-body);
    font-size: 0.73rem;
    cursor: pointer;
    transition: border-color var(--duration-normal), color var(--duration-normal);
  }
  .export-btn:hover {
    border-color: var(--accent);
    color: var(--accent);
  }
  .remove-btn {
    color: var(--danger);
  }
  .remove-btn:hover {
    border-color: var(--danger);
  }
  .export-btn:disabled,
  .remove-btn:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }
</style>
