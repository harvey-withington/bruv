<script lang="ts">
  import { Download, Trash2 } from 'lucide-svelte'
  import type { AgentEditor } from '../../lib/agents/agents.svelte'
  import { askConfirm } from '../../lib/confirm.svelte'
  import { downloadText, fileStem } from '../../lib/download'
  import { t } from '../../lib/i18n'
  import { errorMessage, showToast } from '../../lib/toast.svelte'
  import AgentRunRow from './AgentRunRow.svelte'

  // What the agent has done: its runs, the latest first, to read, save as
  // a file, or clear.
  interface Props {
    editor: AgentEditor
    cardTitle: string
  }
  let { editor, cardTitle }: Props = $props()

  const runs = $derived(editor.agent?.runs ?? [])

  function save(): void {
    downloadText(`${fileStem(cardTitle, 'agent')}-runs.json`, JSON.stringify(runs, null, 2))
  }

  async function clear(): Promise<void> {
    const sure = await askConfirm({ title: t('agent.runs.clear_title'), message: t('agent.runs.clear_message', { count: runs.length }), confirmLabel: t('agent.runs.clear'), danger: true })
    if (!sure) return
    try {
      await editor.clearHistory()
    } catch (error) {
      showToast(t('agent.error.clear', { error: errorMessage(error) }), 'error')
    }
  }
</script>

<div class="tools">
  <button class="btn" disabled={runs.length === 0} title={t(runs.length ? 'agent.runs.export_hint' : 'agent.runs.nothing')} onclick={save}><Download size={14} />{t('agent.runs.export')}</button>
  <button class="btn danger" disabled={runs.length === 0} title={t(runs.length ? 'agent.runs.clear_hint' : 'agent.runs.nothing')} onclick={() => void clear()}><Trash2 size={14} />{t('agent.runs.clear')}</button>
</div>
{#if runs.length === 0}
  <p class="empty-note">{t('agent.runs.empty')}</p>
{:else}
  <ul aria-label={t('agent.tab.runs')}>
    {#each runs as run (run.id)}
      <AgentRunRow {run} />
    {/each}
  </ul>
{/if}

<style>
  .tools {
    display: flex;
    justify-content: flex-end;
    gap: var(--space-2);
    margin-bottom: var(--space-2);
  }
  ul {
    margin: 0;
    padding: 0;
    list-style: none;
  }
</style>
