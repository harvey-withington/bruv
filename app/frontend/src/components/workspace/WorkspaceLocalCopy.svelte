<script lang="ts">
  import { AlertTriangle, ArrowDownToLine, ArrowUpFromLine, FolderOpen, GitMerge, HardDriveDownload, Unlink } from 'lucide-svelte'
  import type { Workspace } from '../../lib/api/contract.gen'
  import { askConfirm } from '../../lib/confirm.svelte'
  import { t } from '../../lib/i18n'
  import { session } from '../../lib/session.svelte'
  import { thisComputer } from '../../lib/thisComputer.svelte'
  import { FOLLOW_MS, localCopyOf } from '../../lib/workspace/localCopy.svelte'
  import { publishState } from '../../lib/workspace/publish'
  import Spinner from '../Spinner.svelte'

  // 1.0's This device: the copy of a workspace on another server, cloned
  // here, then got, sent and merged. It applies only to the desktop app
  // using another server; anywhere else Clone stays, disabled, and says why.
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
    const sure = await askConfirm({ title: t('workspace.copy.forget_title', { path: info?.local_path ?? '' }), confirmLabel: t('workspace.copy.forget') })
    if (sure) await copy?.forget()
  }
</script>

<section class="local-copy" aria-label={t('workspace.copy.title')}>
  <span class="label">{t('workspace.copy.title')}</span>

  {#if copy && info?.has_copy}
    <p class="path" title={info.local_path}>{info.local_path}</p>
    <p class="state">
      {#if info.branch}<span class="branch">{info.branch}</span>{/if}
      {#if info.dirty}<span class="chip dirty">{t('workspace.copy.dirty')}</span>{/if}
      {#if info.ahead > 0}<span class="chip">{t('workspace.copy.ahead', { count: info.ahead })}</span>{/if}
      {#if info.behind > 0}<span class="chip">{t('workspace.copy.behind', { count: info.behind })}</span>{/if}
      {#if inSync}<span class="chip clean">{t('workspace.copy.in_sync')}</span>{/if}
    </p>
    {#if !info.git_available}
      <p class="warning" role="alert"><AlertTriangle size={12} />{t('workspace.copy.no_git')}</p>
    {:else if info.diverged}
      <!-- Both sides moved: neither Get nor Send can go through, so say so once and offer what resolves it. -->
      <p class="warning" role="alert"><AlertTriangle size={12} />{t('workspace.copy.diverged', { server: copy.server })}</p>
      <div class="action-row">
        <button class="btn primary" disabled={copy.busy} onclick={() => void copy.merge()}><GitMerge size={13} />{t('workspace.copy.merge')}</button>
      </div>
    {/if}
    <div class="action-row">
      <button class="btn" onclick={() => void copy.open()}><FolderOpen size={13} />{t('workspace.copy.open')}</button>
      <button class="btn" disabled={copy.busy || !info.git_available} onclick={() => void copy.pull()}><ArrowDownToLine size={13} />{t('workspace.copy.pull')}</button>
      <button class="btn" disabled={copy.busy || !info.git_available} title={t('workspace.copy.push_hint', { server: copy.server })} onclick={() => void copy.push()}><ArrowUpFromLine size={13} />{t('workspace.copy.push')}</button>
      <button class="btn subtle" title={t('workspace.copy.forget_hint')} onclick={() => void forget()}><Unlink size={13} />{t('workspace.copy.forget')}</button>
    </div>
  {:else if copy?.cloning}
    <p class="busy" role="status"><Spinner size={13} />{t('workspace.copy.cloning')}</p>
    {#if info?.progress}<p class="progress">{info.progress}</p>{/if}
  {:else if unavailable}
    <p class="hint">{unavailable}</p>
    <div class="action-row">
      <button class="btn primary" disabled><HardDriveDownload size={13} />{t('workspace.device.clone')}</button>
    </div>
  {:else if copy && info?.status === 'error'}
    <p class="warning" role="alert"><AlertTriangle size={12} />{t('workspace.copy.error.clone', { error: info.error })}</p>
    <div class="action-row">
      <button class="btn" disabled={copy.busy} onclick={() => void copy.clone(name)}>{t('common.retry')}</button>
    </div>
  {:else if copy}
    <p class="hint">{t('workspace.copy.hint', { server: copy.server })}</p>
    <div class="action-row">
      <button class="btn primary" disabled={copy.busy || !info} onclick={() => void copy.clone(name)}><HardDriveDownload size={13} />{t('workspace.device.clone')}</button>
      <button class="btn" disabled={copy.busy || !info} onclick={() => void cloneElsewhere()}>{t('workspace.copy.choose_folder')}</button>
    </div>
  {/if}
</section>

<style>
  .local-copy {
    display: flex;
    flex-direction: column;
    gap: 0.4rem;
    padding: 0.6rem 0 0;
    border-top: 1px solid var(--border);
  }
  .label {
    color: var(--text-muted);
    font-size: 0.7rem;
    letter-spacing: 0.04em;
    text-transform: uppercase;
  }
  .hint,
  .busy,
  .progress,
  .path,
  .state {
    margin: 0;
    color: var(--text-muted);
    font-size: 0.78rem;
  }
  .path {
    overflow: hidden;
    color: var(--text-primary);
    font-family: var(--font-mono);
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .progress {
    font-family: var(--font-mono);
    font-size: 0.72rem;
  }
  .busy {
    display: flex;
    align-items: center;
    gap: 0.35rem;
  }
  .state {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 0.3rem;
  }
  .branch {
    color: var(--text-primary);
    font-family: var(--font-mono);
  }
  .chip {
    padding: 0.05rem 0.35rem;
    background: var(--bg-subtle);
    border-radius: 999px;
    font-size: 0.7rem;
  }
  .chip.dirty {
    background: var(--warning-bg);
    color: var(--warning-text);
  }
  .chip.clean {
    color: var(--text-muted);
  }
  .warning {
    display: flex;
    align-items: center;
    gap: 0.3rem;
    margin: 0;
    color: var(--danger);
    font-size: 0.75rem;
  }
  .action-row {
    display: flex;
    flex-wrap: wrap;
    gap: 0.35rem;
  }
  /* 1.0's buttons in this section. */
  .action-row .btn {
    gap: 0.3rem;
    min-height: 0;
    padding: 0.35rem 0.75rem;
    background: var(--bg-base);
    border-radius: 6px;
    color: var(--text-secondary);
    font-size: 0.78rem;
    font-weight: normal;
  }
  .action-row .btn:hover:not(:disabled) {
    background: var(--bg-subtle-hover);
    color: var(--text-primary);
  }
  .action-row .btn.primary {
    background: var(--accent);
    border-color: var(--accent);
    color: var(--on-color);
  }
  .action-row .btn.primary:hover:not(:disabled) {
    opacity: 1;
    filter: brightness(1.08);
  }
  .action-row .btn.subtle {
    background: none;
    border-color: transparent;
    color: var(--text-muted);
  }
</style>
