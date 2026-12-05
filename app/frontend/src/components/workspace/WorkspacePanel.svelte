<script lang="ts">
  import { FolderPlus, X } from 'lucide-svelte'
  import { untrack } from 'svelte'
  import { askConfirm } from '../../lib/confirm.svelte'
  import { t } from '../../lib/i18n'
  import type { VaultStore } from '../../lib/vault.svelte'
  import { workspacePanel } from '../../lib/workspace/panel.svelte'
  import { publishState } from '../../lib/workspace/publish'
  import { adapterName, type EntryKind, type NewAction } from '../../lib/workspace/workspaces.svelte'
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

  // The Workspace panel: the folder of real files the project on show is
  // connected to. Its files, to open and add to; under them what BRUV
  // knows of the folder, its settings and its publishing. A project with
  // no workspace is offered one.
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

  $effect(() => {
    const id = projectId
    // Untracked: showing reads the store's own state, and a read that failed must wait for Try again, not be made again at once.
    untrack(() => void workspaces.show(id))
  })

  async function detach(): Promise<void> {
    const sure = await askConfirm({ title: t('workspace.detach_title', { name: projectName }), message: t('workspace.detach_message'), confirmLabel: t('workspace.detach') })
    if (sure) await workspaces.detach()
  }

  function created(path: string, kind: EntryKind): void {
    making = null
    void workspaces.tree.reveal(path, kind === 'folder')
    if (kind === 'file' && projectId) workspaces.open({ projectId, path })
  }
</script>

<SidePanel label={t('workspace.panel.title')} layout={workspacePanel} {onclose}>
  <div class="panel">
    <header>
      <h2>{t('workspace.panel.title')}</h2>
      <span class="project">{projectName}</span>
      <button class="icon-btn" title={t('workspace.panel.close')} aria-label={t('workspace.panel.close')} onclick={onclose}><X size={16} /></button>
    </header>

    {#if !projectId}
      <p class="empty-note">{t('workspace.panel.no_project')}</p>
    {:else if workspaces.loadState === 'error'}
      <LoadError message={t('workspace.error.load', { error: workspaces.error })} onretry={() => void workspaces.retry()} />
    {:else if workspaces.loadState !== 'ready' || !workspaces.current}
      <p class="empty-note">{t('common.loading')}</p>
    {:else if !workspace}
      <div class="none">
        <p>{t('workspace.none')}</p>
        <p class="form-hint">{t('workspace.none_hint')}</p>
        <button class="btn primary" onclick={() => (attaching = true)}><FolderPlus size={14} />{t('workspace.attach.open')}</button>
      </div>
    {:else}
      <WorkspaceToolbar tree={workspaces.tree} reindexing={workspaces.reindexing} onnew={(action) => (making = { action, dir: '' })} onreindex={() => void workspaces.reindex()} ondetach={() => void detach()} />
      <div class="files">
        <WorkspaceFileTree tree={workspaces.tree} onopen={(path) => workspaces.open({ projectId, path })} onnew={(action, dir) => (making = { action, dir })} />
      </div>
      <div class="sections">
      <PanelSection section="details" title={t('workspace.details.title')} badge={adapterName(workspace.adapter)}>
        <WorkspaceDetails {workspace} index={workspaces.current.index ?? null} />
      </PanelSection>
      <PanelSection section="settings" title={t('workspace.settings.title')}>
        <WorkspaceSettings {vault} {workspace} />
      </PanelSection>
      <PanelSection section="publishing" title={t('workspace.publish.section')} badge={t(`workspace.publish.state.${publishState(workspace.git_serve)}`)}>
        <WorkspacePublishing {vault} {workspace} name={projectName} />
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
  .panel {
    display: flex;
    flex-direction: column;
    height: 100%;
    min-height: 0;
  }
  header {
    display: flex;
    flex: none;
    align-items: center;
    gap: var(--space-2);
    padding: var(--space-2) var(--space-2) var(--space-2) var(--space-3);
    border-bottom: 1px solid var(--border);
  }
  h2 {
    margin: 0;
    font-size: var(--text-md);
  }
  .project {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    color: var(--text-muted);
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  /* The files keep a third of the panel however much is unfolded under them. */
  .files {
    flex: 1 1 0;
    min-height: 33%;
    padding: var(--space-1);
    overflow: auto;
  }
  .sections {
    flex: 0 1 auto;
    min-height: 0;
    overflow: auto;
  }
  .none {
    display: grid;
    justify-items: start;
    gap: var(--space-2);
    padding: var(--space-4) var(--space-3);
  }
  .none p {
    margin: 0;
  }
  .empty-note {
    padding: var(--space-4) var(--space-3);
  }
</style>
