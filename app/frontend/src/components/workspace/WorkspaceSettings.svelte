<script lang="ts">
  import { FolderOpen, GitCommitHorizontal, Play } from 'lucide-svelte'
  import type { Workspace } from '../../lib/api/contract.gen'
  import { t } from '../../lib/i18n'
  import { session } from '../../lib/session.svelte'
  import { thisComputer } from '../../lib/thisComputer.svelte'
  import type { VaultStore } from '../../lib/vault.svelte'
  import { DeviceFiles } from '../../lib/workspace/deviceFiles.svelte'
  import { publishState } from '../../lib/workspace/publish'
  import DraftField from '../DraftField.svelte'

  // 1.0's On this device: open the folder and launch the workspace, the
  // command that opens it in the program the work is really done in, and
  // whether what BRUV writes is committed. Opening the folder happens on
  // this computer, where it has the files: the workspace's folder, or its
  // own copy of a workspace on another server. The command runs in the
  // workspace's own folder, so only the desktop app using its own server
  // can launch. What can't be done stays, disabled, and says so.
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
    if (!thisComputer.local) return t('workspace.device.launch_own_server', { server: session.serverLabel })
    return workspace.launch_command ? t('workspace.device.launch_runs', { command: workspace.launch_command }) : t('workspace.device.launch_needs_command')
  })

  const setCommand = (command: string) => void vault.workspaces.update({ launch_command: command })
</script>

<div class="device">
  <div class="action-row">
    <button class="btn" disabled={!here.reachable} onclick={() => void here.open()}><FolderOpen size={13} />{t('workspace.device.open_folder')}</button>
    <button class="btn" disabled={!thisComputer.local || !workspace.launch_command} title={workspace.launch_command ?? ''} onclick={() => void thisComputer.launch(vault.repoId, workspace.project_id)}><Play size={13} />{t('workspace.device.launch')}</button>
  </div>
  {#if here.why}<p class="hint">{here.why}</p>{/if}
  {#if launchHint}<p class="hint">{launchHint}</p>{/if}

  <div class="launch">
    <span class="label">{t('workspace.settings.launch')}</span>
    <DraftField value={workspace.launch_command ?? ''} label={t('workspace.settings.launch')} placeholder={t('workspace.settings.launch_placeholder')} oncommit={setCommand} />
    {#if !workspace.launch_command}
      <p class="hint">{t('workspace.settings.launch_hint')}</p>
      <div class="chip-row" role="group" aria-label={t('workspace.settings.presets')}>
        {#each presets as preset (preset.id)}
          <button class="chip" title={preset.command} onclick={() => setCommand(preset.command)}>{t(`workspace.settings.preset.${preset.id}`)}</button>
        {/each}
      </div>
    {/if}
  </div>

  <label class="toggle" class:off={!published}>
    <input type="checkbox" checked={workspace.commit_on_save === true} disabled={!published} onchange={(event) => void vault.workspaces.update({ commit_on_save: event.currentTarget.checked })} />
    <GitCommitHorizontal size={13} />
    <span>{t('workspace.settings.commit_text')}</span>
  </label>
  <p class="hint">{published ? t('workspace.settings.commit_hint', { server: session.serverLabel }) : t('workspace.settings.commit_needs_publishing')}</p>
</div>

<style>
  .device {
    display: flex;
    flex-direction: column;
    gap: 0.45rem;
  }
  .action-row {
    display: flex;
    flex-wrap: wrap;
    gap: 0.4rem;
  }
  .action-row .btn {
    padding: 0.28rem 0.6rem;
    font-size: 0.74rem;
  }
  .label {
    color: var(--text-faint);
    font-size: 0.66rem;
    font-weight: 600;
    letter-spacing: 0.05em;
    text-transform: uppercase;
  }
  .launch {
    display: flex;
    flex-direction: column;
    gap: 0.2rem;
    font-size: 0.78rem;
  }
  .hint {
    margin: 0.1rem 0 0;
    color: var(--text-muted);
    font-size: 0.72rem;
    line-height: 1.4;
  }
  .chip-row {
    display: flex;
    flex-wrap: wrap;
    gap: 0.3rem;
    margin-top: 0.25rem;
  }
  .chip {
    padding: 0.2rem 0.55rem;
    background: var(--bg-elevated);
    border: 1px solid var(--border);
    border-radius: 999px;
    color: var(--text-secondary);
    font-size: 0.72rem;
    cursor: pointer;
    transition: color 0.12s, border-color 0.12s;
  }
  .chip:hover,
  .chip:focus-visible {
    border-color: var(--accent);
    color: var(--text-primary);
  }
  .toggle {
    display: flex;
    align-items: center;
    gap: 0.4rem;
    color: var(--text-body);
    font-size: 0.78rem;
    cursor: pointer;
  }
  .toggle.off {
    opacity: 0.6;
    cursor: default;
  }
  .toggle input {
    margin: 0;
  }
</style>
