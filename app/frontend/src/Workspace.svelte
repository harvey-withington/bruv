<script lang="ts">
  import { Bot, BotMessageSquare, FolderTree, Inbox, Scissors, Tags } from 'lucide-svelte'
  import AgentsDialog from './components/agents/AgentsDialog.svelte'
  import BoardSearch from './components/BoardSearch.svelte'
  import Breadcrumb from './components/Breadcrumb.svelte'
  import CaptureDialog from './components/capture/CaptureDialog.svelte'
  import CardDialog from './components/CardDialog.svelte'
  import ChatPanel from './components/chat/ChatPanel.svelte'
  import InboxView from './components/InboxView.svelte'
  import MentionPicker from './components/MentionPicker.svelte'
  import NotificationBell from './components/NotificationBell.svelte'
  import OfflineWorkspace from './components/OfflineWorkspace.svelte'
  import ProjectBoard from './components/ProjectBoard.svelte'
  import ProjectExportButton from './components/ProjectExportButton.svelte'
  import ProjectTagsDialog from './components/ProjectTagsDialog.svelte'
  import Sidebar from './components/Sidebar.svelte'
  import WorkspaceFileViewer from './components/workspace/WorkspaceFileViewer.svelte'
  import SidePanel from './components/workspace/SidePanel.svelte'
  import WorkspacePanel from './components/workspace/WorkspacePanel.svelte'
  import DesktopShell from './desktop/DesktopShell.svelte'
  import { agentScreens } from './lib/agents/dialog.svelte'
  import { captureDialog } from './lib/capture/dialog.svelte'
  import { sharedFromLocation } from './lib/capture/options'
  import { chatPanel } from './lib/chat/panel.svelte'
  import { t } from './lib/i18n'
  import { recallProject, rememberProject } from './lib/lastProject'
  import { mentions } from './lib/mentions.svelte'
  import { offlineView } from './lib/offline.svelte'
  import { route } from './lib/route.svelte'
  import { session } from './lib/session.svelte'
  import { showToast } from './lib/toast.svelte'
  import type { SidebarSlot } from './lib/shell'
  import { viewport } from './lib/viewport.svelte'
  import { workspacePanel } from './lib/workspace/panel.svelte'
  import MobileShell from './mobile/MobileShell.svelte'

  // The app once it is connected: the open vault in whichever shell the
  // window's width calls for. The address says which project and card are
  // on show; this keeps the vault in step with it.
  const Shell = $derived(viewport.layout === 'phone' ? MobileShell : DesktopShell)
  const vault = $derived(session.vault)

  $effect(() => {
    void vault?.showProject(route.project)
  })
  $effect(() => {
    void vault?.openCard(route.card)
  })

  // A vault opened with nothing in the address goes back to the project
  // it was last showing, if that project still exists.
  let restored = ''
  $effect(() => {
    if (!vault || vault.treeState !== 'ready' || restored === vault.repoId) return
    restored = vault.repoId
    const last = recallProject(vault.repoId)
    if (!route.project && !route.card && last && vault.path(last)) route.replace({ project: last, card: null })
  })

  // Another app shared to the installed one: the capture dialog opens on
  // what it sent, and the address goes back to the app's own so a reload
  // doesn't share it again.
  const shared = sharedFromLocation(location)
  if (shared) {
    history.replaceState(null, '', `/${location.hash}`)
    captureDialog.open({ shared, quick: true })
  }

  let managingTags = $state(false)
  const onProject = $derived(Boolean(vault?.view && route.project))
  $effect(() => {
    if (!onProject) managingTags = false
  })
  /** The file open in the editor, whichever workspace it is in. */
  const viewing = $derived(vault?.workspaces.viewing ?? null)

  function select(projectId: string | null): void {
    if (vault) rememberProject(vault.repoId, projectId)
    route.showProject(projectId)
  }
</script>

