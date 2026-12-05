<script lang="ts">
  import type { AgentEditor } from '../../lib/agents/agents.svelte'
  import { channelsOf, toggled } from '../../lib/agents/config'
  import type { AgentOptions } from '../../lib/api/contract.gen'
  import { t } from '../../lib/i18n'

  // 1.0's Notifications card: which channels besides the app tell the
  // user how a run went, and on which outcomes.
  interface Props {
    editor: AgentEditor
    /** What the settings may be chosen from; null until it is read. */
    options: AgentOptions | null
  }
  let { editor, options }: Props = $props()

  const draft = $derived(editor.draft)
  const channels = $derived(channelsOf(draft.notify_channel))
</script>

<div class="config-card">
  <div class="config-label">{t('agent.notifications')}</div>
  <div class="notify-row" role="group" aria-label={t('agent.notify_channel')}>
    <span class="notify-label">{t('agent.notify_channel')}</span>
    <div class="notify-checks">
      {#each options?.notify_channels ?? [] as channel (channel)}
        <label><input type="checkbox" checked={channels.includes(channel)} onchange={(event) => (editor.draft.notify_channel = toggled(channels, channel, event.currentTarget.checked).join(','))} />{t(`agent.channel.${channel}`)}</label>
      {/each}
    </div>
  </div>
  <div class="notify-row" role="group" aria-label={t('agent.notify_on')}>
    <span class="notify-label">{t('agent.notify_on')}</span>
    <div class="notify-checks">
      {#each options?.notify_on ?? [] as trigger (trigger)}
        <label><input type="checkbox" checked={(draft.notify_on ?? []).includes(trigger)} onchange={(event) => (editor.draft.notify_on = toggled(draft.notify_on ?? [], trigger, event.currentTarget.checked))} />{t(`agent.notify.${trigger}`)}</label>
      {/each}
    </div>
  </div>
</div>

<style>
  .notify-row {
    display: flex;
    align-items: center;
    gap: 0.5rem;
  }
  .notify-label {
    flex-shrink: 0;
    min-width: 4.5rem;
    color: var(--text-muted);
    font-size: 0.75rem;
  }
  .notify-checks {
    display: flex;
    gap: 0.6rem;
  }
  .notify-checks label {
    display: flex;
    align-items: center;
    gap: 0.2rem;
    color: var(--text-body);
    font-size: 0.75rem;
    cursor: pointer;
  }
</style>
