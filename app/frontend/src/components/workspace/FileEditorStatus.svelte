<script lang="ts">
  import { t } from '../../lib/i18n'
  import { countWords, type DocumentSession } from '../../lib/workspace/document.svelte'

  // The line under the editor: how long the text is, and where the draft
  // stands with the disk. Saving is said here, never as a toast per save.
  interface Props {
    session: DocumentSession
    /** Save now: after a failure, or while saving by itself is stopped. */
    onsave: () => void
  }
  let { session, onsave }: Props = $props()

  const words = $derived(countWords(session.text))
</script>

<footer>
  <span>{t(words === 1 ? 'document.words_one' : 'document.words_many', { count: words })}</span>
  <span class="spacer"></span>
  {#if session.saveError}
    <span class="failed" role="alert">{t('document.save_error', { error: session.saveError })}</span>
    <button class="btn" onclick={onsave}>{t('common.save')}</button>
  {:else if session.syncError}
    <span class="failed" role="alert">{t('document.reload_error', { error: session.syncError })}</span>
  {:else if session.paused && session.dirty}
    <span class="paused" role="status">{t('document.paused')}</span>
    <button class="btn" onclick={onsave}>{t('common.save')}</button>
  {:else}
    <span role="status">{t(session.saving ? 'document.saving' : session.dirty ? 'document.unsaved' : 'document.saved')}</span>
  {/if}
</footer>

<style>
  footer {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-2);
    min-height: var(--hit);
    color: var(--text-muted);
    font-size: var(--text-sm);
  }
  .spacer {
    flex: 1;
  }
  .failed {
    color: var(--danger-text);
  }
  .paused {
    color: var(--warning-text);
  }
</style>
