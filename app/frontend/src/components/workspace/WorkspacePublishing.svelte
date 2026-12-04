<script lang="ts">
  import { Copy, GitBranch } from 'lucide-svelte'
  import type { Workspace } from '../../lib/api/contract.gen'
  import { askConfirm } from '../../lib/confirm.svelte'
  import { t } from '../../lib/i18n'
  import { errorMessage, showToast } from '../../lib/toast.svelte'
  import type { VaultStore } from '../../lib/vault.svelte'
  import { cloneCommand, publishState, TOKEN_PLACEHOLDER } from '../../lib/workspace/publish'
  import Spinner from '../Spinner.svelte'
  import WorkspacePublishDialog from './WorkspacePublishDialog.svelte'

  // Publishing a workspace over git, so another device can clone a working
  // copy. The machine holding the folder prepares it in the background;
  // how far it is arrives by the vault's feed. Once ready, the address to
  // clone from is shown, with how to pass a device's token.
  interface Props {
    vault: VaultStore
    workspace: Workspace
  }
  let { vault, workspace }: Props = $props()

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
    const sure = await askConfirm({ title: t('workspace.publish.stop_title'), message: t('workspace.publish.stop_message'), confirmLabel: t('workspace.publish.stop') })
    if (sure) await vault.workspaces.update({ published: false }, 'workspace.publish.stop_error')
  }

  // Safe to ask twice: preparing a folder that is already prepared does nothing.
  const restart = () => void vault.workspaces.update({ published: true }, 'workspace.publish.error')
</script>

{#if stage === 'initializing'}
  <p class="line" role="status"><Spinner />{t('workspace.publish.preparing')}</p>
  <button class="btn" title={t('workspace.publish.restart_hint')} onclick={restart}>{t('workspace.publish.restart')}</button>
{:else if stage === 'ready'}
  <p class="form-hint">{t('workspace.publish.ready', { branch: workspace.default_branch || t('workspace.publish.no_branch') })}</p>
  <span class="form-label">{t('workspace.publish.url')}</span>
  <div class="copyable">
    <code>{url}</code>
    <button class="icon-btn" title={t('workspace.publish.copy_url')} aria-label={t('workspace.publish.copy_url')} onclick={() => void copy(url)}><Copy size={14} /></button>
  </div>
  <span class="form-label">{t('workspace.publish.command')}</span>
  <div class="copyable">
    <code>{command}</code>
    <button class="icon-btn" title={t('workspace.publish.copy_command')} aria-label={t('workspace.publish.copy_command')} onclick={() => void copy(command)}><Copy size={14} /></button>
  </div>
  <p class="form-hint">{t('workspace.publish.token_hint', { token: TOKEN_PLACEHOLDER })}</p>
  <button class="btn" onclick={() => void stop()}>{t('workspace.publish.stop')}</button>
{:else}
  <p class="form-hint">{t('workspace.publish.hint')}</p>
  {#if stage === 'error'}
    <p class="form-failure" role="alert">{t('workspace.publish.failed', { error: workspace.git_serve_error || t('workspace.publish.unknown_error') })}</p>
  {/if}
  <button class="btn" onclick={() => (asking = true)}><GitBranch size={14} />{t(stage === 'error' ? 'workspace.publish.retry' : 'workspace.publish.open')}</button>
{/if}

<div class="device">
  <button class="btn" disabled>{t('workspace.device.clone')}</button>
  <p class="form-hint">{t('workspace.device.clone_unavailable')}</p>
</div>

{#if asking}
  <WorkspacePublishDialog {vault} projectId={workspace.project_id} onclose={() => (asking = false)} />
{/if}

<style>
  .line {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    margin: 0 0 var(--space-2);
  }
  .form-label {
    display: block;
  }
  .form-hint,
  .form-failure {
    margin-bottom: var(--space-2);
  }
  .copyable {
    display: flex;
    align-items: flex-start;
    gap: var(--space-1);
    margin-bottom: var(--space-1);
  }
  code {
    flex: 1;
    min-width: 0;
    padding: var(--space-2);
    background: var(--bg-base);
    border: 1px solid var(--border-muted);
    border-radius: var(--radius-sm);
    font-family: var(--font-mono);
    font-size: var(--text-sm);
    overflow-wrap: anywhere;
    user-select: all;
  }
  .device {
    display: grid;
    justify-items: start;
    gap: var(--space-1);
    margin-top: var(--space-3);
    padding-top: var(--space-3);
    border-top: 1px solid var(--border-muted);
  }
</style>
