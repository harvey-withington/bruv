<script lang="ts">
  import { Download } from 'lucide-svelte'
  import { downloadText, fileStem } from '../lib/download'
  import { t } from '../lib/i18n'
  import { showToast } from '../lib/toast.svelte'
  import type { VaultStore } from '../lib/vault.svelte'
  import Spinner from './Spinner.svelte'

  // Saves the project on show as one JSON file: its categories, tags and
  // cards, with their comments. With no project on show it stays, disabled,
  // and says what it needs.
  interface Props {
    vault: VaultStore | null
    /** There is no project on show to export. */
    disabled?: boolean
  }
  let { vault, disabled = false }: Props = $props()

  let busy = $state(false)
  const hint = $derived(busy ? 'export.busy' : disabled || !vault ? 'export.no_project' : 'export.hint')

  async function save(): Promise<void> {
    if (!vault || busy) return
    busy = true
    const exported = await vault.exportProject()
    busy = false
    if (!exported) return
    const file = `${fileStem(exported.project.slug, 'project')}-export.json`
    downloadText(file, JSON.stringify(exported, null, 2), 'application/json;charset=utf-8')
    showToast(t('export.done', { file }), 'success')
  }
</script>

<button class="icon-btn" disabled={disabled || !vault || busy} title={t(hint)} aria-label={t(busy ? 'export.busy' : 'export.open')} onclick={() => void save()}>
  {#if busy}<Spinner size={16} />{:else}<Download size={16} />{/if}
</button>
