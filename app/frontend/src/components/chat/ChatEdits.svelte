<script lang="ts">
  import { Check, TriangleAlert, X } from 'lucide-svelte'
  import { SvelteSet } from 'svelte/reactivity'
  import type { PendingEdit } from '../../lib/api/contract.gen'
  import { t } from '../../lib/i18n'

  // The changes the AI suggested in one message, waiting for the user.
  // Each is ticked to start with; Apply makes the ticked ones and leaves
  // the rest waiting, Reject all drops what is still waiting. A change
  // already settled says how it ended, and one the vault refused says why.
  interface Props {
    edits: readonly PendingEdit[]
    /** The answer is being sent: nothing can be pressed. */
    busy?: boolean
    onsettle: (accept: string[], reject: string[]) => void
  }
  let { edits, busy = false, onsettle }: Props = $props()

  /** The waiting changes the user has unticked, by id. */
  const skipped = new SvelteSet<string>()
  const waiting = $derived(edits.filter((edit) => edit.status === 'pending'))
  const chosen = $derived(waiting.filter((edit) => !skipped.has(edit.id)).map((edit) => edit.id))

  function toggle(id: string): void {
    if (!skipped.delete(id)) skipped.add(id)
  }
</script>

<div class="edits" role="group" aria-label={t('chat.edits.title')}>
  <ul>
    {#each edits as edit (edit.id)}
      <li class={edit.status} title={edit.status === 'failed' && edit.error ? t('chat.edits.failed_reason', { reason: edit.error }) : edit.detail}>
        {#if edit.status === 'pending'}
          <label>
            <input type="checkbox" checked={!skipped.has(edit.id)} disabled={busy} onchange={() => toggle(edit.id)} />
            <span>{edit.label}</span>
          </label>
        {:else}
          <span class="mark" aria-hidden="true">
            {#if edit.status === 'accepted'}<Check size={14} />{:else if edit.status === 'failed'}<TriangleAlert size={14} />{:else}<X size={14} />{/if}
          </span>
          <span class="label">{edit.label}</span>
          <span class="status">{t(`chat.edits.status.${edit.status === 'accepted' || edit.status === 'failed' ? edit.status : 'rejected'}`)}</span>
        {/if}
      </li>
      {#if edit.status === 'failed' && edit.error}
        <li class="reason">{edit.error}</li>
      {/if}
    {/each}
  </ul>
  {#if waiting.length > 0}
    <div class="actions">
      <button class="btn primary" disabled={busy || chosen.length === 0} onclick={() => onsettle(chosen, [])}><Check size={14} />{t('chat.edits.apply', { count: chosen.length })}</button>
      <button class="btn" disabled={busy} onclick={() => onsettle([], waiting.map((edit) => edit.id))}>{t('chat.edits.reject_all')}</button>
    </div>
  {/if}
</div>

<style>
  .edits {
    display: grid;
    gap: var(--space-2);
    margin-top: var(--space-2);
    padding: var(--space-2);
    background: var(--bg-subtle);
    border: 1px solid var(--border);
    border-radius: var(--radius-sm);
  }
  ul {
    display: grid;
    gap: var(--space-1);
    margin: 0;
    padding: 0;
    list-style: none;
  }
  li,
  label {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    min-width: 0;
  }
  label {
    flex: 1;
    cursor: pointer;
  }
  .label {
    flex: 1;
    min-width: 0;
  }
  .mark {
    display: grid;
    flex: none;
  }
  .status,
  .reason {
    color: var(--text-muted);
    font-size: var(--text-sm);
  }
  .accepted .mark {
    color: var(--success);
  }
  .failed .mark,
  .reason {
    color: var(--danger);
  }
  .rejected .label {
    color: var(--text-muted);
    text-decoration: line-through;
  }
  .actions {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-2);
  }
</style>
