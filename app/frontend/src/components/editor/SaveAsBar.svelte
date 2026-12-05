<script lang="ts">
  import { untrack } from 'svelte'
  import { copyName } from '../../lib/editor/saveAs'
  import { layer } from '../../lib/layers'
  import { t } from '../../lib/i18n'

  // 1.0's Save as, under the editor's toolbar: the name starts as
  // "name (copy).ext", chosen up to the extension. Enter saves; Escape
  // puts the bar away and leaves the editor open.
  interface Props {
    /** The document's name now; the bar is made afresh each time it opens. */
    original: string
    busy: boolean
    onsave: (name: string) => void
    oncancel: () => void
  }
  let { original, busy, onsave, oncancel }: Props = $props()

  let name = $state(copyName(untrack(() => original)))
  let field = $state<HTMLInputElement | null>(null)

  /** Focused, with the name chosen up to its extension. */
  function chooseName(node: HTMLInputElement): void {
    node.focus()
    const dot = node.value.lastIndexOf('.')
    node.setSelectionRange(0, dot > 0 ? dot : node.value.length)
  }

  function save(): void {
    if (name.trim() && !busy) onsave(name)
  }
</script>

<div class="save-as" role="group" aria-label={t('document.save_as')} use:layer={{ onEscape: () => (busy ? undefined : oncancel()), onEnter: (event) => (event.target === field ? save() : false) }}>
  <span class="label">{t('document.save_as_label')}</span>
  <input class="name" bind:this={field} bind:value={name} use:chooseName aria-label={t('document.save_as_label')} disabled={busy} />
  <button class="btn primary" disabled={busy || !name.trim()} onclick={save}>{busy ? t('common.working') : t('document.save_as_confirm')}</button>
  <button class="btn" disabled={busy} onclick={oncancel}>{t('common.cancel')}</button>
  <span class="hint">{t('document.save_as_hint')}</span>
</div>

<style>
  .save-as {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 0.45rem;
    padding: 0.45rem 0.75rem;
    background: var(--bg-surface);
    border-bottom: 1px solid var(--border-muted);
    font-size: 0.8rem;
  }
  .label {
    color: var(--text-muted);
  }
  .name {
    flex: 1;
    min-width: 12rem;
    padding: 0.3rem 0.5rem;
    background: var(--bg-elevated);
    border: 1px solid var(--accent);
    border-radius: 5px;
    color: var(--text-primary);
    font: inherit;
    outline: none;
  }
  .hint {
    flex-basis: 100%;
    color: var(--text-muted);
    font-size: 0.72rem;
  }
</style>
