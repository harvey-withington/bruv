<script lang="ts">
  import { Cloud, CloudOff } from 'lucide-svelte'
  import { askConfirm } from '../lib/confirm.svelte'
  import { t } from '../lib/i18n'
  import { offline, setKept } from '../lib/offline.svelte'

  // 1.0's "Available offline" switch in the card dialog's footer: keeps the
  // card on this device, so it can be read and edited with the server out
  // of reach. Pressed again it stops keeping it, asking first when the card
  // has changes that have not synced: they would be lost. It is not shown
  // where the server cannot go out of reach (the desktop app with its own).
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
      if (unsent && !(await askConfirm({ title: t('offline.drop.title'), confirmLabel: t('offline.drop.confirm') }))) return
      await setKept(cardId, title, !kept)
    } finally {
      busy = false
    }
  }
</script>

{#if offline.scope}
  <button class="offline-toggle" class:on={kept} aria-pressed={kept} disabled={busy || offline.working} title={hint} onclick={() => void toggle()}>
    {#if kept}<CloudOff size={14} />{:else}<Cloud size={14} />{/if}
    {busy ? t('offline.busy') : t(kept ? 'offline.toggle.kept' : 'offline.toggle.label')}
  </button>
{/if}

<style>
  /* 1.0's .btn, which is smaller than 2.0's shared one. */
  .offline-toggle {
    display: inline-flex;
    align-items: center;
    gap: 0.3rem;
    padding: 0.35rem 0.75rem;
    background: var(--bg-base);
    border: 1px solid var(--border);
    border-radius: 6px;
    color: var(--text-secondary);
    font-family: inherit;
    font-size: 0.78rem;
    cursor: pointer;
  }
  .offline-toggle:hover:not(:disabled) {
    background: var(--bg-subtle-hover);
    color: var(--text-primary);
  }
  .offline-toggle:disabled {
    opacity: 0.6;
    cursor: default;
  }
  .offline-toggle.on {
    border-color: var(--accent);
    color: var(--accent);
  }
</style>
