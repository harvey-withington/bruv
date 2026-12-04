<script lang="ts">
  import { FolderOpen, Play } from 'lucide-svelte'
  import type { Workspace } from '../../lib/api/contract.gen'
  import { t } from '../../lib/i18n'
  import type { VaultStore } from '../../lib/vault.svelte'
  import { publishState } from '../../lib/workspace/publish'
  import DraftField from '../DraftField.svelte'
  import Toggle from '../Toggle.svelte'

  // A workspace's settings: the command that opens it in the program the
  // work is really done in, and whether what BRUV writes is committed.
  // Opening the folder and running the command are for the device, which
  // this version cannot yet ask: they stay, disabled, and say so.
  interface Props {
    vault: VaultStore
    workspace: Workspace
  }
  let { vault, workspace }: Props = $props()

  const published = $derived(publishState(workspace.git_serve) === 'ready')
  const presets = $derived.by(() => {
    const obsidian = { id: 'obsidian', command: `obsidian://open?path=${encodeURIComponent(workspace.origin.url ?? '')}` }
    const rest = [
      { id: 'vscode', command: 'code .' },
      { id: 'terminal', command: 'wt -d .' },
    ]
    return workspace.adapter === 'obsidian-vault' ? [obsidian, ...rest] : [...rest, obsidian]
  })

  const setCommand = (command: string) => void vault.workspaces.update({ launch_command: command })
</script>

<div class="form">
  <span class="form-label">{t('workspace.settings.launch')}</span>
  <DraftField value={workspace.launch_command ?? ''} label={t('workspace.settings.launch')} placeholder={t('workspace.settings.launch_placeholder')} oncommit={setCommand} />
  <p class="form-hint">{t('workspace.settings.launch_hint')}</p>
  {#if !workspace.launch_command}
    <div class="presets" role="group" aria-label={t('workspace.settings.presets')}>
      {#each presets as preset (preset.id)}
        <button class="btn" title={preset.command} onclick={() => setCommand(preset.command)}>{t(`workspace.settings.preset.${preset.id}`)}</button>
      {/each}
    </div>
  {/if}

  <div class="device">
    <button class="btn" disabled><FolderOpen size={14} />{t('workspace.device.open_folder')}</button>
    <button class="btn" disabled><Play size={14} />{t('workspace.device.launch')}</button>
  </div>
  <p class="form-hint">{t('workspace.device.unavailable')}</p>

  <span class="form-label">{t('workspace.settings.commit')}</span>
  <Toggle checked={workspace.commit_on_save === true} label={t('workspace.settings.commit')} text={t('workspace.settings.commit_text')} disabled={!published} onchange={(on) => void vault.workspaces.update({ commit_on_save: on })} />
  <p class="form-hint">{t(published ? 'workspace.settings.commit_hint' : 'workspace.settings.commit_needs_publishing')}</p>
</div>

<style>
  .presets,
  .device {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-2);
    margin-top: var(--space-1);
  }
</style>
