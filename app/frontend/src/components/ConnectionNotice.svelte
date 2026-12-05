<script lang="ts">
  import { CircleArrowUp, TriangleAlert, WifiOff, X } from 'lucide-svelte'
  import { access } from '../lib/access.svelte'
  import { PROTOCOL } from '../lib/api/pairing'
  import { t } from '../lib/i18n'
  import { offline, workOffline } from '../lib/offline.svelte'

  // What the user should know about the line to the server: that it has
  // dropped (it reconnects by itself; Try again does so now, and with
  // cards kept on this device they can be worked on meanwhile), and that
  // the server and this page were built for different versions of the
  // API. Neither stops the app being used. In a browser, that the server
  // came back on a newer BRUV (it was updated) and this page is older:
  // Reload brings it in line.
  const SKEW_DISMISSED_KEY = 'bruv-skew-dismissed'

  // Dismissing is remembered for this pair of versions only: the notice
  // comes back when either side changes.
  const pair = $derived(`${PROTOCOL}|${access.serverProtocol}`)
  let dismissed = $state(localStorage.getItem(SKEW_DISMISSED_KEY))

  function dismiss(): void {
    dismissed = pair
    localStorage.setItem(SKEW_DISMISSED_KEY, pair)
  }
</script>

<div class="notices">
  {#if access.lost}
    <div class="notice lost" role="status">
      <WifiOff size={16} />
      <span>{t('connection.lost')}</span>
      <button class="btn" title={t('connection.retry_hint')} onclick={() => access.retry()}>{t('common.retry')}</button>
      {#if offline.cards.length > 0 && !offline.working}
        <button class="btn" title={t('offline.work_hint')} onclick={() => workOffline()}>{t('offline.work')}</button>
      {/if}
    </div>
  {/if}
  {#if access.upgraded}
    <div class="notice upgraded" role="status">
      <CircleArrowUp size={16} />
      <span>{t('connection.updated')}</span>
      <button class="btn primary" onclick={() => location.reload()}>{t('connection.reload')}</button>
    </div>
  {:else if access.skew && dismissed !== pair}
    <div class="notice skew" role="status">
      <TriangleAlert size={16} />
      <span>{t(access.skew === 'older' ? 'connection.skew_older' : 'connection.skew_newer')}</span>
      {#if access.skew === 'newer'}
        <button class="btn" onclick={() => location.reload()}>{t('connection.reload')}</button>
      {/if}
      <button class="icon-btn" title={t('common.dismiss')} aria-label={t('common.dismiss')} onclick={dismiss}><X size={16} /></button>
    </div>
  {/if}
</div>

<style>
  .notices {
    position: fixed;
    bottom: var(--space-4);
    left: var(--space-4);
    z-index: 1500;
    display: grid;
    gap: var(--space-2);
    max-width: min(28rem, calc(100% - 2 * var(--space-4)));
  }
  .notice {
    display: flex;
    gap: var(--space-2);
    align-items: center;
    padding: var(--space-2) var(--space-3);
    border: 1px solid;
    border-radius: var(--radius);
    box-shadow: 0 4px 16px var(--shadow);
    font-size: var(--text-sm);
  }
  .notice span {
    flex: 1;
  }
  .lost {
    background: var(--danger-bg);
    border-color: var(--danger-border);
    color: var(--danger-text);
  }
  .upgraded {
    background: var(--bg-elevated);
    border-color: var(--accent);
    color: var(--text-body);
  }
  .skew {
    background: var(--warning-bg);
    border-color: var(--warning-border);
    color: var(--warning-text);
  }
</style>
