<script lang="ts">
  import { ArrowDownToLine, ArrowUpFromLine, FolderOpen, GitMerge, HardDriveDownload, Unlink } from 'lucide-svelte'
  import type { Workspace } from '../../lib/api/contract.gen'
  import { askConfirm } from '../../lib/confirm.svelte'
  import { t } from '../../lib/i18n'
  import { session } from '../../lib/session.svelte'
  import { thisComputer } from '../../lib/thisComputer.svelte'
  import { FOLLOW_MS, localCopyOf } from '../../lib/workspace/localCopy.svelte'
  import { publishState } from '../../lib/workspace/publish'
  import Spinner from '../Spinner.svelte'

  // This computer's own copy of a workspace on another server: clone it,
  // then get, send and merge. It applies only to the desktop app using
  // another server; anywhere else Clone stays, disabled, and says why.
  interface Props {
    repoId: string
    workspace: Workspace
    /** The project's name: what the copy's folder is called after. */
    name: string
  }
  let { repoId, workspace, name }: Props = $props()

  const shell = $derived(thisComputer.available && !thisComputer.local ? session.shell : null)
  const copy = $derived(shell ? localCopyOf(shell, repoId, workspace.id, session.serverName) : null)
  const info = $derived(copy?.info ?? null)
  const published = $derived(publishState(workspace.git_serve) === 'ready')
  const inSync = $derived(info != null && !info.dirty && info.ahead === 0 && info.behind === 0)

  /** Why there is nothing to clone here, where that is so. */
  const unavailable = $derived.by(() => {
    if (!thisComputer.available) return t('workspace.copy.desktop_only')
    if (thisComputer.local) return t('workspace.copy.already_here')
    if (info && !info.git_available) return t('workspace.copy.no_git')
    if (!published) return t('workspace.copy.needs_publishing')
    return ''
  })

  $effect(() => {
    void copy?.refresh()
  })

  // A clone has no event to ride, and it ends: it is the one thing asked after.
  $effect(() => {
    if (!copy?.cloning) return
    const timer = setInterval(() => void copy.refresh(), FOLLOW_MS)
    return () => clearInterval(timer)
  })

  // The system's dialog can only choose a folder that exists, so it
  // chooses where the copy's own folder is made.
  async function cloneElsewhere(): Promise<void> {
    const parent = await thisComputer.chooseFolder(t('workspace.copy.choose_title'))
    if (parent) await copy?.clone(name, parent)
  }

  async function forget(): Promise<void> {
    const sure = await askConfirm({ title: t('workspace.copy.forget_title'), message: t('workspace.copy.forget_message', { path: info?.local_path ?? '' }), confirmLabel: t('workspace.copy.forget') })
    if (sure) await copy?.forget()
  }
</script>

<section class="copy" aria-label={t('workspace.copy.title')}>
  <span class="form-label">{t('workspace.copy.title')}</span>
  {#if copy && info?.has_copy}
    <code title={info.local_path}>{info.local_path}</code>
    <p class="state">
      {#if info.branch}<span class="branch">{info.branch}</span>{/if}
      {#if info.dirty}<span class="mark">{t('workspace.copy.dirty')}</span>{/if}
      {#if info.ahead > 0}<span class="mark">{t('workspace.copy.ahead', { count: info.ahead })}</span>{/if}
      {#if info.behind > 0}<span class="mark">{t('workspace.copy.behind', { count: info.behind })}</span>{/if}
      {#if inSync}<span class="mark">{t('workspace.copy.in_sync')}</span>{/if}
    </p>
    {#if !info.git_available}
      <p class="form-failure" role="alert">{t('workspace.copy.no_git')}</p>
    {:else if info.diverged}
      <!-- Both sides moved: neither Get nor Send can go through, so the one thing that helps is offered first. -->
      <p class="form-failure" role="alert">{t('workspace.copy.diverged', { server: copy.server })}</p>
    {/if}
    <div class="actions">
      {#if info.diverged}
        <button class="btn primary" disabled={copy.busy} onclick={() => void copy.merge()}><GitMerge size={14} />{t('workspace.copy.merge')}</button>
      {/if}
      <button class="btn" onclick={() => void copy.open()}><FolderOpen size={14} />{t('workspace.copy.open')}</button>
      <button class="btn" disabled={copy.busy || !info.git_available} onclick={() => void copy.pull()}><ArrowDownToLine size={14} />{t('workspace.copy.pull')}</button>
      <button class="btn" disabled={copy.busy || !info.git_available} title={t('workspace.copy.push_hint', { server: copy.server })} onclick={() => void copy.push()}><ArrowUpFromLine size={14} />{t('workspace.copy.push')}</button>
      <button class="btn" disabled={copy.busy} title={t('workspace.copy.forget_hint')} onclick={() => void forget()}><Unlink size={14} />{t('workspace.copy.forget')}</button>
    </div>
  {:else if copy?.cloning}
    <p class="line" role="status"><Spinner />{t('workspace.copy.cloning')}</p>
    {#if info?.progress}<p class="form-hint progress">{info.progress}</p>{/if}
  {:else if unavailable}
    <button class="btn" disabled><HardDriveDownload size={14} />{t('workspace.device.clone')}</button>
    <p class="form-hint">{unavailable}</p>
  {:else if copy}
    {#if info?.status === 'error'}
      <p class="form-failure" role="alert">{t('workspace.copy.error.clone', { error: info.error })}</p>
    {:else}
      <p class="form-hint">{t('workspace.copy.hint', { server: copy.server })}</p>
    {/if}
    <div class="actions">
      <button class="btn primary" disabled={copy.busy || !info} onclick={() => void copy.clone(name)}><HardDriveDownload size={14} />{t(info?.status === 'error' ? 'common.retry' : 'workspace.device.clone')}</button>
      <button class="btn" disabled={copy.busy || !info} onclick={() => void cloneElsewhere()}>{t('workspace.copy.choose_folder')}</button>
    </div>
  {/if}
</section>

<style>
  .copy {
    display: grid;
    justify-items: start;
    gap: var(--space-2);
    margin-top: var(--space-3);
    padding-top: var(--space-3);
    border-top: 1px solid var(--border-muted);
  }
  .form-hint,
  .form-failure,
  .line,
  .state {
    margin: 0;
  }
  .line {
    display: flex;
    align-items: center;
    gap: var(--space-2);
  }
  code,
  .progress {
    font-family: var(--font-mono);
    font-size: var(--text-sm);
    overflow-wrap: anywhere;
  }
  .state,
  .actions {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-2);
  }
  .branch {
    font-family: var(--font-mono);
    font-size: var(--text-sm);
  }
  .mark {
    padding: 0 var(--space-2);
    background: var(--bg-elevated);
    border: 1px solid var(--border-muted);
    border-radius: var(--radius-sm);
    color: var(--text-muted);
    font-size: var(--text-sm);
  }
</style>
