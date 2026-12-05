<script lang="ts">
  import { CloudDownload } from 'lucide-svelte'
  import { t } from '../lib/i18n'
  import { keepAll, offline } from '../lib/offline.svelte'
  import Spinner from './Spinner.svelte'

  // Keeps every card of a list on this device at once: a category's,
  // before a trip. It is not shown where the server cannot go out of
  // reach (the desktop app with its own).
  interface Props {
    cardIds: readonly string[]
  }
  let { cardIds }: Props = $props()

  let busy = $state(false)
  const hint = $derived(t(busy ? 'offline.keep_all.busy' : cardIds.length === 0 ? 'offline.keep_all.none' : 'offline.keep_all.hint'))

  async function keep(): Promise<void> {
    busy = true
    try {
      await keepAll(cardIds)
    } finally {
      busy = false
    }
  }
</script>

{#if offline.scope}
  <button class="icon-btn" disabled={busy || cardIds.length === 0 || offline.working} title={hint} aria-label={t('offline.keep_all.label')} onclick={() => void keep()}>
    {#if busy}<Spinner />{:else}<CloudDownload size={14} />{/if}
  </button>
{/if}
