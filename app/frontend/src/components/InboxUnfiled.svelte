<script lang="ts">
  import { MapPin, SquareCheckBig, Trash2 } from 'lucide-svelte'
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
  // at a time from their own dialog, or several at once here: the tick
  // button by the heading starts selecting.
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
  let busy = $state(false)
  /** Cards the vault's own search found for the words typed: it reads descriptions and blocks too. */
  let found = $state<ReadonlySet<string>>(new Set())

  const unfiled = $derived(vault.unfiled)
  const context = $derived({ cardTypes: vault.cardTypes, tags: [] })
  const shown = $derived(boardFilter.active ? unfiled.cards.filter((card) => found.has(card.id) || boardFilter.matches(card, context)) : unfiled.cards)
  const chosen = $derived(shown.filter((card) => picked.has(card.id)))
  const allPicked = $derived(shown.length > 0 && chosen.length === shown.length)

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

  function toggleSelecting(): void {
    selecting = !selecting
    picked.clear()
  }

  function toggleAll(): void {
    if (allPicked) picked.clear()
    else shown.forEach((card) => picked.add(card.id))
  }

  function open(cardId: string): void {
    if (!selecting) return onopencard(cardId)
    if (!picked.delete(cardId)) picked.add(cardId)
  }

  async function removeChosen(): Promise<void> {
    const ids = chosen.map((card) => card.id)
    if (!(await askConfirm({ message: t('inbox.confirm_bulk_delete', { count: ids.length }) }))) return
    busy = true
    const done = await vault.attempt('error.delete', async (api) => {
      for (const id of ids) await api.deleteCard(id)
      return true
    })
    busy = false
    if (done) showToast(t('inbox.bulk_deleted', { count: ids.length }), 'success')
    toggleSelecting()
    void unfiled.refresh()
  }

  async function fileChosen(path: CategoryPath): Promise<void> {
    filing = false
    busy = true
    const ids = chosen.map((card) => card.id)
    const done = await vault.attempt('error.pin', async (api) => {
      for (const id of ids) await api.pinCard(id, path.category.id, '')
      return true
    })
    busy = false
    if (done) showToast(t('inbox.filed', { count: ids.length, name: path.category.name }), 'success')
    toggleSelecting()
    void unfiled.refresh()
  }
</script>

<InboxColumn
  title={t('inbox.unfiled')}
  failure={unfiled.state === 'error' && unfiled.cards.length === 0 ? t('inbox.error', { error: unfiled.error }) : ''}
  onretry={() => void unfiled.refresh()}
  loading={unfiled.state === 'loading' || unfiled.state === 'idle'}
  empty={shown.length === 0 ? t(boardFilter.active ? 'inbox.no_matches' : 'inbox.empty') : ''}
>
  {#snippet tools()}
    <button
      class="select-toggle"
      class:active={selecting}
      disabled={unfiled.cards.length === 0}
      title={t(unfiled.cards.length === 0 ? 'inbox.select_none' : 'inbox.select')}
      aria-label={t('inbox.select')}
      aria-pressed={selecting}
      onclick={toggleSelecting}><SquareCheckBig size={13} /></button
    >
  {/snippet}
  {#if selecting}
    <div class="select-toolbar">
      <label class="select-all-label">
        <input type="checkbox" checked={allPicked} onchange={toggleAll} />
        {t('inbox.select_all')}
      </label>
      {#if chosen.length > 0}
        <button class="bulk-btn" disabled={busy} onclick={() => (filing = true)}><MapPin size={12} />{t('inbox.file', { count: chosen.length })}</button>
        <button class="bulk-btn danger" disabled={busy} onclick={() => void removeChosen()}><Trash2 size={12} />{t('inbox.delete_selected', { count: chosen.length })}</button>
      {/if}
    </div>
  {/if}
  <ul class="cards-grid">
    {#each shown as card (card.id)}
      <li class="card-slot" class:selected={selecting && picked.has(card.id)}>
        {#if selecting}
          <input type="checkbox" class="card-checkbox" aria-label={t('inbox.pick', { title: card.title })} checked={picked.has(card.id)} onchange={() => open(card.id)} />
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
  .select-toggle {
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 3px;
    background: none;
    border: 1px solid var(--border);
    border-radius: 4px;
    color: var(--text-muted);
    cursor: pointer;
    transition:
      color 0.15s,
      border-color 0.15s,
      background 0.15s;
  }
  .select-toggle:hover:not(:disabled) {
    border-color: var(--accent);
    color: var(--text-primary);
  }
  .select-toggle.active {
    background: color-mix(in srgb, var(--accent) 10%, transparent);
    border-color: var(--accent);
    color: var(--accent);
  }
  .select-toggle:disabled {
    opacity: 0.4;
    cursor: default;
  }
  .select-toolbar {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 0.5rem;
    padding: 0.25rem 0;
  }
  .select-all-label {
    display: flex;
    align-items: center;
    gap: 0.35rem;
    color: var(--text-muted);
    font-size: 0.75rem;
    cursor: pointer;
  }
  .select-all-label input {
    accent-color: var(--accent);
    cursor: pointer;
  }
  .bulk-btn {
    display: flex;
    align-items: center;
    gap: 4px;
    padding: 3px 8px;
    background: var(--bg-elevated);
    border: 1px solid var(--border);
    border-radius: 4px;
    color: var(--text-secondary);
    font-size: 0.72rem;
    font-weight: 500;
    cursor: pointer;
    transition: background 0.15s;
  }
  .bulk-btn:hover:not(:disabled) {
    background: var(--bg-hover);
  }
  .bulk-btn.danger {
    background: color-mix(in srgb, var(--danger) 8%, var(--bg-elevated));
    border-color: var(--danger);
    color: var(--danger);
  }
  .bulk-btn.danger:hover:not(:disabled) {
    background: color-mix(in srgb, var(--danger) 18%, var(--bg-elevated));
  }
  .bulk-btn:disabled {
    opacity: 0.4;
    cursor: default;
  }
  .cards-grid {
    display: grid;
    grid-template-columns: 1fr;
    gap: 0.5rem;
    align-content: start;
    margin: 0;
    padding: 0;
    list-style: none;
  }
  .card-slot {
    display: flex;
    align-items: stretch;
    gap: 0.35rem;
    min-width: 0;
  }
  .card-slot.selected {
    background: color-mix(in srgb, var(--accent) 8%, transparent);
    border-radius: 6px;
  }
  .card-slot :global(.tile) {
    flex: 1;
    min-width: 0;
  }
  .card-checkbox {
    flex-shrink: 0;
    margin-left: 2px;
    accent-color: var(--accent);
    cursor: pointer;
  }
</style>
