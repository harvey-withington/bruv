<script lang="ts">
  import { t } from '../lib/i18n'
  import { offline } from '../lib/offline.svelte'
  import { canKeepBoth, type ConflictChoice, type OfflineConflict } from '../lib/offline/merge'
  import { conflictLabel, conflictValueText } from '../lib/offline/text'
  import { errorMessage, showToast } from '../lib/toast.svelte'
  import Dialog from './Dialog.svelte'

  // 1.0's "Changes made offline": for each part both this device and the
  // server changed, both versions side by side and a choice of which to
  // keep (or both, for text). Applying records every choice; the card then
  // syncs.
  interface Props {
    cardId: string
    onclose: () => void
  }
  let { cardId, onclose }: Props = $props()

  let conflicts = $state<OfflineConflict[]>([])
  let choices = $state<Record<string, ConflictChoice>>({})
  let loading = $state(true)
  let applying = $state(false)
  const ready = $derived(!loading && !applying && conflicts.length > 0 && conflicts.every((conflict) => choices[conflict.id]))

  $effect(() => {
    offline.conflictsFor(cardId).then(
      (found) => {
        conflicts = found.conflicts
        choices = { ...found.resolutions }
        loading = false
      },
      (error: unknown) => {
        showToast(t('offline.error.settle', { error: errorMessage(error) }), 'error')
        loading = false
      },
    )
  })

  function options(conflict: OfflineConflict): { choice: ConflictChoice; label: string }[] {
    const all: { choice: ConflictChoice; label: string }[] = [
      { choice: 'mine', label: t('offline.conflict.keep_mine') },
      { choice: 'theirs', label: t('offline.conflict.keep_theirs') },
    ]
    if (canKeepBoth(conflict)) all.push({ choice: 'both', label: t('offline.conflict.keep_both') })
    return all
  }

  async function apply(): Promise<void> {
    if (!ready) return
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
  <div class="conflicts">
    <p class="intro">{t(offline.working ? 'offline.conflict.intro_working' : 'offline.conflict.intro')}</p>
    {#if loading}
      <p class="intro">{t('common.loading')}</p>
    {/if}
    {#each conflicts as conflict (conflict.id)}
      <section class="conflict" aria-label={conflictLabel(conflict)}>
        <h3>{conflictLabel(conflict)}</h3>
        <div class="sides">
          <div class="side">
            <span class="side-label">{t('offline.conflict.mine')}</span>
            <pre class="value">{conflictValueText(conflict, 'mine')}</pre>
          </div>
          <div class="side">
            <span class="side-label">{t('offline.conflict.theirs')}</span>
            <pre class="value">{conflictValueText(conflict, 'theirs')}</pre>
          </div>
        </div>
        <div class="choices" role="radiogroup" aria-label={conflictLabel(conflict)}>
          {#each options(conflict) as option (option.choice)}
            <button class="btn" class:primary={choices[conflict.id] === option.choice} role="radio" aria-checked={choices[conflict.id] === option.choice} onclick={() => (choices[conflict.id] = option.choice)}>{option.label}</button>
          {/each}
        </div>
      </section>
    {/each}
  </div>
  {#snippet footer()}
    <button class="btn" onclick={onclose}>{t('common.cancel')}</button>
    <button class="btn primary" disabled={!ready} title={ready || loading || applying ? undefined : t('offline.conflict.choose_all')} onclick={() => void apply()}>{applying ? t('offline.busy') : t('offline.conflict.apply')}</button>
  {/snippet}
</Dialog>

<style>
  .conflicts {
    display: flex;
    flex-direction: column;
    gap: 1rem;
  }
  .intro {
    margin: 0;
    color: var(--text-muted);
    font-size: 0.8rem;
  }
  .conflict {
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
  }
  .conflict h3 {
    margin: 0;
    color: var(--text-primary);
    font-size: 0.85rem;
    font-weight: 600;
  }
  .sides {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 0.6rem;
  }
  .side {
    display: flex;
    flex-direction: column;
    gap: 0.25rem;
    min-width: 0;
  }
  .side-label {
    color: var(--text-muted);
    font-size: 0.72rem;
    font-weight: 500;
    letter-spacing: 0.03em;
    text-transform: uppercase;
  }
  .value {
    max-height: 12rem;
    margin: 0;
    padding: 0.5rem 0.6rem;
    overflow: auto;
    background: var(--bg-elevated);
    border: 1px solid var(--border);
    border-radius: 6px;
    color: var(--text-primary);
    font-family: inherit;
    font-size: 0.8rem;
    white-space: pre-wrap;
    word-break: break-word;
  }
  .choices {
    display: flex;
    flex-wrap: wrap;
    gap: 0.4rem;
  }
</style>
