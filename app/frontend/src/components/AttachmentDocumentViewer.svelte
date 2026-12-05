<script lang="ts">
  import { untrack } from 'svelte'
  import type { DocumentSource, SavedAs } from '../lib/workspace/document.svelte'
  import DocumentEditor from './editor/DocumentEditor.svelte'

  // 1.0's text attachment in the document editor: the same editor as a
  // workspace file, on the attachment (VaultStore.attachmentDocument). An
  // attachment is in the vault, on no computer's disk, so there are no
  // ways out to a folder; Save as adds a copy to the card and carries on
  // in it, as 1.0 did.
  interface Props {
    /** The attachment's file name. */
    name: string
    source: DocumentSource
    onclose: () => void
  }
  let { name, source, onclose }: Props = $props()

  let opened = $state<SavedAs>(untrack(() => ({ source, path: name })))
</script>

<DocumentEditor source={opened.source} path={opened.path} {onclose} onsavedas={(saved) => (opened = saved)} />
