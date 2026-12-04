<script lang="ts">
  import BoardSearch from './components/BoardSearch.svelte'
  import Breadcrumb from './components/Breadcrumb.svelte'
  import CardDialog from './components/CardDialog.svelte'
  import ProjectBoard from './components/ProjectBoard.svelte'
  import Sidebar from './components/Sidebar.svelte'
  import DesktopShell from './desktop/DesktopShell.svelte'
  import { t } from './lib/i18n'
  import { recallProject, rememberProject } from './lib/lastProject'
  import { route } from './lib/route.svelte'
  import { session } from './lib/session.svelte'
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
  // it was last showing, if that project still exists.
  let restored = ''
  $effect(() => {
    if (!vault || vault.treeState !== 'ready' || restored === vault.repoId) return
    restored = vault.repoId
    const last = recallProject(vault.repoId)
    if (!route.project && !route.card && last && vault.path(last)) route.replace({ project: last, card: null })
  })

  function select(projectId: string | null): void {
    if (vault) rememberProject(vault.repoId, projectId)
    route.showProject(projectId)
  }
</script>

{#snippet sidebar(navigated: () => void)}
  <Sidebar
    selected={route.project}
    onselect={(projectId) => {
      select(projectId)
      if (projectId) navigated()
    }}
  />
{/snippet}

{#snippet header()}
  <Breadcrumb path={vault?.path(route.project) ?? null} />
  <span class="spacer"></span>
  <BoardSearch disabled={!vault || !route.project} />
{/snippet}

<Shell {sidebar} {header}>
  {#if vault}
    <ProjectBoard {vault} onopencard={(cardId) => route.openCard(cardId)} />
  {:else}
    <section class="welcome">
      <h1>{t('app.name')}</h1>
      <p>{t('app.tagline')}</p>
      <p class="hint">{t('vault.none_hint')}</p>
    </section>
  {/if}
</Shell>

{#if vault && route.card}
  <CardDialog {vault} onclose={() => route.closeCard()} />
{/if}

<style>
  .spacer {
    flex: 1;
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
