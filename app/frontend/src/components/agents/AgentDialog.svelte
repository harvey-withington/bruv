<script lang="ts">
  import { Trash2 } from 'lucide-svelte'
  import { onDestroy, untrack } from 'svelte'
  import type { AgentEditor } from '../../lib/agents/agents.svelte'
  import { askConfirm } from '../../lib/confirm.svelte'
  import { t } from '../../lib/i18n'
  import { ai } from '../../lib/llm/ai.svelte'
  import { errorMessage, showToast } from '../../lib/toast.svelte'
  import type { VaultStore } from '../../lib/vault.svelte'
  import Dialog from '../Dialog.svelte'
  import LoadError from '../LoadError.svelte'
  import Tabs from '../Tabs.svelte'
  import AgentLimits from './AgentLimits.svelte'
  import AgentRuns from './AgentRuns.svelte'
  import AgentSchedule from './AgentSchedule.svelte'
  import AgentSetup from './AgentSetup.svelte'
  import AgentStatusBar from './AgentStatusBar.svelte'
  import AgentToolPicker from './AgentToolPicker.svelte'

  // A card's agent: a goal the AI works at on a schedule, with the tools
  // it is given. The settings are a draft until Save; running, stopping
  // and the history act on the agent as it was last saved.
  interface Props {
    vault: VaultStore
    cardId: string
    cardTitle: string
    onclose: () => void
  }
  let { vault, cardId, cardTitle, onclose }: Props = $props()

  type TabId = 'setup' | 'schedule' | 'tools' | 'limits' | 'runs'
  const TABS: readonly TabId[] = ['setup', 'schedule', 'tools', 'limits', 'runs']
  let tab = $state<TabId>('setup')

  const editor: AgentEditor = untrack(() => vault.agents.edit(cardId))
  void ai.ensure()
  onDestroy(() => vault.agents.close())

  const tabs = $derived(TABS.map((id) => ({ id, label: id === 'runs' && editor.agent?.runs.length ? t('agent.tab.runs_count', { count: editor.agent.runs.length }) : t(`agent.tab.${id}`) })))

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

  /** What was typed and not saved is not thrown away without asking. */
  async function close(): Promise<void> {
    if (editor.dirty && !(await askConfirm({ title: t('agent.discard_title'), message: t('agent.discard_message'), confirmLabel: t('agent.discard'), danger: true }))) return
    onclose()
  }
</script>

<Dialog title={t('agent.title', { title: cardTitle })} size="large" onclose={() => void close()}>
  {#if editor.state === 'error'}
    <LoadError message={t('agent.error.load', { error: editor.error })} onretry={() => void editor.load()} />
  {:else if editor.state !== 'ready' || !editor.agent}
    <p class="empty-note">{t('common.loading')}</p>
  {:else}
    <div class="agent">
      <AgentStatusBar {editor} />
      {#if ai.configured === false}
        <p class="form-warning" role="note">{t('agent.no_model')}</p>
      {/if}
      <Tabs {tabs} active={tab} label={t('agent.tabs')} onselect={(id) => (tab = id as TabId)} />
      <div class="pane" role="tabpanel" aria-label={t(`agent.tab.${tab}`)}>
        {#if tab === 'setup'}
          <AgentSetup {editor} options={vault.agents.options} />
        {:else if tab === 'schedule'}
          <AgentSchedule {editor} preview={(schedule) => vault.agents.preview(schedule)} />
        {:else if tab === 'tools'}
          <AgentToolPicker options={vault.agents.options?.tools ?? null} failure={vault.agents.optionsError} allowed={editor.draft.allowed_tools} onchange={(allowed) => (editor.draft.allowed_tools = allowed)} />
        {:else if tab === 'limits'}
          <AgentLimits {editor} />
        {:else}
          <AgentRuns {editor} {cardTitle} />
        {/if}
      </div>
    </div>
  {/if}
  {#snippet footer()}
    {#if editor.state === 'ready' && editor.agent}
      {@const exists = editor.agent.exists}
      <button class="btn danger" disabled={!exists || editor.running} title={t(!exists ? 'agent.remove_none' : editor.running ? 'agent.remove_running' : 'agent.remove_hint')} onclick={() => void remove()}><Trash2 size={14} />{t('agent.remove')}</button>
      <span class="unsaved" aria-live="polite">{editor.dirty ? t('agent.unsaved') : ''}</span>
      <button class="btn" disabled={!editor.dirty || editor.saving} onclick={() => editor.revert()}>{t('agent.revert')}</button>
      <button class="btn primary" disabled={!editor.dirty || editor.saving} onclick={() => void save()}>{t('common.save')}</button>
    {/if}
  {/snippet}
</Dialog>

<style>
  .agent {
    display: flex;
    flex-direction: column;
    gap: var(--space-3);
  }
  .pane {
    min-height: 18rem;
  }
  .unsaved {
    flex: 1;
    color: var(--text-muted);
    font-size: var(--text-sm);
    text-align: right;
  }
</style>
