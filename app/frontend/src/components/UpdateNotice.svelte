<script lang="ts">
  import { CircleArrowUp, Download, ExternalLink, TriangleAlert } from 'lucide-svelte'
  import { t } from '../lib/i18n'
  import { updates } from '../lib/updates.svelte'
  import Spinner from './Spinner.svelte'

  // A newer BRUV (decision 0007): above the sidebar's footer on the
  // desktop, atop the screen on the phone. Update now, and what's new on
  // its release page; then how it is getting on (downloading, installing:
  // BRUV restarts in a moment), or why it failed. Where the server's
  // computer can't install it itself, why, with its download instead.
  // Nothing while there is no newer release. Folded, the sidebar has room
  // for the icon alone, which updates. 1.0 said a newer release only in
  // About: this looks like that box.
  interface Props {
    /** On the folded sidebar: the icon alone. */
    collapsed?: boolean
  }
  let { collapsed = false }: Props = $props()

  const status = $derived(updates.status)
  const version = $derived(updates.version)
  const url = $derived(status?.latest?.url ?? '')
  const busy = $derived(status?.state === 'downloading' || status?.state === 'installing')
  const failed = $derived(status?.state === 'error' || !!status?.blocked)
</script>

{#if status && updates.pending}
  {#if collapsed}
    <button class="fold" disabled={busy || !!status.blocked} title={t('update.available', { version })} aria-label={t('update.now')} onclick={() => void updates.install()}>
      {#if busy}<Spinner size={16} />{:else}<CircleArrowUp size={16} />{/if}
    </button>
  {:else}
    <div class="update" class:failed role="status">
      {#if status.state === 'downloading'}
        <p><Spinner /><span>{t('update.downloading', { version, percent: status.percent })}</span></p>
      {:else if status.state === 'installing'}
        <p><Spinner /><span>{t('update.installing', { version })}</span></p>
      {:else if status.blocked}
        <p><TriangleAlert size={14} /><span>{t(`update.blocked.${status.blocked}`, { version })}</span></p>
        {#if url}
          <div class="acts"><a class="btn primary" href={url} target="_blank" rel="noopener noreferrer"><Download size={14} />{t('update.download')}</a></div>
        {/if}
      {:else}
        <p>
          {#if status.state === 'error'}<TriangleAlert size={14} />{:else}<CircleArrowUp size={14} />{/if}
          <span>{status.state === 'error' ? t('update.failed', { version, error: status.error ?? '' }) : t(status.auto ? 'update.available_auto' : 'update.available', { version })}</span>
        </p>
        <div class="acts">
          <button class="btn primary" onclick={() => void updates.install()}>{t(status.state === 'error' ? 'common.retry' : 'update.now')}</button>
          {#if url}
            <a class="btn" href={url} target="_blank" rel="noopener noreferrer"><ExternalLink size={14} />{t('update.whats_new')}</a>
          {/if}
        </div>
      {/if}
    </div>
  {/if}
{/if}

<style>
  /* 1.0 had no notice of its own: it wears 1.0's About box for a newer release, and its error box. */
  .update {
    display: flex;
    flex: none;
    flex-direction: column;
    gap: 0.55rem;
    margin: var(--space-2);
    padding: 0.7rem 0.9rem;
    background: color-mix(in srgb, var(--warning) 10%, transparent);
    border: 1px solid color-mix(in srgb, var(--warning) 40%, var(--border));
    border-radius: 6px;
    color: var(--text-primary);
    font-size: 0.78rem;
  }
  .update.failed {
    background: color-mix(in srgb, var(--danger) 10%, transparent);
    border-color: color-mix(in srgb, var(--danger) 40%, var(--border));
  }
  p {
    display: flex;
    align-items: flex-start;
    gap: 0.6rem;
    margin: 0;
  }
  /* An error can carry a long unbroken run: it wraps inside the notice. */
  p span {
    min-width: 0;
    overflow-wrap: anywhere;
  }
  p :global(svg),
  p :global(.spinner) {
    flex: none;
    margin-top: 2px;
  }
  .acts {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-1);
  }
  .acts .btn {
    text-decoration: none;
  }
  .fold {
    display: flex;
    align-self: center;
    padding: 0.35rem;
    background: none;
    border: none;
    border-radius: 6px;
    color: var(--accent-light);
    cursor: pointer;
  }
  .fold:hover:not(:disabled) {
    background: var(--bg-subtle-hover);
  }
</style>
