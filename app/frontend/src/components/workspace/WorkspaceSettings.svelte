<script lang="ts">
  import { FolderOpen, Play } from 'lucide-svelte'
  import type { Workspace } from '../../lib/api/contract.gen'
  import { t } from '../../lib/i18n'
  import { session } from '../../lib/session.svelte'
  import { thisComputer } from '../../lib/thisComputer.svelte'
  import type { VaultStore } from '../../lib/vault.svelte'
  import { DeviceFiles } from '../../lib/workspace/deviceFiles.svelte'
  import { publishState } from '../../lib/workspace/publish'
  import DraftField from '../DraftField.svelte'
  import Toggle from '../Toggle.svelte'

  // A workspace's settings: the command that opens it in the program the
  // work is really done in, and whether what BRUV writes is committed.
  // Opening the folder happens on this computer, where it has the files:
  // the workspace's folder, or its own copy of a workspace on another
  // server. The command runs in the workspace's own folder, so only the
  // desktop app using its own server can launch. What can't be done
  // stays, disabled, and says so.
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

  const here = $derived(new DeviceFiles(vault.repoId, workspace.project_id, workspace.id))
  const launchHint = $derived.by(() => {
    // In a browser, why the folder can't be opened says it for both.
    if (!thisComputer.available) return ''
    if (!thisComputer.local) return t('workspace.device.launch_own_server', { server: session.serverName })
    return workspace.launch_command ? t('workspace.device.launch_runs', { command: workspace.launch_command }) : t('workspace.device.launch_needs_command')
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
    <button class="btn" disabled={!here.reachable} onclick={() => void here.open()}><FolderOpen size={14} />{t('workspace.device.open_folder')}</button>
    <button class="btn" disabled={!thisComputer.local || !workspace.launch_command} onclick={() => void thisComputer.launch(vault.repoId, workspace.project_id)}><Play size={14} />{t('workspace.device.launch')}</button>
  </div>
  {#if here.why}<p class="form-hint">{here.why}</p>{/if}
  {#if launchHint}<p class="form-hint">{launchHint}</p>{/if}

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
