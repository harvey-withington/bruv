<script lang="ts">
  import { ArrowLeft, CloudOff, RefreshCw } from 'lucide-svelte'
  import { formatSize } from '../lib/files'
  import { t } from '../lib/i18n'
  import { isIosBrowserTab, offline, offlineView } from '../lib/offline.svelte'
  import { placesText, statusText } from '../lib/offline/text'
  import { session } from '../lib/session.svelte'
  import type { VaultStore } from '../lib/vault.svelte'
  import OfflineNewCard from './OfflineNewCard.svelte'

  // 1.0's offline view: the cards kept on this device, each opening in the
  // usual card dialog (answered from the device's copy). It stays up once
  // the server is back: edits sync by themselves and the person returns to
  // their projects when ready, which after an outage starts the app afresh
  // so everything is read from the server again.
  interface Props {
    vault: VaultStore
    onopencard: (cardId: string) => void
  }
  let { vault, onopencard }: Props = $props()

  const total = $derived(offline.cards.reduce((sum, card) => sum + card.bytes, 0))
  const settled = $derived(offline.cards.every((card) => card.status === 'synced'))
  /** The server by name, or by address where it has none (the app's own, a browser's). */
  const server = $derived(session.serverName || session.serverUrl.replace(/^https?:\/\//, '').replace(/\/$/, ''))

  function back(): void {
    if (offlineView.afterOutage) void session.restart()
    else offlineView.close()
  }
</script>

<div class="offline-workspace">
  <header class="ow-header">
    <CloudOff size={20} />
    <div class="ow-heading">
      <h1>{t(offline.working ? 'offline.view.title_working' : 'offline.view.title')}</h1>
      <p>
        {#if offline.working}
          {t('offline.view.working', { count: offline.cards.length, server, size: formatSize(total) })}
        {:else if offline.syncing}
          {t('offline.view.syncing', { server })}
        {:else if settled}
          {t('offline.view.synced', { server })}
        {:else}
          {t('offline.view.attention')}
        {/if}
      </p>
    </div>
    <div class="ow-actions">
      {#if offline.working}
        <button class="btn" onclick={() => session.reconnect()}><RefreshCw size={14} />{t('offline.view.try')}</button>
      {:else}
        <button class="btn primary" disabled={offline.syncing} onclick={back}><ArrowLeft size={14} />{t('offline.view.back')}</button>
      {/if}
    </div>
  </header>

  {#if isIosBrowserTab()}
    <p class="ow-warning form-warning">{t('offline.view.ios_tab')}</p>
  {/if}

  {#if offline.working}
    <OfflineNewCard oncreated={onopencard} />
  {/if}

  {#if offline.cards.length === 0}
    <p class="ow-empty">{t('offline.view.none')}</p>
  {:else}
    <ul class="ow-list">
      {#each offline.cards as card (card.cardId)}
        {@const places = placesText(card.categoryIds, (id) => vault.categoryPath(id))}
        <li>
          <button class="ow-row" onclick={() => onopencard(card.cardId)}>
            <span class="ow-text">
              <span class="ow-title">{card.title}</span>
              {#if places}<span class="ow-place">{places}</span>{/if}
            </span>
            <span class="ow-status" class:warn={card.status === 'conflict' || card.status === 'error'} class:pending={card.status === 'pending'}>{statusText(card, offline.working)}</span>
          </button>
        </li>
      {/each}
    </ul>
  {/if}
</div>

<style>
  .offline-workspace {
    box-sizing: border-box;
    height: 100%;
    padding: 2rem clamp(1rem, 6vw, 4rem);
    overflow-y: auto;
    background: var(--bg-base);
  }
  .ow-header {
    display: flex;
    align-items: center;
    gap: 0.9rem;
    max-width: 760px;
    margin: 0 auto 1.5rem;
    color: var(--text-secondary);
  }
  .ow-heading {
    flex: 1;
    min-width: 0;
  }
  .ow-heading h1 {
    margin: 0;
    color: var(--text-primary);
    font-size: 1.2rem;
    font-weight: 600;
  }
  .ow-heading p {
    margin: 0.2rem 0 0;
    color: var(--text-muted);
    font-size: 0.82rem;
  }
  .ow-actions {
    flex-shrink: 0;
  }
  .ow-warning {
    max-width: 760px;
    margin: 0 auto 1rem;
  }
  .ow-empty {
    max-width: 760px;
    margin: 0 auto;
    color: var(--text-muted);
    font-size: 0.85rem;
  }
  .ow-list {
    display: flex;
    flex-direction: column;
    gap: 0.4rem;
    max-width: 760px;
    margin: 0 auto;
    padding: 0;
    list-style: none;
  }
  .ow-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 1rem;
    width: 100%;
    padding: 0.75rem 1rem;
    background: var(--bg-surface);
    border: 1px solid var(--border);
    border-radius: 8px;
    color: var(--text-primary);
    font: inherit;
    text-align: left;
    cursor: pointer;
  }
  .ow-row:hover,
  .ow-row:focus-visible {
    background: var(--bg-hover);
  }
  .ow-text {
    display: flex;
    flex-direction: column;
    gap: 0.15rem;
    min-width: 0;
  }
  .ow-title {
    overflow: hidden;
    font-size: 0.9rem;
    font-weight: 500;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .ow-place {
    color: var(--text-muted);
    font-size: 0.75rem;
    white-space: pre-line;
    overflow-wrap: anywhere;
  }
  .ow-status {
    flex-shrink: 0;
    color: var(--text-muted);
    font-size: 0.75rem;
  }
  .ow-status.pending {
    color: var(--accent);
  }
  .ow-status.warn {
    color: var(--warning);
  }
</style>
