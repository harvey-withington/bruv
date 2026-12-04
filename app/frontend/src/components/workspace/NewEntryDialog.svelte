<script lang="ts">
  import { submitOnEnter } from '../../lib/forms'
  import { t } from '../../lib/i18n'
  import { errorMessage } from '../../lib/toast.svelte'
  import type { VaultStore } from '../../lib/vault.svelte'
  import { childPath } from '../../lib/workspace/paths'
  import type { EntryKind } from '../../lib/workspace/workspaces.svelte'
  import Dialog from '../Dialog.svelte'

  // A new, empty file or a new folder in a workspace. The name may be a
  // path (`drafts/one.md`): the folders missing above it are made too. A
  // name already taken is refused, never written over.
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

  const id = $props.id()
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

<Dialog title={t(kind === 'file' ? 'workspace.new.file' : 'workspace.new.folder')} size="small" {onclose} onenter={submitOnEnter(() => void submit())}>
  <form class="form" onsubmit={(event) => event.preventDefault()}>
    <label class="form-label" for="{id}-name">{dir ? t('workspace.new.inside', { dir }) : t('workspace.new.at_root')}</label>
    <input id="{id}-name" class="field" type="text" autocomplete="off" spellcheck="false" data-autofocus placeholder={t(kind === 'file' ? 'workspace.new.file_placeholder' : 'workspace.new.folder_placeholder')} bind:value={name} />
    <p class="form-hint">{t(kind === 'file' ? 'workspace.new.file_hint' : 'workspace.new.folder_hint')}</p>
    {#if failure}
      <p class="form-failure" role="alert">{t('workspace.new.error', { error: failure })}</p>
    {/if}
  </form>
  {#snippet footer()}
    <button class="btn" onclick={onclose}>{t('common.cancel')}</button>
    <button class="btn primary" disabled={!ready} onclick={() => void submit()}>{t('workspace.new.create')}</button>
  {/snippet}
</Dialog>
