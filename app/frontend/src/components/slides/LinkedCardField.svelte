<script lang="ts">
  import { X } from 'lucide-svelte'
  import { t } from '../../lib/i18n'
  import { errorMessage } from '../../lib/toast.svelte'
  import type { VaultStore } from '../../lib/vault.svelte'

  // The card a slide shows. Linked, it is named with a way to unlink it;
  // not linked, a field finds one: the cards touched last before anything
  // is typed, then whatever the words find.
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

  function pick(choice: Choice): void {
    searching = false
    query = ''
    choices = []
    onlink(choice.id)
  }
</script>

<label class="form-label" for="{id}-card">{t('slide.card.label')}</label>
{#if cardId}
  <p id="{id}-card" class="linked">
    <span class="name">{linkedTitle}</span>
    <button class="icon-btn small" title={t('slide.card.unlink')} aria-label={t('slide.card.unlink')} onclick={onunlink}><X size={13} /></button>
  </p>
  <p class="form-hint">{t('slide.card.linked_hint')}</p>
{:else}
  <input id="{id}-card" class="field" type="search" autocomplete="off" placeholder={t('slide.card.search')} bind:value={query} onfocus={() => (searching = true)} />
  {#if failure}
    <p class="form-failure" role="alert">{t('slide.error.search', { error: failure })}</p>
  {:else if searching && choices.length > 0}
    <ul aria-label={t('slide.card.results')}>
      {#each choices as choice (choice.id)}
        <li><button onclick={() => pick(choice)}>{choice.title || t('slide.card.untitled')}</button></li>
      {/each}
    </ul>
  {:else if searching && query.trim()}
    <p class="form-hint">{t('slide.card.no_results')}</p>
  {:else}
    <p class="form-hint">{t('slide.card.hint')}</p>
  {/if}
{/if}

<style>
  .linked {
    display: flex;
    align-items: center;
    gap: var(--space-1);
    margin: 0;
    padding-left: var(--space-2);
    background: var(--bg-subtle);
    border-radius: var(--radius-sm);
  }
  .name {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  ul {
    max-height: 12rem;
    margin: 0;
    padding: var(--space-1);
    overflow: auto;
    background: var(--bg-elevated);
    border: 1px solid var(--border);
    border-radius: var(--radius-sm);
    list-style: none;
  }
  li button {
    width: 100%;
    padding: var(--space-1) var(--space-2);
    overflow: hidden;
    background: none;
    border: 0;
    border-radius: var(--radius-sm);
    color: inherit;
    text-align: left;
    text-overflow: ellipsis;
    white-space: nowrap;
    cursor: pointer;
  }
  li button:hover,
  li button:focus-visible {
    background: var(--bg-hover);
  }
</style>
