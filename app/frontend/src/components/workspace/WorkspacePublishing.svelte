<script lang="ts">
  import { Copy, GitBranch, TriangleAlert } from 'lucide-svelte'
  import type { Workspace } from '../../lib/api/contract.gen'
  import { askConfirm } from '../../lib/confirm.svelte'
  import { t } from '../../lib/i18n'
  import { session } from '../../lib/session.svelte'
  import { errorMessage, showToast } from '../../lib/toast.svelte'
  import type { VaultStore } from '../../lib/vault.svelte'
  import { cloneCommand, publishState, TOKEN_PLACEHOLDER } from '../../lib/workspace/publish'
  import Spinner from '../Spinner.svelte'
  import WorkspaceLocalCopy from './WorkspaceLocalCopy.svelte'
  import WorkspacePublishDialog from './WorkspacePublishDialog.svelte'

  // Publishing a workspace over git, so another device can clone a working
  // copy, in 1.0's idiom: small hints, the stop and the start-again as
  // quiet links. The machine holding the folder prepares it in the
  // background; how far it is arrives by the vault's feed. Once ready,
  // the address to clone from is shown, with how to pass a device's
  // token. Below it is this computer's own copy, which the desktop app
  // clones by itself.
  interface Props {
    vault: VaultStore
    workspace: Workspace
    /** The project's name: what this computer's copy is called after. */
    name: string
  }
  let { vault, workspace, name }: Props = $props()

  let asking = $state(false)
  const stage = $derived(publishState(workspace.git_serve))
  const url = $derived(vault.workspaces.cloneUrl(workspace))
  const command = $derived(cloneCommand(url))

  async function copy(text: string): Promise<void> {
    try {
      await navigator.clipboard.writeText(text)
      showToast(t('workspace.publish.copied'), 'success')
    } catch (error) {
      showToast(t('workspace.publish.copy_error', { error: errorMessage(error) }), 'error')
    }
  }

  async function stop(): Promise<void> {
    const sure = await askConfirm({ message: t('workspace.publish.stop_confirm', { server: session.serverLabel }) })
    if (sure) await vault.workspaces.update({ published: false }, 'workspace.publish.stop_error')
  }

  // Safe to ask twice: preparing a folder that is already prepared does nothing.
  const restart = () => void vault.workspaces.update({ published: true }, 'workspace.publish.error')
</script>

<section class="publishing" aria-label={t('workspace.publish.section')}>
  <span class="label">{t('workspace.publish.section')}</span>
  {#if stage === 'initializing'}
    <p class="busy" role="status"><Spinner />{t('workspace.publish.preparing', { server: session.serverLabel })}</p>
    <!-- A host that restarted while preparing leaves this behind with nothing running; preparing twice is harmless. -->
    <button class="link-btn" onclick={restart}>{t('workspace.publish.restart')}</button>
  {:else if stage === 'ready'}
    <p class="hint">{t('workspace.publish.ready', { branch: workspace.default_branch || t('workspace.publish.no_branch') })}</p>
    <span class="label">{t('workspace.publish.url')}</span>
    <div class="copyable">
      <code>{url}</code>
      <button class="icon-btn small" title={t('workspace.publish.copy_url')} aria-label={t('workspace.publish.copy_url')} onclick={() => void copy(url)}><Copy size={13} /></button>
    </div>
    <span class="label">{t('workspace.publish.command')}</span>
    <div class="copyable">
      <code>{command}</code>
      <button class="icon-btn small" title={t('workspace.publish.copy_command')} aria-label={t('workspace.publish.copy_command')} onclick={() => void copy(command)}><Copy size={13} /></button>
    </div>
    <p class="hint">{t('workspace.publish.token_hint', { token: TOKEN_PLACEHOLDER })}</p>
    <button class="link-btn" onclick={() => void stop()}>{t('workspace.publish.stop')}</button>
  {:else}
    <p class="hint">{t('workspace.publish.hint')}</p>
    {#if stage === 'error' && workspace.git_serve_error}
      <p class="warning" role="alert"><TriangleAlert size={12} /> {workspace.git_serve_error}</p>
    {/if}
    <div class="action-row">
      <button class="btn primary" onclick={() => (asking = true)}><GitBranch size={13} />{t(stage === 'error' ? 'workspace.publish.retry' : 'workspace.publish.open')}</button>
    </div>
  {/if}
</section>

<WorkspaceLocalCopy repoId={vault.repoId} {workspace} {name} />

{#if asking}
  <WorkspacePublishDialog {vault} projectId={workspace.project_id} onclose={() => (asking = false)} />
{/if}

<style>
  .publishing {
    display: flex;
    flex-direction: column;
    gap: 0.4rem;
    padding: 0.6rem 0 0;
    border-top: 1px solid var(--border);
  }
  p {
    margin: 0;
  }
  .label {
    color: var(--text-muted);
    font-size: 0.7rem;
    letter-spacing: 0.04em;
    text-transform: uppercase;
  }
  .hint,
  .busy {
    color: var(--text-muted);
    font-size: 0.78rem;
  }
  .busy {
    display: flex;
    align-items: center;
    gap: 0.35rem;
  }
  .warning {
    display: flex;
    align-items: center;
    gap: 0.3rem;
    color: var(--danger);
    font-size: 0.75rem;
  }
  .action-row {
    display: flex;
    flex-wrap: wrap;
    gap: 0.35rem;
  }
  .copyable {
    display: flex;
    align-items: flex-start;
    gap: 0.25rem;
  }
  code {
    flex: 1;
    min-width: 0;
    padding: 0.3rem 0.45rem;
    background: var(--bg-base);
    border: 1px solid var(--border-muted);
    border-radius: 4px;
    color: var(--text-primary);
    font-family: var(--font-mono);
    font-size: 0.72rem;
    overflow-wrap: anywhere;
    user-select: all;
  }
  .link-btn {
    align-self: flex-start;
    padding: 0;
    background: none;
    border: none;
    color: var(--text-muted);
    font-size: 0.72rem;
    text-decoration: underline;
    cursor: pointer;
  }
  .link-btn:hover {
    color: var(--text-primary);
  }
</style>
