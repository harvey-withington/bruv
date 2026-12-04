<script lang="ts">
  import { Lightbulb, MapPin, SquareCheckBig, Trash2 } from 'lucide-svelte'
  import { SvelteSet } from 'svelte/reactivity'
  import { boardFilter } from '../lib/boardFilter.svelte'
  import { askConfirm } from '../lib/confirm.svelte'
  import { t } from '../lib/i18n'
  import { showToast } from '../lib/toast.svelte'
  import type { CategoryPath, VaultStore } from '../lib/vault.svelte'
  import CardTile from './CardTile.svelte'
  import InboxColumn from './InboxColumn.svelte'
  import PinPicker from './PinPicker.svelte'

  // The Inbox's first column: the cards filed in no category, newest
  // change first. It is where a new idea lands, and where a card goes when
  // the last place it was filed is deleted. Cards are filed or deleted one
  // at a time from their own dialog, or several at once here.
  interface Props {
    vault: VaultStore
    onopencard: (cardId: string) => void
  }
  let { vault, onopencard }: Props = $props()

  const SEARCH_DELAY = 250
  const SEARCH_LIMIT = 50

  let selecting = $state(false)
  const picked = new SvelteSet<string>()
  let filing = $state(false)
  /** Cards the vault's own search found for the words typed: it reads descriptions and blocks too. */
  let found = $state<ReadonlySet<string>>(new Set())

  const unfiled = $derived(vault.unfiled)
  const context = $derived({ cardTypes: vault.cardTypes, tags: [] })
  const shown = $derived(boardFilter.active ? unfiled.cards.filter((card) => found.has(card.id) || boardFilter.matches(card, context)) : unfiled.cards)
  const chosen = $derived(shown.filter((card) => picked.has(card.id)))

  $effect(() => {
    const query = boardFilter.query.trim()
    found = new Set()
    if (!query) return
    let stale = false
    const timer = setTimeout(() => {
      // A search that fails leaves the filter by title, type and tags.
      vault.searchUnfiled(query, SEARCH_LIMIT).then(
        (hits) => {
          if (!stale) found = new Set(hits.map((hit) => hit.card_id))
        },
        () => {},
      )
    }, SEARCH_DELAY)
    return () => {
      stale = true
      clearTimeout(timer)
    }
  })

  function stopSelecting(): void {
    selecting = false
    picked.clear()
  }

  function open(cardId: string): void {
    if (!selecting) return onopencard(cardId)
    if (!picked.delete(cardId)) picked.add(cardId)
  }

  async function addCard(): Promise<void> {
    const card = await vault.attempt('error.create', (api) => api.createCard({ title: t('card.new') }))
    if (!card) return
    vault.freshCardId = card.id
    onopencard(card.id)
  }

  async function removeChosen(): Promise<void> {
    const ids = chosen.map((card) => card.id)
    const sure = await askConfirm({ title: t('inbox.delete_title', { count: ids.length }), message: t('inbox.delete_message'), confirmLabel: t('common.delete') })
    if (!sure) return
    const done = await vault.attempt('error.delete', async (api) => {
      for (const id of ids) await api.deleteCard(id)
      return true
    })
    if (done) showToast(t('inbox.deleted', { count: ids.length }), 'success')
    stopSelecting()
    void unfiled.refresh()
  }

  async function fileChosen(path: CategoryPath): Promise<void> {
    filing = false
    const ids = chosen.map((card) => card.id)
    const done = await vault.attempt('error.pin', async (api) => {
      for (const id of ids) await api.pinCard(id, path.category.id, '')
      return true
    })
    if (done) showToast(t('inbox.filed', { count: ids.length, name: path.category.name }), 'success')
    stopSelecting()
    void unfiled.refresh()
  }
</script>

<InboxColumn
  title={t('inbox.unfiled')}
  count={boardFilter.active ? t('category.count_of', { shown: shown.length, count: unfiled.cards.length }) : unfiled.cards.length}
  failure={unfiled.state === 'error' && unfiled.cards.length === 0 ? t('inbox.error', { error: unfiled.error }) : ''}
  onretry={() => void unfiled.refresh()}
  loading={unfiled.state === 'loading' || unfiled.state === 'idle'}
  empty={shown.length === 0 ? t(boardFilter.active ? 'inbox.no_matches' : 'inbox.empty') : ''}
>
  {#snippet tools()}
    {#if selecting}
      <button class="btn" onclick={() => shown.forEach((card) => picked.add(card.id))}>{t('inbox.select_all')}</button>
      <button class="btn" disabled={chosen.length === 0} onclick={() => (filing = true)}><MapPin size={14} />{t('inbox.file', { count: chosen.length })}</button>
      <button class="btn danger" disabled={chosen.length === 0} onclick={() => void removeChosen()}><Trash2 size={14} />{t('inbox.delete', { count: chosen.length })}</button>
      <button class="btn" onclick={stopSelecting}>{t('common.done')}</button>
    {:else}
      <button class="btn" disabled={unfiled.cards.length === 0} title={t(unfiled.cards.length === 0 ? 'inbox.select_none' : 'inbox.select_hint')} onclick={() => (selecting = true)}><SquareCheckBig size={14} />{t('inbox.select')}</button>
      <button class="btn primary" title={t('inbox.new_hint')} onclick={() => void addCard()}><Lightbulb size={14} />{t('inbox.new')}</button>
    {/if}
  {/snippet}
  <ul class="cards">
    {#each shown as card (card.id)}
      <li class:picked={picked.has(card.id)}>
        {#if selecting}
          <input type="checkbox" aria-label={t('inbox.pick', { title: card.title })} checked={picked.has(card.id)} onchange={() => open(card.id)} />
        {/if}
        <CardTile {card} categoryId="" tagColors={vault.tagColors} type={vault.cardType(card.type)} onopen={() => open(card.id)} />
      </li>
    {/each}
  </ul>
</InboxColumn>

{#if filing}
  <PinPicker title={t('inbox.file_title', { count: chosen.length })} paths={vault.categoryPaths()} onpick={(path) => void fileChosen(path)} onclose={() => (filing = false)} />
{/if}

<style>
  .cards {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(230px, 1fr));
    gap: var(--space-2);
    align-content: start;
    min-height: 0;
    margin: 0;
    padding: 2px;
    overflow-y: auto;
    list-style: none;
  }
  li {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    min-width: 0;
    border-radius: var(--radius);
  }
  li :global(.tile) {
    flex: 1;
    min-width: 0;
  }
  li.picked {
    outline: 2px solid var(--accent);
    outline-offset: 2px;
  }
  li input {
    flex: none;
    width: 18px;
    height: 18px;
    accent-color: var(--accent);
  }
</style>
