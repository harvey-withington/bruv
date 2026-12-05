<script lang="ts">
  import { Briefcase, MonitorSmartphone, Plus, RefreshCw, Unlink, X } from 'lucide-svelte'
  import { untrack } from 'svelte'
  import { askConfirm } from '../../lib/confirm.svelte'
  import { t } from '../../lib/i18n'
  import { session } from '../../lib/session.svelte'
  import { showToast } from '../../lib/toast.svelte'
  import type { VaultStore } from '../../lib/vault.svelte'
  import { DeviceFiles } from '../../lib/workspace/deviceFiles.svelte'
  import { workspacePanel } from '../../lib/workspace/panel.svelte'
  import type { EntryKind, NewAction } from '../../lib/workspace/workspaces.svelte'
  import LoadError from '../LoadError.svelte'
  import AttachWorkspaceDialog from './AttachWorkspaceDialog.svelte'
  import GenerateTemplateDialog from './GenerateTemplateDialog.svelte'
  import NewEntryDialog from './NewEntryDialog.svelte'
  import PanelSection from './PanelSection.svelte'
  import SidePanel from './SidePanel.svelte'
  import WorkspaceDetails from './WorkspaceDetails.svelte'
  import WorkspaceFileTree from './WorkspaceFileTree.svelte'
  import WorkspacePublishing from './WorkspacePublishing.svelte'
  import WorkspaceSettings from './WorkspaceSettings.svelte'
  import WorkspaceToolbar from './WorkspaceToolbar.svelte'

  // 1.0's Workspace panel: the folder of real files the project on show
  // is connected to. Its files first, the working surface, to open, add
  // to and drag onto a card; under them, folded, what this device does
  // with them, then what BRUV knows of the folder. A project with no
  // workspace is offered one.
  interface Props {
    vault: VaultStore
    /** The project on show; null on the Inbox. */
    projectId: string | null
    projectName: string
    /** True when the vault is served from this computer. */
    local: boolean
    onclose: () => void
  }
  let { vault, projectId, projectName, local, onclose }: Props = $props()

  const workspaces = $derived(vault.workspaces)
  const workspace = $derived(workspaces.workspace)
  let attaching = $state(false)
  /** What is being made, and the folder it goes in. */
  let making = $state<{ action: NewAction; dir: string } | null>(null)

  /** Where the files are for this device: here, when it is the server or has its own copy. */
  const here = $derived(workspace ? new DeviceFiles(vault.repoId, workspace.project_id, workspace.id) : null)
  const tier = $derived(local || here?.reachable ? t('workspace.tier_local') : t('workspace.tier_remote', { server: session.serverName }))

  $effect(() => {
    const id = projectId
    // Untracked: showing reads the store's own state, and a read that failed must wait for Try again, not be made again at once.
    untrack(() => void workspaces.show(id))
  })

  async function detach(): Promise<void> {
    if (!(await askConfirm({ message: t('workspace.detach_confirm') }))) return
    if (await workspaces.detach()) showToast(t('workspace.detached'), 'success')
  }

  function created(path: string, kind: EntryKind): void {
    making = null
    void workspaces.tree.reveal(path, kind === 'folder')
    if (kind === 'file' && projectId) workspaces.open({ projectId, path })
  }
</script>

