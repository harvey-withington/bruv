<script lang="ts">
  import { CircleAlert, CircleCheck, Download } from 'lucide-svelte'
  import { t } from '../lib/i18n'
  import { updates } from '../lib/updates.svelte'

  // About's word on updates, as 1.0's box under its buttons: up to date,
  // a newer one (Update now, which the server's computer installs by
  // itself; its release notes; or, where it can't install it, its
  // download), or why the check failed. Said once a check has been made,
  // in About or by BRUV itself; nothing before.
  const status = $derived(updates.status)
  const checked = $derived(!!status?.checked_at && status.state !== 'checking')
  const url = $derived(status?.latest?.url ?? '')
  const installable = $derived(!!status && !status.blocked && status.state !== 'downloading' && status.state !== 'installing')
</script>

{#if updates.checkError}
  <div class="update-result error" role="alert">
    <CircleAlert size={16} />
    <div class="update-body">
      <p class="update-headline">{t('about.update.error')}</p>
      <p class="update-sub">{updates.checkError}</p>
    </div>
  </div>
{:else if status && updates.pending}
  <div class="update-result available" role="status">
    <Download size={16} />
    <div class="update-body">
      <p class="update-headline">{t('about.update.available', { version: updates.version })}</p>
      <p class="update-sub">{t('about.update.current', { version: status.current })}</p>
      {#if installable}
        {#if url}
          <a class="update-notes" href={url} target="_blank" rel="noopener noreferrer">{t('about.update.release_notes')}</a>
        {/if}
        <button type="button" class="update-download-btn" onclick={() => void updates.install()}>
          <Download size={14} />
          <span>{t('update.now')}</span>
        </button>
      {:else if status.blocked && url}
        <a class="update-download-btn" href={url} target="_blank" rel="noopener noreferrer">
          <Download size={14} />
          <span>{t('about.update.download')}</span>
        </a>
      {/if}
    </div>
  </div>
{:else if checked && status}
  <div class="update-result up-to-date" role="status">
    <CircleCheck size={16} />
    <div class="update-body">
      <p class="update-headline">{t('about.update.up_to_date')}</p>
      <p class="update-sub">{t('about.update.up_to_date_sub', { version: status.current })}</p>
    </div>
  </div>
{/if}

<style>
  .update-result {
    display: flex;
    gap: 0.6rem;
    padding: 0.7rem 0.9rem;
    border-radius: 6px;
    margin-bottom: 1rem;
    border: 1px solid var(--border);
    align-items: flex-start;
    color: var(--text-primary);
  }
  .update-result :global(svg) {
    flex: none;
  }
  .up-to-date {
    background: color-mix(in srgb, var(--accent) 8%, transparent);
    border-color: color-mix(in srgb, var(--accent) 30%, var(--border));
  }
  .available {
    background: color-mix(in srgb, var(--warning) 10%, transparent);
    border-color: color-mix(in srgb, var(--warning) 40%, var(--border));
  }
  .error {
    background: color-mix(in srgb, var(--danger) 10%, transparent);
    border-color: color-mix(in srgb, var(--danger) 40%, var(--border));
  }
  .update-body {
    flex: 1;
    min-width: 0;
  }
  .update-headline {
    margin: 0 0 0.2rem;
    font-size: 0.82rem;
    font-weight: 600;
  }
  .update-sub {
    margin: 0;
    font-size: 0.75rem;
    color: var(--text-muted);
    overflow-wrap: anywhere;
  }
  .update-notes {
    display: block;
    margin-top: 0.5rem;
    font-size: 0.75rem;
    color: var(--text-muted);
  }
  .update-download-btn {
    display: inline-flex;
    align-items: center;
    gap: 0.4rem;
    margin-top: 0.55rem;
    padding: 0.4rem 0.75rem;
    background: var(--accent);
    color: var(--on-color);
    border: none;
    border-radius: 4px;
    font-size: 0.78rem;
    text-decoration: none;
    cursor: pointer;
  }
  .update-download-btn:hover {
    filter: brightness(1.1);
  }
</style>
