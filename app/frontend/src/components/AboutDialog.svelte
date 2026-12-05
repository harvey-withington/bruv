<script lang="ts">
  import { ExternalLink, FolderOpen, RefreshCw } from 'lucide-svelte'
  import type { BuildInfo } from '../lib/api/contract.gen'
  import { formatWhen } from '../lib/countdown'
  import { t } from '../lib/i18n'
  import { thisComputer } from '../lib/thisComputer.svelte'
  import { updates } from '../lib/updates.svelte'
  import Dialog from './Dialog.svelte'

  // Which BRUV this is; whether a newer one is out, asked now (BRUV also
  // looks by itself, as Settings says), with Update now when it is; and,
  // in the desktop app, the folder it keeps its own files in (in a
  // browser that stays, disabled, and says where it is done instead).
  interface Props {
    build: BuildInfo | null
    onclose: () => void
  }
  let { build, onclose }: Props = $props()

  const built = $derived(formatWhen(build?.build_date ?? ''))
  const status = $derived(updates.status)
  // What was found is said once a check has been made, here or by itself.
  const checked = $derived(!!status?.checked_at && status.state !== 'checking')
</script>

<Dialog title={t('about.title')} size="small" {onclose}>
  <div class="form">
    <p class="tagline">{t('about.tagline')}</p>
    <p class="build">
      <span>{t('status.version', { version: build?.version ?? '' })}</span>
      {#if built}<span>{t('about.built', { date: built })}</span>{/if}
      <span>{t(build?.desktop ? 'status.desktop' : 'status.server')}</span>
    </p>

    <div class="action">
      <button class="btn" disabled={!status || status.dev || updates.checking} onclick={() => void updates.check()}><RefreshCw size={14} />{t(updates.checking ? 'about.update.checking' : 'about.update.check')}</button>
      <p class="form-hint">{t(status?.dev ? 'about.update.dev_build' : 'about.update.hint')}</p>
      {#if updates.checkError}
        <p class="form-failure" role="alert">{t('about.update.error', { error: updates.checkError })}</p>
      {:else if status && updates.pending}
        <p role="status">
          {t('about.update.available', { version: updates.version })}
          {#if status.latest?.url}
            <a href={status.latest.url} target="_blank" rel="noopener noreferrer"><ExternalLink size={14} />{t('about.update.release')}</a>
          {/if}
        </p>
        {#if !status.blocked && status.state !== 'downloading' && status.state !== 'installing'}
          <button class="btn primary" onclick={() => void updates.install()}>{t('update.now')}</button>
        {/if}
      {:else if checked}
        <p role="status">{t('about.update.up_to_date')}</p>
      {/if}
    </div>

    <div class="action">
      <button class="btn" disabled={!thisComputer.available} onclick={() => void thisComputer.openDataFolder()}><FolderOpen size={14} />{t('about.data_folder')}</button>
      <p class="form-hint">{t(thisComputer.available ? 'about.data_folder_hint' : 'about.data_folder_desktop_only')}</p>
    </div>
  </div>
</Dialog>

<style>
  .tagline {
    margin: 0;
    color: var(--text-primary);
  }
  .build {
    display: flex;
    flex-direction: column;
    gap: var(--space-1);
    margin: 0;
    color: var(--text-secondary);
    font-size: var(--text-sm);
  }
  .action {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: var(--space-1);
    margin-top: var(--space-3);
  }
  .action p {
    margin: 0;
  }
  a {
    display: inline-flex;
    align-items: center;
    gap: var(--space-1);
    color: var(--accent);
  }
</style>
