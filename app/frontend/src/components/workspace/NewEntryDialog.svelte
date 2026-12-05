<script lang="ts">
  import { FilePlus, FolderPlus } from 'lucide-svelte'
  import { submitOnEnter } from '../../lib/forms'
  import { t } from '../../lib/i18n'
  import { errorMessage } from '../../lib/toast.svelte'
  import type { VaultStore } from '../../lib/vault.svelte'
  import { childPath } from '../../lib/workspace/paths'
  import type { EntryKind } from '../../lib/workspace/workspaces.svelte'
  import CompactDialog from './CompactDialog.svelte'

  // 1.0's New file / New folder: one field, in the folder it was opened
  // on. The name may be a path (`drafts/one.md`): the folders missing
  // above it are made too. A name already taken is refused, never written
  // over.
  interface Props {
    vault: VaultStore
    projectId: string
    kind: EntryKind
    /** The folder it is made in; '' is the workspace's own. */
    dir: string
    /** It was made, at this path. Whoever opened the dialog closes it. */
    oncreated: (path: string, kind: EntryKind) => void
    onclose: () => void
  }
  let { vault, projectId, kind, dir, oncreated, onclose }: Props = $props()

  let name = $state('')
  let busy = $state(false)
  let failure = $state('')
  const path = $derived(childPath(dir, name))
  const ready = $derived(childPath('', name) !== '' && !busy)

  async function submit(): Promise<void> {
    if (!ready) return
    busy = true
    failure = ''
    try {
      oncreated(await vault.workspaces.createEntry(projectId, kind, path), kind)
    } catch (error) {
      failure = errorMessage(error)
    } finally {
      busy = false
    }
  }
</script>

<CompactDialog title={t(kind === 'file' ? 'workspace.new.file' : 'workspace.new.folder')} icon={kind === 'file' ? FilePlus : FolderPlus} size="fit" {onclose} onenter={submitOnEnter(() => void submit())}>
  <form class="new-entry" onsubmit={(event) => event.preventDefault()}>
    <label>
      <span>{dir ? t('workspace.new.inside', { dir }) : t('workspace.new.at_root')}</span>
      <input class="field" type="text" autocomplete="off" spellcheck="false" data-autofocus placeholder={t(kind === 'file' ? 'workspace.new.file_placeholder' : 'workspace.new.folder_placeholder')} bind:value={name} />
    </label>
    {#if failure}
      <p class="form-failure" role="alert">{t('workspace.new.error', { error: failure })}</p>
    {/if}
    <footer>
      <button type="button" class="btn subtle" onclick={onclose}>{t('common.cancel')}</button>
      <button type="button" class="btn primary" disabled={!ready} onclick={() => void submit()}>{t('workspace.new.create')}</button>
    </footer>
  </form>
</CompactDialog>

<style>
  .new-entry {
    display: flex;
    flex-direction: column;
    gap: 0.7rem;
    width: min(380px, 92vw);
    padding: 0.9rem;
  }
  .form-failure {
    margin: 0;
  }
</style>
