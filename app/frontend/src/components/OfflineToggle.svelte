<script lang="ts">
  import { Cloud, CloudOff } from 'lucide-svelte'
  import { askConfirm } from '../lib/confirm.svelte'
  import { t } from '../lib/i18n'
  import { offline, setKept } from '../lib/offline.svelte'

  // Keeps a card on this device, so it can be read and edited with the
  // server out of reach. Pressed again it stops keeping it, asking first
  // when the card has changes that have not reached the server: they
  // would be lost. It is not shown where the server cannot go out of
  // reach (the desktop app with its own).
  interface Props {
    cardId: string
    title: string
  }
  let { cardId, title }: Props = $props()

  const kept = $derived(offline.isMarked(cardId))
  let busy = $state(false)
  const hint = $derived(t(offline.working ? 'offline.toggle.working' : kept ? 'offline.toggle.on' : 'offline.toggle.off'))

  async function toggle(): Promise<void> {
    if (busy) return
    busy = true
    try {
      const status = offline.summary(cardId)?.status
      const unsent = kept && status !== undefined && status !== 'synced'
      if (unsent && !(await askConfirm({ title: t('offline.drop.title'), message: t('offline.drop.message', { title }), confirmLabel: t('offline.drop.confirm') }))) return
      await setKept(cardId, title, !kept)
    } finally {
      busy = false
    }
  }
</script>

{#if offline.scope}
  <button class="icon-btn" aria-pressed={kept} disabled={busy || offline.working} title={hint} aria-label={t('offline.toggle.label')} onclick={() => void toggle()}>
    {#if kept}<CloudOff size={16} />{:else}<Cloud size={16} />{/if}
  </button>
{/if}
