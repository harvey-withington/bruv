<script lang="ts">
  import { t } from '../lib/i18n'
  import { offline } from '../lib/offline.svelte'
  import { canKeepBoth, type ConflictChoice, type OfflineConflict } from '../lib/offline/merge'
  import { conflictLabel, conflictValueText } from '../lib/offline/text'
  import { errorMessage, showToast } from '../lib/toast.svelte'
  import Dialog from './Dialog.svelte'

  // A card was changed on this device and on the server in the same
  // place. Each such place is shown with both versions; the person chooses
  // which to keep (or both, where that means something), and once every
  // one is chosen the card is sent with those choices.
  interface Props {
    cardId: string
    onclose: () => void
  }
  let { cardId, onclose }: Props = $props()

  let conflicts = $state<OfflineConflict[] | null>(null)
  let choices = $state<Record<string, ConflictChoice>>({})
  let applying = $state(false)
  const ready = $derived(conflicts !== null && conflicts.every((conflict) => choices[conflict.id]))

  $effect(() => {
    void offline.conflictsFor(cardId).then((found) => {
      conflicts = found.conflicts
      choices = { ...found.resolutions }
    })
  })

  const CHOICES: { choice: ConflictChoice; key: string }[] = [
    { choice: 'mine', key: 'offline.conflict.keep_mine' },
    { choice: 'theirs', key: 'offline.conflict.keep_theirs' },
    { choice: 'both', key: 'offline.conflict.keep_both' },
  ]

  async function apply(): Promise<void> {
    if (!conflicts || !ready || applying) return
    applying = true
    try {
      // The last choice recorded sends the card.
      for (const conflict of conflicts) await offline.resolve(cardId, conflict.id, choices[conflict.id] ?? 'theirs')
      onclose()
    } catch (error) {
      showToast(t('offline.error.settle', { error: errorMessage(error) }), 'error')
    } finally {
      applying = false
    }
  }
</script>

<Dialog title={t('offline.conflict.heading')} size="large" {onclose}>
  {#if conflicts === null}
    <p class="form-hint">{t('common.loading')}</p>
  {:else}
    <p class="form-hint">{t(offline.working ? 'offline.conflict.intro_working' : 'offline.conflict.intro')}</p>
    {#each conflicts as conflict (conflict.id)}
      <section aria-label={conflictLabel(conflict)}>
        <h3>{conflictLabel(conflict)}</h3>
        <div class="sides">
          <div>
            <h4>{t('offline.conflict.mine')}</h4>
            <pre>{conflictValueText(conflict, 'mine')}</pre>
          </div>
          <div>
            <h4>{t('offline.conflict.theirs')}</h4>
            <pre>{conflictValueText(conflict, 'theirs')}</pre>
          </div>
        </div>
        <div class="choices" role="group" aria-label={t('offline.conflict.choose', { what: conflictLabel(conflict) })}>
          {#each CHOICES as option (option.choice)}
            {#if option.choice !== 'both' || canKeepBoth(conflict)}
              <button class="btn" aria-pressed={choices[conflict.id] === option.choice} onclick={() => (choices[conflict.id] = option.choice)}>{t(option.key)}</button>
            {/if}
          {/each}
        </div>
      </section>
    {/each}
  {/if}
  {#snippet footer()}
    <button class="btn" onclick={onclose}>{t('common.cancel')}</button>
    <button class="btn primary" disabled={!ready || applying} title={ready ? undefined : t('offline.conflict.choose_all')} onclick={() => void apply()}>{t('offline.conflict.apply')}</button>
  {/snippet}
</Dialog>

<style>
  section {
    margin-top: var(--space-4);
    padding-top: var(--space-3);
    border-top: 1px solid var(--border-muted);
  }
  h3 {
    margin: 0 0 var(--space-2);
    font-size: var(--text-md);
  }
  h4 {
    margin: 0 0 var(--space-1);
    color: var(--text-muted);
    font-size: var(--text-sm);
    font-weight: 500;
  }
  .sides {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(14rem, 1fr));
    gap: var(--space-3);
  }
  pre {
    max-height: 12rem;
    margin: 0;
    padding: var(--space-2);
    overflow: auto;
    background: var(--bg-subtle);
    border: 1px solid var(--border);
    border-radius: var(--radius-sm);
    font-family: inherit;
    font-size: var(--text-sm);
    white-space: pre-wrap;
    overflow-wrap: anywhere;
  }
  .choices {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-2);
    margin-top: var(--space-2);
  }
  .choices .btn[aria-pressed='true'] {
    border-color: var(--accent);
    color: var(--accent);
  }
</style>
