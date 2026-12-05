<script lang="ts">
  import { Save, TriangleAlert } from 'lucide-svelte'
  import { t } from '../../lib/i18n'
  import type { CursorPosition } from '../../lib/editor/codemirror'
  import { countWords } from '../../lib/editor/formats'
  import type { DocumentSession } from '../../lib/workspace/document.svelte'

  // 1.0's status line under the editor: on the left what the document is
  // (its format, how long, where the cursor is), on the right where the
  // draft stands with the disk. Saving is said here, never as a toast per
  // save.
  interface Props {
    session: DocumentSession
    /** Markdown, Fountain or Plain text. */
    format: string
    /** As the format counts them; every word in the text when not given. */
    words?: number
    cursor: CursorPosition
    /** Save now: after a failure, or while saving by itself is stopped. */
    onsave: () => void
  }
  let { session, format, words: counted, cursor, onsave }: Props = $props()

  const words = $derived(counted ?? countWords(session.text))
</script>

<footer class="status-bar">
  <span class="cell format">{format}</span>
  <span class="cell">{t(words === 1 ? 'document.words_one' : 'document.words_many', { count: words })}</span>
  <span class="cell">{t('document.position', { line: cursor.line, col: cursor.col })}</span>
  <span class="spacer"></span>
  {#if session.saveError}
    <span class="cell error" role="alert" title={session.saveError}><TriangleAlert size={12} /> {t('document.save_error', { error: session.saveError })}</span>
    <button class="save" onclick={onsave}><Save size={12} /> {t('common.save')}</button>
  {:else if session.syncError}
    <span class="cell error" role="alert" title={session.syncError}><TriangleAlert size={12} /> {t('document.reload_error', { error: session.syncError })}</span>
  {:else if session.paused && session.dirty}
    <span class="cell warning" role="status"><TriangleAlert size={12} /> {t('document.paused')}</span>
    <button class="save" onclick={onsave}><Save size={12} /> {t('common.save')}</button>
  {:else}
    <span class="cell" role="status">{t(session.saving ? 'document.saving' : session.dirty ? 'document.unsaved' : 'document.saved')}</span>
  {/if}
</footer>

<style>
  .status-bar {
    display: flex;
    align-items: center;
    gap: 1rem;
    min-height: 1.9rem;
    padding: 0.3rem 0.85rem;
    background: var(--bg-elevated);
    border-top: 1px solid var(--border-muted);
    color: var(--text-muted);
    font-size: 0.72rem;
  }
  .cell {
    display: inline-flex;
    align-items: center;
    gap: 0.3rem;
    white-space: nowrap;
  }
  .format {
    color: var(--text-secondary);
    font-weight: 500;
  }
  .spacer {
    flex: 1;
  }
  .error {
    max-width: 40ch;
    overflow: hidden;
    color: var(--danger);
    text-overflow: ellipsis;
  }
  .warning {
    color: var(--warning);
  }
  .save {
    display: inline-flex;
    align-items: center;
    gap: 0.3rem;
    padding: 0.15rem 0.5rem;
    background: none;
    border: 1px solid transparent;
    border-radius: 6px;
    color: var(--text-muted);
    font-size: 0.72rem;
    cursor: pointer;
  }
  .save:hover {
    background: var(--bg-subtle-hover);
    color: var(--text-primary);
  }
</style>