<SidePanel label={t('workspace.panel.title')} layout={workspacePanel} {onclose}>
  <div class="workspace-panel">
    <header>
      <h2 class="title"><Briefcase size={15} /> {t('workspace.panel.title')}</h2>
      <div class="actions">
        {#if workspace}
          <button class="icon-btn" class:spin={workspaces.reindexing} disabled={workspaces.reindexing} title={t('workspace.reindex')} aria-label={t('workspace.reindex')} onclick={() => void workspaces.reindex()}><RefreshCw size={14} /></button>
          <button class="icon-btn danger" title={t('workspace.detach')} aria-label={t('workspace.detach')} onclick={() => void detach()}><Unlink size={14} /></button>
        {/if}
        <button class="icon-btn" title={t('common.close')} aria-label={t('common.close')} onclick={onclose}><X size={14} /></button>
      </div>
    </header>

    {#if !projectId}
      <p class="muted">{t('workspace.panel.no_project')}</p>
    {:else if workspaces.loadState === 'error'}
      <LoadError message={t('workspace.error.load', { error: workspaces.error })} onretry={() => void workspaces.retry()} />
    {:else if workspaces.loadState !== 'ready' || !workspaces.current}
      <p class="muted">{t('common.loading')}</p>
    {:else if !workspace}
      <div class="empty">
        <Briefcase size={28} />
        <p>{t('workspace.none_hint')}</p>
        <button class="btn primary" onclick={() => (attaching = true)}><Plus size={14} />{t('workspace.attach.open')}</button>
      </div>
    {:else}
      <div class="body">
        <!-- The tree says per folder when it is loading or couldn't be read, so the panel paints at once. -->
        <section class="files">
          <WorkspaceToolbar tree={workspaces.tree} onnew={(action) => (making = { action, dir: '' })} />
          <div class="tree-scroll">
            <WorkspaceFileTree tree={workspaces.tree} workspaceId={workspace.id} onopen={(path) => workspaces.open({ projectId, path })} onnew={(action, dir) => (making = { action, dir })} />
          </div>
        </section>
        <PanelSection section="device" title={t('workspace.on_this_device')} icon={MonitorSmartphone} badge={tier} accent>
          <WorkspaceSettings {vault} {workspace} />
          <WorkspacePublishing {vault} {workspace} name={projectName} />
        </PanelSection>
        <PanelSection section="details" title={t('workspace.details.title')} badge={workspace.adapter}>
          <WorkspaceDetails {workspace} index={workspaces.current.index ?? null} />
        </PanelSection>
      </div>
    {/if}
  </div>
</SidePanel>

{#if attaching && projectId}
  <AttachWorkspaceDialog {vault} {projectId} {local} onclose={() => (attaching = false)} />
{/if}

{#if making && projectId}
  {#if making.action === 'template'}
    <GenerateTemplateDialog
      {vault}
      {projectId}
      dir={making.dir}
      oncreated={(path) => {
        making = null
        void workspaces.tree.reveal(path, true)
      }}
      onclose={() => (making = null)}
    />
  {:else}
    <NewEntryDialog {vault} {projectId} kind={making.action} dir={making.dir} oncreated={created} onclose={() => (making = null)} />
  {/if}
{/if}

<style>
  /* Three shades, as 1.0's: the header on the base, the panel's well on the surface, cards on the elevated. */
  .workspace-panel {
    display: flex;
    flex-direction: column;
    width: 100%;
    height: 100%;
    min-height: 0;
    overflow: hidden;
    background: var(--bg-surface);
  }
  header {
    display: flex;
    flex-shrink: 0;
    align-items: center;
    justify-content: space-between;
    padding: 0.55rem 0.75rem;
    background: var(--bg-base);
    border-bottom: 1px solid var(--border-muted);
  }
  .title {
    display: flex;
    align-items: center;
    gap: 0.4rem;
    margin: 0;
    color: var(--text-strong);
    font-size: 0.82rem;
    font-weight: 600;
  }
  .actions {
    display: flex;
    gap: 0.15rem;
  }
  .actions .icon-btn {
    display: flex;
    width: auto;
    height: auto;
    padding: 0.3rem;
    border-radius: 6px;
  }
  .actions .icon-btn:hover:not(:disabled) {
    background: var(--bg-subtle-hover);
  }
  .actions .icon-btn:disabled {
    opacity: 1;
  }
  .spin :global(svg) {
    animation: spin 0.9s linear infinite;
  }
  @keyframes spin {
    to {
      transform: rotate(360deg);
    }
  }
  .empty {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 0.7rem;
    padding: 2.2rem 1.2rem;
    color: var(--text-faint);
    text-align: center;
  }
  .empty p {
    margin: 0;
    color: var(--text-muted);
    font-size: 0.82rem;
  }
  .body {
    display: flex;
    flex: 1;
    flex-direction: column;
    min-height: 0;
    overflow: hidden;
  }
  .files {
    display: flex;
    flex: 1;
    flex-direction: column;
    gap: 0.3rem;
    min-height: 0;
    padding: 0.6rem 0.5rem 0.6rem 0.75rem;
  }
  .tree-scroll {
    flex: 1;
    padding: 0.3rem;
    overflow: auto;
    background: var(--bg-elevated);
    border: 1px solid var(--border);
    border-radius: 8px;
  }
  .muted {
    padding: 0.6rem 0.75rem;
    color: var(--text-faint);
    font-size: 0.78rem;
  }

  /* 1.0's buttons, inside the panel: smaller than the app's own. */
  .workspace-panel :global(.btn) {
    gap: 0.3rem;
    min-height: 0;
    padding: 0.35rem 0.75rem;
    background: var(--bg-base);
    border-radius: 6px;
    color: var(--text-secondary);
    font-family: inherit;
    font-size: 0.78rem;
    font-weight: normal;
  }
  .workspace-panel :global(.btn:hover:not(:disabled)) {
    background: var(--bg-subtle-hover);
    color: var(--text-primary);
  }
  .workspace-panel :global(.btn:disabled) {
    opacity: 0.6;
  }
  .workspace-panel :global(.btn.primary) {
    background: var(--accent);
    border-color: var(--accent);
    color: var(--on-color);
  }
  .workspace-panel :global(.btn.primary:hover:not(:disabled)) {
    opacity: 1;
    filter: brightness(1.08);
    background: var(--accent);
    color: var(--on-color);
  }
</style>
