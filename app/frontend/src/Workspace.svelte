<script lang="ts">
  import { BotMessageSquare, Briefcase, Inbox, Layers, Plug, Scissors, SlidersHorizontal, Tags, Timer } from 'lucide-svelte'
  import { untrack } from 'svelte'
  import AgentsPage from './components/agents/AgentsPage.svelte'
  import AppScreens from './components/AppScreens.svelte'
  import BoardSearch from './components/BoardSearch.svelte'
  import Breadcrumb from './components/Breadcrumb.svelte'
  import CaptureDialog from './components/capture/CaptureDialog.svelte'
  import CardDialog from './components/CardDialog.svelte'
  import ChatSurface from './components/chat/ChatSurface.svelte'
  import InboxView from './components/InboxView.svelte'
  import MentionPicker from './components/MentionPicker.svelte'
  import NotificationBell from './components/NotificationBell.svelte'
  import OfflineWorkspace from './components/OfflineWorkspace.svelte'
  import ProjectBoard from './components/ProjectBoard.svelte'
  import ProjectSettingsDialog from './components/ProjectSettingsDialog.svelte'
  import ProjectTagsDialog from './components/ProjectTagsDialog.svelte'
  import Sidebar from './components/Sidebar.svelte'
  import VaultWelcome from './components/VaultWelcome.svelte'
  import WorkspaceFileViewer from './components/workspace/WorkspaceFileViewer.svelte'
  import SidePanel, { type SidePanelTab } from './components/workspace/SidePanel.svelte'
  import WorkspacePanel from './components/workspace/WorkspacePanel.svelte'
  import DesktopShell from './desktop/DesktopShell.svelte'
  import { agentScreens } from './lib/agents/dialog.svelte'
  import { appScreens } from './lib/appScreens.svelte'
  import { captureDialog } from './lib/capture/dialog.svelte'
  import { projectTurnContext } from './lib/chat/uncli'
  import { sharedFromLocation } from './lib/capture/options'
  import { t } from './lib/i18n'
  import { bare, typingIn } from './lib/keys'
  import { hasLayer } from './lib/layers'
  import { recallProject, rememberProject } from './lib/lastProject'
  import { mentions } from './lib/mentions.svelte'
  import { offlineView } from './lib/offline.svelte'
  import { projectLabel } from './lib/pins'
  import { route } from './lib/route.svelte'
  import { session } from './lib/session.svelte'
  import { sidePanel, type SideTab } from './lib/sidePanel.svelte'
  import { showToast } from './lib/toast.svelte'
  import type { SidebarSlot } from './lib/shell'
  import { viewport } from './lib/viewport.svelte'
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
  // it was last showing, if that project still exists. One opened with
  // the address of a project it doesn't have (one of the vault open
  // before, on another server say) shows its Inbox.
  let restored = ''
  $effect(() => {
    if (!vault || vault.treeState !== 'ready' || restored === vault.repoId) return
    restored = vault.repoId
    if (route.project && !vault.path(route.project)) route.replace({ project: null, card: null })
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
  let projectSettings = $state(false)
  const onProject = $derived(Boolean(vault?.view && route.project))
  $effect(() => {
    if (onProject) return
    managingTags = false
    projectSettings = false
  })
  /** The file open in the editor, whichever workspace it is in. */
  const viewing = $derived(vault?.workspaces.viewing ?? null)

  function select(projectId: string | null): void {
    if (vault) rememberProject(vault.repoId, projectId)
    agentScreens.closeOverview()
    route.showProject(projectId)
  }

  // 1.0's Agents page stands in the board's place until a project is on show, whichever way it came.
  const onAgents = $derived(Boolean(vault) && agentScreens.overview)
  $effect(() => {
    if (route.project) untrack(() => agentScreens.closeOverview())
  })

  // 1.0's side panel: the project chat and the Workspace as tabs of one
  // panel, opened from the top bar or with P and W while a project is on
  // show and nothing is open over it.
  const sideTabs: SidePanelTab[] = [
    { id: 'chat', label: t('chat.project_title'), icon: BotMessageSquare },
    { id: 'workspace', label: t('workspace.panel.title'), icon: Briefcase },
  ]
  const PANEL_KEYS: Partial<Record<string, SideTab>> = { p: 'chat', w: 'workspace' }

  function onkeydown(event: KeyboardEvent): void {
    const tab = PANEL_KEYS[event.key]
    if (!tab || !onProject || !bare(event) || typingIn(event.target) || hasLayer()) return
    event.preventDefault()
    sidePanel.toggle(tab)
  }
</script>

<svelte:window {onkeydown} />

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
  {#if onAgents}
    <span class="place"><Timer size={14} />{t('agents.open')}</span>
  {:else if vault && !route.project}
    <span class="place"><Inbox size={14} />{t('inbox.title')}</span>
  {:else}
    <Breadcrumb path={vault?.path(route.project) ?? null} />
  {/if}
  <!-- 1.0 had no search on its Agents page. -->
  {#if !onAgents}<BoardSearch disabled={!vault} />{/if}
  <!-- 1.0's top bar: the bell, card types, MCP servers, tags, chat, workspace, project settings. Capture is 2.0's own, after them. -->
  <span class="actions">
    <NotificationBell onopencard={(cardId) => route.openCard(cardId)} />
    <button class="icon-btn" disabled={!vault} title={t(vault ? 'types.title' : 'types.need_vault')} aria-label={t('types.title')} onclick={() => (appScreens.cardTypes = true)}><Layers size={16} /></button>
    <button class="icon-btn" title={t('mcp.title')} aria-label={t('mcp.title')} onclick={() => (appScreens.mcpServers = true)}><Plug size={16} /></button>
    <button class="icon-btn" disabled={!onProject} title={t(onProject ? 'project_tags.open' : 'project_tags.no_project')} aria-label={t('project_tags.open')} onclick={() => (managingTags = true)}><Tags size={16} /></button>
    <button class="icon-btn" disabled={!onProject} aria-pressed={onProject && sidePanel.showing('chat')} title={t(onProject ? 'chat.open_project' : 'chat.open_no_project')} aria-label={t('chat.open')} onclick={() => sidePanel.toggle('chat')}><BotMessageSquare size={16} /></button>
    <button class="icon-btn" disabled={!onProject} aria-pressed={onProject && sidePanel.showing('workspace')} title={t(onProject ? 'workspace.open' : 'workspace.open_no_project')} aria-label={t('workspace.open')} onclick={() => sidePanel.toggle('workspace')}><Briefcase size={16} /></button>
    <button class="icon-btn" disabled={!onProject} title={t(onProject ? 'project_settings.title' : 'project_settings.no_project')} aria-label={t('project_settings.title')} onclick={() => (projectSettings = true)}><SlidersHorizontal size={16} /></button>
    <button class="icon-btn" disabled={!vault} title={t(vault ? 'capture.open_hint' : 'capture.open_no_vault')} aria-label={t('capture.open')} onclick={() => captureDialog.open()}><Scissors size={16} /></button>
  </span>
{/snippet}

{#if vault && offlineView.open}
  <OfflineWorkspace {vault} onopencard={(cardId) => route.openCard(cardId)} />
{:else}
<Shell {sidebar} {header}>
  {#if vault && onAgents}
    <AgentsPage
      {vault}
      onopen={(cardId) => {
        route.openCard(cardId)
        agentScreens.openCard()
      }}
    />
  {:else if vault && !route.project}
    <InboxView {vault} onopencard={(cardId) => route.openCard(cardId)} onshowproject={select} />
  {:else if vault}
    <div class="stage">
      <div class="board"><ProjectBoard {vault} onopencard={(cardId) => route.openCard(cardId)} /></div>
      {#if sidePanel.open && route.project}
        {@const projectId = route.project}
        {@const path = vault.path(projectId)}
        <SidePanel tabs={sideTabs}>
          {#snippet children(active: SideTab)}
            <!-- Both tabs stay mounted, the one behind hidden, so the chat keeps its draft and place, as 1.0's. -->
            <div class="pane" hidden={active !== 'chat'}><ChatSurface {vault} chat={{ kind: 'project', id: projectId }} title={path?.project.name ?? ''} about={projectTurnContext({ label: path ? projectLabel(path) : '' })} /></div>
            <div class="pane" hidden={active !== 'workspace'}>
              <WorkspacePanel {vault} {projectId} projectName={path?.project.name ?? ''} local={session.local} />
            </div>
          {/snippet}
        </SidePanel>
      {/if}
    </div>
  {:else}
    <VaultWelcome />
  {/if}
</Shell>
{/if}

{#if vault && managingTags}
  <ProjectTagsDialog {vault} onclose={() => (managingTags = false)} />
{/if}

{#if vault && projectSettings}
  <ProjectSettingsDialog {vault} onclose={() => (projectSettings = false)} />
{/if}

{#if vault && viewing}
  {#key `${viewing.projectId}:${viewing.path}`}
    <WorkspaceFileViewer {vault} file={viewing} onclose={() => vault.workspaces.close()} />
  {/key}
{/if}

{#if vault && captureDialog.request}
  <CaptureDialog {vault} request={captureDialog.request} onclose={() => captureDialog.close()} onopencard={(cardId) => route.openCard(cardId)} />
{/if}

<AppScreens />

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
    gap: 0.3rem;
    color: var(--text-strong);
    font-size: 0.8rem;
    font-weight: 500;
  }
  /* 1.0's top bar buttons: an icon with a little room round it. */
  .actions {
    display: flex;
    flex: none;
    align-items: center;
    gap: 0.25rem;
  }
  .actions :global(.icon-btn) {
    width: auto;
    height: auto;
    padding: 0.35rem;
    border-radius: 6px;
    transition:
      color var(--duration-normal),
      background var(--duration-normal);
  }
  .actions :global(.icon-btn:hover:not(:disabled)) {
    background: var(--bg-subtle-hover);
  }
  .actions :global(.icon-btn[aria-pressed='true']) {
    background: color-mix(in srgb, var(--accent) 12%, var(--bg-base));
    color: var(--accent);
  }
  @media (pointer: coarse) {
    .actions :global(.icon-btn) {
      padding: 0.6rem;
    }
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
  .pane {
    display: flex;
    flex: 1;
    flex-direction: column;
    min-height: 0;
    overflow: hidden;
  }
  .pane[hidden] {
    display: none;
  }
</style>
