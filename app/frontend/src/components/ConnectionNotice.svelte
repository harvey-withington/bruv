<script lang="ts">
  import { CircleArrowUp, TriangleAlert, X } from 'lucide-svelte'
  import { access } from '../lib/access.svelte'
  import { PROTOCOL } from '../lib/api/pairing'
  import { t } from '../lib/i18n'
  import { offline, workOffline } from '../lib/offline.svelte'
  import { session } from '../lib/session.svelte'
  import { errorMessage, showToast } from '../lib/toast.svelte'

  // What the user should know about the line to the server, as 1.0 said
  // it. That it has dropped: 1.0's overlay over the blurred app, which
  // reconnects by itself, with Try again now, Work offline on the cards
  // kept on this device (off, saying how to keep one, while there are
  // none) and, in the desktop app using another server, going back to its
  // own. That the server and this page were built for different versions
  // of the API: 1.0's warning in the corner, until dismissed. And, in a
  // browser, that the server came back on a newer BRUV than this page:
  // Reload brings it in line.
  const SKEW_DISMISSED_KEY = 'bruv-skew-dismissed'

  // Dismissing is remembered for this pair of versions only: the notice
  // comes back when either side changes.
  const pair = $derived(`${PROTOCOL}|${access.serverProtocol}`)
  let dismissed = $state(localStorage.getItem(SKEW_DISMISSED_KEY))
  const elsewhere = $derived(session.desktop && !session.local)

  function dismiss(): void {
    dismissed = pair
    localStorage.setItem(SKEW_DISMISSED_KEY, pair)
  }

  async function useThisComputer(): Promise<void> {
    try {
      await session.shell?.updateActiveConnection('')
    } catch (error) {
      showToast(t('servers.error.use', { error: errorMessage(error) }), 'error')
      return
    }
    await session.restart()
  }
</script>

{#if access.lost && !offline.working}
  <div class="overlay" role="alertdialog" aria-modal="true" aria-label={t('connection.lost_title')}>
    <div class="panel">
      <h2>{t('connection.lost_title')}</h2>
      <p>{t(elsewhere ? 'connection.lost_body' : 'connection.lost_body_remote', { name: session.serverLabel })}</p>
      <div class="actions">
        <button class="primary" title={t('connection.retry_hint')} onclick={() => access.retry()}>{t('common.retry')}</button>
        <button class="secondary" title={t('offline.work_hint')} disabled={offline.cards.length === 0} onclick={() => workOffline()}>
          {t('offline.work_offline', { count: offline.cards.length })}
        </button>
        {#if elsewhere}
          <button class="secondary" onclick={() => void useThisComputer()}>{t('servers.use_this_computer', { name: session.localPlace })}</button>
        {/if}
      </div>
      {#if offline.cards.length === 0}
        <p class="hint">{t('offline.view.none')}</p>
      {/if}
    </div>
  </div>
{/if}

{#if access.upgraded}
  <div class="banner upgraded" role="status">
    <CircleArrowUp size={16} />
    <span class="banner-text">{t('connection.updated')}</span>
    <button class="banner-btn" onclick={() => location.reload()}>{t('connection.reload')}</button>
  </div>
{:else if access.skew && dismissed !== pair}
  <div class="banner" role="status">
    <TriangleAlert size={16} />
    <span class="banner-text">{t(access.skew === 'older' ? 'connection.skew_older' : 'connection.skew_newer')}</span>
    {#if access.skew === 'newer'}
      <button class="banner-btn" onclick={() => location.reload()}>{t('connection.reload')}</button>
    {/if}
    <button class="banner-dismiss" title={t('common.dismiss')} aria-label={t('common.dismiss')} onclick={dismiss}><X size={14} /></button>
  </div>
{/if}

<style>
  .overlay {
    position: fixed;
    inset: 0;
    z-index: 2000;
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 2rem;
    background: color-mix(in srgb, var(--bg-base) 55%, transparent);
    backdrop-filter: blur(8px);
  }
  .panel {
    width: 100%;
    max-width: 420px;
    padding: 1.75rem;
    background: var(--bg-elevated);
    border: 1px solid var(--border);
    border-radius: 12px;
    box-shadow: 0 20px 60px var(--shadow-lg);
    text-align: center;
  }
  h2 {
    margin: 0 0 0.5rem;
    color: var(--text-primary);
    font-size: 1.15rem;
  }
  p {
    margin: 0 0 1.25rem;
    color: var(--text-secondary);
    font-size: 0.9rem;
    line-height: 1.5;
  }
  .actions {
    display: flex;
    flex-wrap: wrap;
    justify-content: center;
    gap: 0.6rem;
  }
  .actions button {
    padding: 0.55rem 1.15rem;
    border: 1px solid var(--border);
    border-radius: 8px;
    font: inherit;
    font-size: 0.85rem;
    font-weight: 600;
    cursor: pointer;
  }
  .primary {
    background: var(--accent);
    border-color: var(--accent);
    color: var(--on-color);
  }
  .secondary {
    background: transparent;
    color: var(--text-primary);
  }
  .secondary:hover:not(:disabled) {
    background: var(--bg-base);
  }
  .secondary:disabled {
    opacity: 0.55;
    cursor: default;
  }
  .hint {
    margin: 1rem 0 0;
    color: var(--text-muted);
    font-size: 0.8rem;
  }
  /* 1.0's server-outdated warning, bottom left: above the card dialog, below confirms and toasts. */
  .banner {
    position: fixed;
    bottom: 1.5rem;
    left: 1.5rem;
    z-index: 1500;
    display: flex;
    align-items: flex-start;
    gap: 0.5rem;
    max-width: min(28rem, calc(100vw - 3rem));
    padding: 0.6rem 0.75rem;
    background: var(--warning-bg);
    border: 1px solid var(--warning-border);
    border-radius: 6px;
    box-shadow: 0 4px 16px var(--shadow-lg);
    color: var(--warning-text);
    font-size: 0.8rem;
    line-height: 1.4;
  }
  .banner.upgraded {
    background: var(--bg-elevated);
    border-color: var(--accent);
    color: var(--text-body);
  }
  .banner-text {
    flex: 1;
  }
  .banner-btn {
    flex-shrink: 0;
    padding: 0.1rem 0.5rem;
    background: none;
    border: 1px solid currentColor;
    border-radius: 4px;
    color: inherit;
    font-size: 0.75rem;
    cursor: pointer;
  }
  .banner-dismiss {
    display: flex;
    flex-shrink: 0;
    padding: 0.1rem;
    background: none;
    border: none;
    border-radius: 4px;
    color: inherit;
    cursor: pointer;
  }
  .banner-dismiss:hover {
    background: var(--warning-border);
  }
</style>
