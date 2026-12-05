<script lang="ts">
  import { untrack } from 'svelte'
  import type { VaultStore } from '../../lib/vault.svelte'
  import { DeviceFiles } from '../../lib/workspace/deviceFiles.svelte'
  import type { OpenFile } from '../../lib/workspace/workspaces.svelte'
  import DocumentEditor from '../editor/DocumentEditor.svelte'

  // A text file of a workspace in 1.0's document editor, with the ways out
  // to this computer: open it in its own program, show it in its folder.
  interface Props {
    vault: VaultStore
    file: OpenFile
    onclose: () => void
  }
  let { vault, file, onclose }: Props = $props()

  /** The file on this computer, where it has the workspace's files. */
  const here = $derived(new DeviceFiles(vault.repoId, file.projectId, vault.workspaces.projectId === file.projectId ? (vault.workspaces.workspace?.id ?? null) : null))
  const source = untrack(() => vault.workspaces.document(file))
</script>

<DocumentEditor {source} path={file.path} {onclose} unreachable={here.why} onopenexternal={() => void here.open(file.path)} onreveal={() => void here.reveal(file.path)} />
