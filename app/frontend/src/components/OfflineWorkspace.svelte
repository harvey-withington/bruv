<script lang="ts">
  import { ArrowLeft, CloudOff, Plus, RefreshCw } from 'lucide-svelte'
  import { formatSize } from '../lib/files'
  import { t } from '../lib/i18n'
  import { isIosBrowserTab, offline, offlineView } from '../lib/offline.svelte'
  import { placesText, statusText } from '../lib/offline/text'
  import { session } from '../lib/session.svelte'
  import { errorMessage, showToast } from '../lib/toast.svelte'
  import type { VaultStore } from '../lib/vault.svelte'

  // The cards kept on this device, each opening in the usual card dialog
  // (answered from the device's copy). It is what the app shows while
  // working offline, and it stays up once the server is back: edits go
  // home by themselves and the person returns to their projects when
  // ready, which after an outage starts the app afresh so everything is
  // read from the server again.
  interface Props {
    vault: VaultStore
    onopencard: (cardId: string) => void
  }
  let { vault, onopencard }: Props = $props()

  let title = $state('')
  let creating = $state(false)
  const total = $derived(offline.cards.reduce((sum, card) => sum + card.bytes, 0))
  const settled = $derived(offline.cards.every((card) => card.status === 'synced'))
  const standing = $derived(offline.working ? 'working' : offline.syncing ? 'syncing' : settled ? 'synced' : 'attention')

  function back(): void {
    if (offlineView.afterOutage) void session.restart()
    else offlineView.close()
  }

  async function create(event: SubmitEvent): Promise<void> {
    event.preventDefault()
    const wanted = title.trim()
    if (!wanted || creating) return
    creating = true
    try {
      const card = await offline.createOffline(wanted)
      title = ''
      onopencard(card.id)
    } catch (error) {
      showToast(t('offline.error.create', { error: errorMessage(error) }), 'error')
    } finally {
      creating = false
    }
  }
</script>

<main class="offline">
  <header>
    <CloudOff size={20} />
    <div class="heading">
      <h1>{t(offline.working ? 'offline.view.title_working' : 'offline.view.title')}</h1>
      <p>
        {#if standing === 'working'}
          {t('offline.view.working', { count: offline.cards.length, size: formatSize(total) })}
        {:else}
          {t(`offline.view.${standing}`)}
        {/if}
      </p>
    </div>
    {#if offline.working}
      <button class="btn" title={t('connection.retry_hint')} onclick={() => session.reconnect()}><RefreshCw size={14} />{t('offline.view.try')}</button>
    {:else}
      <button class="btn primary" disabled={offline.syncing} onclick={back}><ArrowLeft size={14} />{t('offline.view.back')}</button>
    {/if}
  </header>

  {#if isIosBrowserTab()}
    <p class="form-warning">{t('offline.view.ios_tab')}</p>
  {/if}

  {#if offline.working}
    <form onsubmit={(event) => void create(event)}>
      <input class="field" bind:value={title} placeholder={t('offline.new.placeholder')} aria-label={t('offline.new.label')} />
      <button class="btn" disabled={!title.trim() || creating}><Plus size={14} />{t('common.add')}</button>
    </form>
    <p class="form-hint">{t('offline.new.hint')}</p>
  {/if}

  {#if offline.cards.length === 0}
    <p class="empty-note">{t('offline.view.none')}</p>
  {:else}
    <ul>
      {#each offline.cards as card (card.cardId)}
        <li>
          <button class="row" onclick={() => onopencard(card.cardId)}>
            <span class="text">
              <span class="title">{card.title}</span>
              <span class="place">{placesText(card.categoryIds, (id) => vault.categoryPath(id))}</span>
            </span>
            <span class="status {card.status}">{statusText(card, offline.working)}</span>
          </button>
        </li>
      {/each}
    </ul>
  {/if}
</main>

<style>
  .offline {
    display: flex;
    flex-direction: column;
    gap: var(--space-3);
    box-sizing: border-box;
    width: 100%;
    max-width: 48rem;
    height: 100%;
    margin: 0 auto;
    padding: var(--space-5) var(--space-4);
    overflow-y: auto;
  }
  header {
    display: flex;
    gap: var(--space-3);
    align-items: center;
    color: var(--text-secondary);
  }
  .heading {
    flex: 1;
    min-width: 0;
  }
  h1 {
    margin: 0;
    color: var(--text-primary);
    font-size: var(--text-lg);
  }
  .heading p {
    margin: var(--space-1) 0 0;
    color: var(--text-muted);
    font-size: var(--text-sm);
  }
  header .btn {
    flex: none;
  }
  form {
    display: flex;
    gap: var(--space-2);
  }
  form .field {
    flex: 1;
  }
  ul {
    display: grid;
    gap: var(--space-2);
    margin: 0;
    padding: 0;
    list-style: none;
  }
  .row {
    display: flex;
    gap: var(--space-3);
    align-items: center;
    justify-content: space-between;
    width: 100%;
    padding: var(--space-3) var(--space-4);
    background: var(--bg-surface);
    border: 1px solid var(--border);
    border-radius: var(--radius);
    color: var(--text-primary);
    text-align: left;
  }
  .row:hover,
  .row:focus-visible {
    background: var(--bg-hover);
  }
  .text {
    display: flex;
    flex-direction: column;
    gap: var(--space-1);
    min-width: 0;
  }
  .title {
    overflow: hidden;
    font-weight: 500;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .place {
    color: var(--text-muted);
    font-size: var(--text-sm);
    white-space: pre-line;
    overflow-wrap: anywhere;
  }
  .status {
    flex: none;
    color: var(--text-muted);
    font-size: var(--text-sm);
  }
  .status.pending {
    color: var(--accent);
  }
  .status.conflict,
  .status.error {
    color: var(--warning);
  }
</style>
