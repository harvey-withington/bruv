<script lang="ts">
  import { Check, ListChecks, X } from 'lucide-svelte'
  import { SvelteSet } from 'svelte/reactivity'
  import { anchorTo, portal } from '../../lib/actions'
  import type { PendingEdit } from '../../lib/api/contract.gen'
  import { t } from '../../lib/i18n'

  // The edits the AI suggested in one message, as 1.0's box. Each waiting
  // one is ticked to start with; Apply makes the ticked ones and drops the
  // rest, Reject all drops them all. A settled edit says how it ended, and
  // one the vault refused gives the reason on hover.
  interface Props {
    edits: readonly PendingEdit[]
    /** A project's chat: the edits may touch several cards, and the box counts them. */
    project?: boolean
    /** The answer is being sent: nothing can be pressed. */
    busy?: boolean
    onsettle: (accept: string[], reject: string[]) => void
  }
  let { edits, project = false, busy = false, onsettle }: Props = $props()

  /** The waiting edits the user has unticked, by id. */
  const skipped = new SvelteSet<string>()
  const waiting = $derived(edits.filter((edit) => edit.status === 'pending'))
  const chosen = $derived(waiting.filter((edit) => !skipped.has(edit.id)).map((edit) => edit.id))
  const all = $derived(waiting.length > 0 && chosen.length === waiting.length)
  const cards = $derived(new Set(waiting.flatMap((edit) => (typeof edit.input.card_id === 'string' && edit.input.card_id ? [edit.input.card_id] : []))).size)

  /** The hover text of the row under the pointer, and where it sits. */
  let tip = $state<{ text: string; anchor: HTMLElement } | null>(null)

  function toggle(id: string): void {
    if (!skipped.delete(id)) skipped.add(id)
  }

  function toggleAll(): void {
    if (all) for (const edit of waiting) skipped.add(edit.id)
    else skipped.clear()
  }

  function apply(): void {
    onsettle(
      chosen,
      waiting.filter((edit) => skipped.has(edit.id)).map((edit) => edit.id),
    )
  }

  /** What a row says on hover: the proposal, or why it was refused. */
  const hoverText = (edit: PendingEdit): string => (edit.status === 'failed' && edit.error ? t('chat.edits.failed_reason', { reason: edit.error }) : edit.detail)

  /** The value inline, on one line and cropped; the whole is on hover. */
  function preview(edit: PendingEdit): string {
    const line = (edit.status === 'failed' ? edit.error || edit.detail : edit.detail).replace(/\s+/g, ' ').trim()
    return line.length <= 60 ? line : `${line.slice(0, 60)}…`
  }

  const show = (text: string) => (event: MouseEvent) => (tip = { text, anchor: event.currentTarget as HTMLElement })
  const hide = () => (tip = null)
</script>

