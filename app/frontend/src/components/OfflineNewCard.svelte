<script lang="ts">
  import { Plus } from 'lucide-svelte'
  import { t } from '../lib/i18n'
  import { offline } from '../lib/offline.svelte'
  import { errorMessage, showToast } from '../lib/toast.svelte'

  // 1.0's "New card" while working offline: type a title, Enter (or the
  // button) makes the card on this device, in the Inbox, created on the
  // server on the next sync, and hands it on to be opened. Escape clears.
  interface Props {
    oncreated: (cardId: string) => void
  }
  let { oncreated }: Props = $props()

  let title = $state('')
  let busy = $state(false)

  async function create(): Promise<void> {
    const name = title.trim()
    if (!name || busy) return
    busy = true
    try {
      const card = await offline.createOffline(name)
      title = ''
      oncreated(card.id)
    } catch (error) {
      showToast(t('offline.error.create', { error: errorMessage(error) }), 'error')
    } finally {
      busy = false
    }
  }

  function onkeydown(event: KeyboardEvent): void {
    if (event.isComposing) return
    if (event.key === 'Enter') {
      event.preventDefault()
      void create()
    } else if (event.key === 'Escape' && title) {
      event.preventDefault()
      event.stopPropagation()
      title = ''
    }
  }
</script>

<div class="new-card">
  <input class="new-card-input" bind:value={title} {onkeydown} placeholder={t('offline.new.placeholder')} aria-label={t('offline.new.placeholder')} />
  <button class="btn primary" disabled={!title.trim() || busy} onclick={() => void create()}><Plus size={14} />{t('offline.new.create')}</button>
</div>

<style>
  .new-card {
    display: flex;
    gap: 0.5rem;
    max-width: 760px;
    width: 100%;
    margin: 0 auto 1rem;
  }
  .new-card-input {
    flex: 1;
    min-width: 0;
    padding: 0.45rem 0.65rem;
    background: var(--bg-elevated);
    border: 1px solid var(--border);
    border-radius: 6px;
    color: var(--text-primary);
    font: inherit;
    font-size: 0.85rem;
    outline: none;
  }
  .new-card-input:focus {
    border-color: var(--accent);
  }
</style>
