<script lang="ts">
  import { Pause, Pencil, Play, X } from 'lucide-svelte'
  import type { RepoInfo } from '../lib/api/contract.gen'
  import { askConfirm } from '../lib/confirm.svelte'
  import { t } from '../lib/i18n'
  import { session } from '../lib/session.svelte'
  import { errorMessage, showToast } from '../lib/toast.svelte'
  import InlineEdit from './InlineEdit.svelte'

  // One vault in the connection & vault picker, as 1.0's repo row: a dot
  // that says whether it is on, its name (opens it), then turn it off or
  // on, rename it in place, and remove it from the list (its folder stays).
  interface Props {
    repo: RepoInfo
    /** Called once the vault has been opened. */
    onopened: () => void
  }
  let { repo, onopened }: Props = $props()

  let renaming = $state(false)

  function open(): void {
    if (repo.disabled) {
      showToast(t('picker.disabled_hint'), 'info')
      return
    }
    session.open(repo.id)
    onopened()
  }

  async function attempt(failKey: string, change: () => Promise<void>): Promise<void> {
    try {
      await change()
    } catch (error) {
      showToast(t(failKey, { error: errorMessage(error) }), 'error')
    }
  }

  function rename(name: string): void {
    renaming = false
    void attempt('picker.error.rename', async () => {
      await session.updateRepo(repo.id, { name })
      showToast(t('picker.renamed'), 'success')
    })
  }

  async function remove(): Promise<void> {
    const sure = await askConfirm({ title: t('picker.remove_title', { name: repo.name }), message: t('picker.remove_message'), confirmLabel: t('picker.remove_action') })
    if (sure) await attempt('picker.error.remove', () => session.removeRepo(repo.id))
  }
</script>

<div class="row" class:disabled={repo.disabled}>
  {#if renaming}
    <span class="dot" class:on={!repo.disabled}></span>
    <InlineEdit value={repo.name} label={t('vault.name')} selectAll oncommit={rename} oncancel={() => (renaming = false)} />
  {:else}
    <button class="pick" aria-current={repo.id === session.vault?.repoId ? 'true' : undefined} onclick={open}>
      <span class="dot" class:on={!repo.disabled}></span>
      <span class="name">{repo.name}</span>
      {#if repo.disabled}<span class="tag">{t('picker.disabled')}</span>{/if}
    </button>
    <button class="act" title={t(repo.disabled ? 'picker.enable' : 'picker.disable')} aria-label={t(repo.disabled ? 'picker.enable' : 'picker.disable')} onclick={() => void attempt('picker.error.toggle', () => session.setRepoDisabled(repo.id, !repo.disabled))}>
      {#if repo.disabled}<Play size={11} />{:else}<Pause size={11} />{/if}
    </button>
    <button class="act" title={t('picker.rename')} aria-label={t('picker.rename')} onclick={() => (renaming = true)}><Pencil size={11} /></button>
    <button class="act danger" title={t('picker.remove')} aria-label={t('picker.remove')} onclick={() => void remove()}><X size={11} /></button>
  {/if}
</div>

<style>
  .row {
    display: flex;
    align-items: center;
    gap: 0.4rem;
    padding: 0.3rem 0.4rem;
    border-radius: 4px;
  }
  .row:hover {
    background: var(--bg-base);
  }
  .pick {
    display: flex;
    flex: 1;
    align-items: center;
    gap: 0.4rem;
    min-width: 0;
    padding: 0.15rem 0;
    background: none;
    border: none;
    color: inherit;
    text-align: left;
    cursor: pointer;
  }
  .name {
    min-width: 0;
    overflow: hidden;
    color: var(--text-strong);
    font-size: 0.85rem;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .pick[aria-current] .name {
    font-weight: 600;
  }
  .disabled .name {
    color: var(--text-muted);
  }
  .tag {
    padding: 0.05rem 0.35rem;
    background: var(--bg-base);
    border-radius: 999px;
    color: var(--text-muted);
    font-size: 0.6rem;
    letter-spacing: 0.04em;
    text-transform: uppercase;
  }
  .dot {
    flex: none;
    width: 8px;
    height: 8px;
    background: var(--border);
    border-radius: 50%;
  }
  .dot.on {
    background: var(--accent);
  }
  .act {
    display: inline-flex;
    align-items: center;
    padding: 0.25rem;
    background: none;
    border: none;
    border-radius: 3px;
    color: var(--text-muted);
    cursor: pointer;
  }
  .act:hover {
    background: var(--bg-base);
    color: var(--text-strong);
  }
  .act.danger:hover {
    color: var(--danger);
  }
  @media (pointer: coarse) {
    .act {
      padding: 0.6rem;
    }
  }
</style>