{#snippet sidebar(slot: SidebarSlot)}
  <Sidebar
    selected={route.project}
    collapsed={slot.collapsed}
    ontogglecollapse={slot.ontogglecollapse}
    onselect={(projectId) => {
      select(projectId)
      slot.navigated()
    }}
  />
{/snippet}

{#snippet header()}
  {#if vault && !route.project}
    <span class="place"><Inbox size={14} />{t('inbox.title')}</span>
  {:else}
    <Breadcrumb path={vault?.path(route.project) ?? null} />
  {/if}
  <span class="spacer"></span>
  <BoardSearch disabled={!vault} />
  <button class="btn tags" disabled={!onProject} title={t(onProject ? 'project_tags.open' : 'project_tags.no_project')} aria-label={t('project_tags.open')} onclick={() => (managingTags = true)}><Tags size={14} /><span>{t('project_tags.button')}</span></button>
  <button class="btn tags" disabled={!onProject} aria-pressed={workspacePanel.open} title={t(onProject ? 'workspace.open' : 'workspace.open_no_project')} aria-label={t('workspace.open')} onclick={() => workspacePanel.toggle()}><FolderTree size={14} /><span>{t('workspace.open')}</span></button>
  <button class="btn tags" disabled={!onProject} aria-pressed={chatPanel.open} title={t(onProject ? 'chat.open_project' : 'chat.open_no_project')} aria-label={t('chat.open')} onclick={() => chatPanel.toggle()}><BotMessageSquare size={14} /><span>{t('chat.open')}</span></button>
  <button class="btn tags" disabled={!vault} title={t(vault ? 'capture.open_hint' : 'capture.open_no_vault')} aria-label={t('capture.open')} onclick={() => captureDialog.open()}><Scissors size={14} /><span>{t('capture.open')}</span></button>
  <button class="btn tags" disabled={!vault} title={t(vault ? 'agents.open_all_hint' : 'agents.open_no_vault')} aria-label={t('agents.open')} onclick={() => agentScreens.openOverview()}><Bot size={14} /><span>{t('agents.open')}</span></button>
  <ProjectExportButton {vault} disabled={!onProject} />
  <NotificationBell onopencard={(cardId) => route.openCard(cardId)} />
{/snippet}

{#if vault && offlineView.open}
  <OfflineWorkspace {vault} onopencard={(cardId) => route.openCard(cardId)} />
{:else}
<Shell {sidebar} {header}>
  {#if vault && !route.project}
    <InboxView {vault} onopencard={(cardId) => route.openCard(cardId)} onshowproject={select} />
  {:else if vault}
    <div class="stage">
      <div class="board"><ProjectBoard {vault} onopencard={(cardId) => route.openCard(cardId)} /></div>
      {#if workspacePanel.open}
        <WorkspacePanel {vault} projectId={route.project} projectName={vault.path(route.project)?.project.name ?? ''} local={session.local} onclose={() => workspacePanel.toggle()} />
      {/if}
      {#if chatPanel.open && route.project}
        <SidePanel label={t('chat.title')} layout={chatPanel} onclose={() => chatPanel.toggle()}>
          <ChatPanel {vault} chat={{ kind: 'project', id: route.project }} subject={vault.path(route.project)?.project.name ?? ''} onclose={() => chatPanel.toggle()} />
        </SidePanel>
      {/if}
    </div>
  {:else}
    <section class="welcome">
      <h1>{t('app.name')}</h1>
      <p>{t('app.tagline')}</p>
      <p class="hint">{t('vault.none_hint')}</p>
    </section>
  {/if}
</Shell>
{/if}

{#if vault && managingTags}
  <ProjectTagsDialog {vault} onclose={() => (managingTags = false)} />
{/if}

{#if vault && viewing}
  {#key `${viewing.projectId}:${viewing.path}`}
    <WorkspaceFileViewer {vault} file={viewing} onclose={() => vault.workspaces.close()} />
  {/key}
{/if}

{#if vault && captureDialog.request}
  <CaptureDialog {vault} request={captureDialog.request} onclose={() => captureDialog.close()} onopencard={(cardId) => route.openCard(cardId)} />
{/if}

{#if vault && agentScreens.overview}
  <AgentsDialog
    {vault}
    onclose={() => agentScreens.closeOverview()}
    onopen={(cardId) => {
      route.openCard(cardId)
      agentScreens.openCard()
    }}
  />
{/if}

{#if vault && mentions.field}
  <MentionPicker {vault} />
{/if}

{#if vault && route.card}
  <CardDialog
    {vault}
    onclose={() => route.closeCard()}
    onpromoted={(promoted) => {
      showToast(t('promote.done', { name: promoted.project.name }), 'success')
      select(promoted.project.id)
    }}
  />
{/if}

<style>
  .place {
    flex: none;
    display: inline-flex;
    align-items: center;
    gap: var(--space-2);
    font-weight: 600;
  }
  .spacer {
    flex: 1;
  }
  .tags {
    flex: none;
  }
  .stage {
    display: flex;
    height: 100%;
    min-height: 0;
  }
  .board {
    flex: 1;
    min-width: 0;
    min-height: 0;
  }
  @media (max-width: 600px) {
    /* The icon alone, where the bar has no room for the word. */
    .tags span {
      display: none;
    }
  }
  .welcome {
    display: grid;
    place-content: center;
    gap: var(--space-2);
    height: 100%;
    padding: var(--space-6);
    text-align: center;
  }
  h1,
  p {
    margin: 0;
  }
  h1 {
    font-size: var(--text-lg);
  }
  p {
    color: var(--text-muted);
  }
  .hint {
    font-size: var(--text-sm);
  }
</style>
