<script lang="ts">
  import { X } from 'lucide-svelte'
  import { clickOutside } from '../../lib/actions'
  import { t } from '../../lib/i18n'
  import { layer } from '../../lib/layers'
  import { errorMessage } from '../../lib/toast.svelte'
  import type { VaultStore } from '../../lib/vault.svelte'

  // The card a slide shows, as 1.0's: linked, a chip with a way to
  // unlink it; not linked, a search that lists the cards touched last
  // before anything is typed, then whatever the words find. Escape or a
  // press elsewhere closes the list, not the editor.
  interface Props {
    vault: VaultStore
    /** The card the deck is on: a slide gains nothing from linking to it by search, so it is not offered. */
    hostCardId: string
    cardId: string | undefined
    onlink: (cardId: string) => void
    onunlink: () => void
  }
  let { vault, hostCardId, cardId, onlink, onunlink }: Props = $props()

  const LIMIT = 8
  const DEBOUNCE_MS = 200
  const id = $props.id()

  interface Choice {
    id: string
    title: string
  }
  let query = $state('')
  let searching = $state(false)
  let choices = $state<Choice[]>([])
  let failure = $state('')
  const linkedTitle = $derived(cardId ? (vault.labels.get(cardId)?.title ?? cardId) : '')

  $effect(() => {
    if (!searching) return
    const wanted = query.trim()
    let current = true
    const timer = setTimeout(async () => {
      try {
        const found = wanted ? (await vault.searchCards(wanted, LIMIT)).map((hit) => ({ id: hit.card_id, title: hit.title })) : (await vault.recentCards(LIMIT)).map((card) => ({ id: card.id, title: card.title }))
        if (!current) return
        choices = found.filter((choice) => choice.id !== hostCardId)
        failure = ''
      } catch (error) {
        if (current) failure = errorMessage(error)
      }
    }, DEBOUNCE_MS)
    return () => {
      current = false
      clearTimeout(timer)
    }
  })

  function close(): void {
    searching = false
  }

  function pick(choice: Choice): void {
    close()
    query = ''
    choices = []
    onlink(choice.id)
  }
</script>

<div class="slide-field">
  <label class="slide-label" for="{id}-card">{t('slide.card.label')}</label>
  {#if cardId}
    <p id="{id}-card" class="linked-chip">
      <span class="linked-name">{linkedTitle}</span>
      <button type="button" class="chip-x" title={t('slide.card.unlink')} aria-label={t('slide.card.unlink')} onclick={onunlink}><X size={12} /></button>
    </p>
    <span class="slide-hint">{t('slide.card.linked_hint')}</span>
  {:else}
    <div class="card-search" use:clickOutside={{ onOutside: close }}>
      <input id="{id}-card" class="slide-input" type="search" autocomplete="off" placeholder={t('slide.card.search')} bind:value={query} onfocus={() => (searching = true)} />
      {#if failure}
        <p class="form-failure" role="alert">{t('slide.error.search', { error: failure })}</p>
      {:else if searching && choices.length > 0}
        <ul class="slide-picker" aria-label={t('slide.card.results')} use:layer={{ onEscape: close }}>
          {#each choices as choice (choice.id)}
            <li><button type="button" onclick={() => pick(choice)}>{choice.title || t('slide.card.untitled')}</button></li>
          {/each}
        </ul>
      {/if}
    </div>
  {/if}
</div>

<style>
  .linked-chip {
    display: flex;
    align-items: center;
    gap: 6px;
    margin: 0;
    padding: var(--space-1) var(--space-2);
    background: var(--bg-base);
    border: 1px solid var(--border);
    border-radius: var(--radius);
  }
  .linked-name {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    font-size: 13px;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .chip-x {
    display: flex;
    padding: 0;
    background: none;
    border: none;
    color: var(--text-muted);
    cursor: pointer;
  }
  .chip-x:hover {
    color: var(--danger);
  }
  .card-search {
    display: flex;
    flex-direction: column;
    gap: var(--space-1);
  }
  .slide-picker {
    max-height: 10rem;
    margin-top: 2px;
    overflow-y: auto;
  }
</style>
