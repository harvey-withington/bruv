<script lang="ts">
  import { ExternalLink, FolderOpen, RefreshCw } from 'lucide-svelte'
  import type { BuildInfo, UpdateCheck } from '../lib/api/contract.gen'
  import { formatWhen } from '../lib/countdown'
  import { t } from '../lib/i18n'
  import { thisComputer } from '../lib/thisComputer.svelte'
  import { errorMessage } from '../lib/toast.svelte'
  import Dialog from './Dialog.svelte'

  // Which BRUV this is, and what the desktop app can do about itself: ask
  // whether a newer one is out (only when asked: BRUV never checks on its
  // own) and open the folder it keeps its own files in. In a browser both
  // stay, disabled, and say where they are done instead.
  interface Props {
    build: BuildInfo | null
    onclose: () => void
  }
  let { build, onclose }: Props = $props()

  let checking = $state(false)
  let check = $state<UpdateCheck | null>(null)
  let failure = $state('')
  const built = $derived(formatWhen(build?.build_date ?? ''))

  async function checkForUpdates(): Promise<void> {
    checking = true
    check = null
    failure = ''
    try {
      check = await thisComputer.checkForUpdates()
      if (check?.status === 'error') failure = check.error ?? ''
    } catch (error) {
      failure = errorMessage(error)
    } finally {
      checking = false
    }
  }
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
      <button class="btn" disabled={!thisComputer.available || checking} onclick={() => void checkForUpdates()}><RefreshCw size={14} />{t(checking ? 'about.update.checking' : 'about.update.check')}</button>
      <p class="form-hint">{t(thisComputer.available ? 'about.update.hint' : 'about.update.desktop_only')}</p>
      {#if failure}
        <p class="form-failure" role="alert">{t('about.update.error', { error: failure })}</p>
      {:else if check?.status === 'update_available'}
        <p role="status">
          {t('about.update.available', { version: check.latest_version ?? '' })}
          {#if check.release_url}
            <a href={check.release_url} target="_blank" rel="noopener noreferrer"><ExternalLink size={14} />{t('about.update.release')}</a>
          {/if}
        </p>
      {:else if check}
        <p role="status">{t(check.status === 'dev_build' ? 'about.update.dev_build' : 'about.update.up_to_date')}</p>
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