<div class="pending-edits" role="group" aria-label={t('chat.edits.title')}>
  <div class="pending-edits-header">
    {#if waiting.length > 0}
      <input type="checkbox" class="select-all-cb" checked={all} indeterminate={chosen.length > 0 && !all} disabled={busy} aria-label={t('chat.edits.select_all')} onchange={toggleAll} />
    {:else}
      <span class="resolved-icon"><ListChecks size={12} /></span>
    {/if}
    <span class="pending-edits-title">{t('chat.edits.title')}</span>
    {#if project && cards > 0}
      <span class="pending-edits-count">{cards === 1 ? t('chat.edits.one_card') : t('chat.edits.n_cards', { count: cards })}</span>
    {/if}
    {#if waiting.length > 0}
      <button class="apply-btn" disabled={busy || chosen.length === 0} onclick={apply}>{t('chat.edits.apply')}</button>
      <button class="apply-btn reject" disabled={busy} onclick={() => onsettle([], waiting.map((edit) => edit.id))}>{t('chat.edits.reject_all')}</button>
    {/if}
  </div>

  {#each edits as edit (edit.id)}
    {@const text = hoverText(edit)}
    <div class="pending-edit-row" class:edit-accepted={edit.status === 'accepted'} class:edit-rejected={edit.status === 'rejected'} class:edit-failed={edit.status === 'failed'}>
      {#if edit.status === 'pending'}
        <input type="checkbox" class="edit-cb" checked={!skipped.has(edit.id)} disabled={busy} aria-label={edit.label} onchange={() => toggle(edit.id)} />
      {:else if edit.status === 'accepted'}
        <span class="mark accepted" role="img" aria-label={t('chat.edits.status.accepted')}><Check size={11} /></span>
      {:else if edit.status === 'failed'}
        <span class="mark failed" role="img" aria-label={t('chat.edits.status.failed')} onmouseenter={show(text)} onmouseleave={hide}><X size={11} /></span>
      {:else}
        <span class="mark rejected" role="img" aria-label={t('chat.edits.status.rejected')}><X size={11} /></span>
      {/if}
      <span class="edit-label">{edit.label}</span>
      {#if text}
        <span class="edit-preview" role="tooltip" onmouseenter={show(text)} onmouseleave={hide}>{preview(edit)}</span>
      {/if}
    </div>
  {/each}
</div>

{#if tip}
  <div class="edit-tooltip" use:portal use:anchorTo={{ anchor: tip.anchor }}>{tip.text}</div>
{/if}

<style>
  .pending-edits {
    display: flex;
    flex-direction: column;
    gap: 3px;
    margin-top: 6px;
    padding: 6px 8px;
    border: 1px solid var(--border);
    border-radius: 6px;
    background: var(--bg-surface);
  }
  .pending-edits-header {
    display: flex;
    align-items: center;
    gap: 5px;
    margin-bottom: 2px;
  }
  .pending-edits-title {
    flex: 1;
    color: var(--accent);
    font-size: 0.7rem;
    font-weight: 600;
    letter-spacing: 0.04em;
    text-transform: uppercase;
  }
  .pending-edits-count {
    margin-right: 4px;
    color: var(--text-muted);
    font-size: 0.7rem;
    font-weight: 500;
  }
  .resolved-icon {
    display: inline-flex;
    flex-shrink: 0;
    color: var(--text-muted);
  }
  .select-all-cb,
  .edit-cb {
    flex-shrink: 0;
    width: 13px;
    height: 13px;
    margin: 0;
    accent-color: var(--accent);
    cursor: pointer;
  }
  .apply-btn {
    flex-shrink: 0;
    padding: 2px 8px;
    border: 1px solid var(--accent);
    border-radius: 4px;
    background: color-mix(in srgb, var(--accent) 10%, var(--bg-elevated));
    color: var(--accent);
    font-size: 0.7rem;
    font-weight: 500;
    cursor: pointer;
    transition: background 0.15s;
  }
  .apply-btn:hover:not(:disabled) {
    background: color-mix(in srgb, var(--accent) 22%, var(--bg-elevated));
  }
  .apply-btn.reject {
    border-color: var(--border);
    background: var(--bg-elevated);
    color: var(--text-secondary);
  }
  .apply-btn.reject:hover:not(:disabled) {
    border-color: var(--danger);
    background: var(--bg-elevated);
    color: var(--danger);
  }
  .apply-btn:disabled {
    opacity: 0.35;
    cursor: default;
  }
  .pending-edit-row {
    display: flex;
    align-items: center;
    gap: 5px;
    min-width: 0;
    padding: 2px 0;
  }
  .edit-rejected .edit-label,
  .edit-rejected .edit-preview {
    opacity: 0.45;
    text-decoration: line-through;
  }
  .edit-accepted .edit-label,
  .edit-accepted .edit-preview {
    opacity: 0.6;
  }
  /* Failed: accepted, but refused when applied. The reason is on hover. */
  .pending-edit-row.edit-failed {
    padding-right: 4px;
    padding-left: 4px;
    border-radius: 4px;
    background: color-mix(in srgb, var(--danger) 8%, transparent);
  }
  .edit-failed .edit-preview {
    color: var(--danger);
  }
  .mark {
    display: inline-flex;
    flex-shrink: 0;
  }
  .mark.accepted {
    color: var(--success);
  }
  .mark.rejected {
    color: var(--text-muted);
    opacity: 0.45;
  }
  .mark.failed {
    color: var(--danger);
    cursor: help;
  }
  .edit-label {
    flex: 1 1 auto;
    min-width: 0;
    overflow: hidden;
    color: var(--text-primary);
    font-size: 0.78rem;
    font-weight: 500;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .edit-preview {
    flex: 0 1 auto;
    max-width: 40%;
    overflow: hidden;
    color: var(--text-muted);
    font-size: 0.72rem;
    text-overflow: ellipsis;
    white-space: nowrap;
    cursor: default;
  }
  .edit-tooltip {
    position: fixed;
    z-index: 9999;
    min-width: 160px;
    max-width: 260px;
    padding: 5px 8px;
    border: 1px solid var(--border);
    border-radius: 5px;
    background: var(--bg-elevated);
    box-shadow: 0 2px 8px var(--shadow);
    color: var(--text-secondary);
    font-size: 0.72rem;
    line-height: 1.4;
    white-space: pre-wrap;
    pointer-events: none;
  }
</style>
