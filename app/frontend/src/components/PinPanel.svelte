<script lang="ts">
  import { MapPin, MapPinOff, MoveRight } from 'lucide-svelte'
  import type { CardDetail } from '../lib/api/contract.gen'
  import { askConfirm } from '../lib/confirm.svelte'
  import { t } from '../lib/i18n'
  import { pathLabel } from '../lib/pins'
  import { route } from '../lib/route.svelte'
  import type { CategoryPath, VaultStore } from '../lib/vault.svelte'
  import PinPicker from './PinPicker.svelte'

  // Where the open card is pinned, as 1.0's strip under the card's title
  // showed it. Opened from a category, the card leads with that one: a
  // chip that pins and unpins it there, a move, and the other places it
  // is pinned folded away. Opened from the Inbox, every place is listed.
  // There is always a way to pin the card somewhere more.
  interface Props {
    vault: VaultStore
    detail: CardDetail
  }
  let { vault, detail }: Props = $props()

  /** The picker: pinning somewhere more, or moving from a category. */
  let picking = $state<{ moveFrom: string | null } | null>(null)
  let busy = $state(false)
  let showOthers = $state(false)

  const here = $derived(vault.cardCategoryId)
  const herePath = $derived(here ? vault.categoryPath(here) : null)
  const pinnedHere = $derived(here !== null && detail.category_ids.includes(here))
  const pins = $derived(detail.category_ids.flatMap((id) => vault.categoryPath(id) ?? []))
  const others = $derived(pins.filter((path) => path.category.id !== here))

  /** The card is seen from this category from now on, and its project is shown. */
  function seeFrom(path: CategoryPath): void {
    vault.openedFrom = { cardId: detail.card.id, categoryId: path.category.id }
    showOthers = false
    if (route.project !== path.project.id) route.replace({ project: path.project.id, card: detail.card.id })
  }

  async function refile(change: Parameters<VaultStore['refile']>[0]): Promise<void> {
    busy = true
    await vault.refile(change)
    busy = false
  }

  async function unpin(path: CategoryPath): Promise<void> {
    const last = detail.category_ids.length === 1
    const sure = await askConfirm({ title: t('pins.unpin_title', { name: path.category.name }), message: last ? t('pins.unpin_last') : undefined, confirmLabel: t('pins.unpin') })
    if (sure) await refile((api, cardId) => api.unpinCard(cardId, path.category.id))
  }

  // The chip stays once the card is unpinned here, so it can be pinned back.
  async function toggleHere(path: CategoryPath): Promise<void> {
    vault.openedFrom = { cardId: detail.card.id, categoryId: path.category.id }
    if (pinnedHere) await unpin(path)
    else await refile((api, cardId) => api.pinCard(cardId, path.category.id, ''))
  }

  async function pick(path: CategoryPath): Promise<void> {
    const from = picking?.moveFrom ?? null
    picking = null
    if (from) await refile((api, cardId) => api.moveCard(cardId, from, path.category.id, ''))
    else await refile((api, cardId) => api.pinCard(cardId, path.category.id, ''))
    // Moving the pin it is seen from, or pinning a card seen from nowhere, takes it there.
    if ((from && from === here) || !here) seeFrom(path)
  }
</script>

<div class="pins" role="group" aria-label={t('pins.label')}>
  {#if herePath}
    {@const name = herePath.category.name}
    <button class="here" class:pinned={pinnedHere} disabled={busy} title={t(pinnedHere ? 'pins.unpin_hint' : 'pins.pin_here', { name })} aria-pressed={pinnedHere} onclick={() => void toggleHere(herePath)}>
      {#if pinnedHere}<MapPin size={11} />{:else}<MapPinOff size={11} />{/if}
      <span class="name">{name}</span>
    </button>
    {#if pinnedHere}
      <button class="action" disabled={busy} title={t('pins.move')} aria-label={t('pins.move_from', { name })} onclick={() => (picking = { moveFrom: herePath.category.id })}><MoveRight size={11} /></button>
    {/if}
    <button class="others-toggle" class:expanded={showOthers} disabled={busy} aria-expanded={showOthers} onclick={() => (showOthers = !showOthers)}>{t('pins.others', { count: others.length })} {showOthers ? '▲' : '▼'}</button>
    {#if showOthers}
      <div class="others">
        {@render list(others)}
      </div>
    {/if}
  {:else if pins.length === 0}
    <button class="add" disabled={busy} onclick={() => (picking = { moveFrom: null })}><MapPin size={11} />{t('pins.pin')}</button>
  {:else}
    {@render list(pins)}
  {/if}
</div>

{#snippet list(paths: CategoryPath[])}
  {#each paths as path (path.category.id)}
    <span class="pin">
      <button class="where" title={t('pins.go')} onclick={() => seeFrom(path)}><MapPin size={11} />{pathLabel(path)}</button>
      <button class="action unpin" disabled={busy} title={t('pins.unpin_hint', { name: path.category.name })} aria-label={t('pins.unpin_hint', { name: path.category.name })} onclick={() => void unpin(path)}><MapPinOff size={11} /></button>
    </span>
  {/each}
  <button class="add" disabled={busy} onclick={() => (picking = { moveFrom: null })}>{t('pins.pin_another')}</button>
{/snippet}

{#if picking}
  <PinPicker title={t(picking.moveFrom ? 'pins.move_title' : 'pins.pin_title')} paths={vault.categoryPaths()} exclude={detail.category_ids} onpick={(path) => void pick(path)} onclose={() => (picking = null)} />
{/if}

<style>
  .pins {
    position: relative;
    display: flex;
    flex-wrap: wrap;
    flex-shrink: 0;
    align-items: center;
    gap: 0.35rem 0.5rem;
    min-height: 2rem;
    padding: 0.35rem 1.25rem;
    background: var(--bg-elevated);
    border-bottom: 1px solid var(--border-muted);
    font-size: 0.73rem;
  }
  button:disabled {
    opacity: 0.5;
    cursor: default;
  }
  /* The category the card is seen from: accent while pinned there, danger on hover to say a click unpins. */
  .here {
    display: flex;
    align-items: center;
    gap: 0.3rem;
    padding: 0.2rem 0.55rem;
    background: var(--bg-surface);
    border: 1px solid var(--border-muted);
    border-radius: 5px;
    color: var(--text-muted);
    font-size: 0.73rem;
    cursor: pointer;
    transition:
      background var(--duration-fast),
      border-color var(--duration-fast),
      color var(--duration-fast);
  }
  .here.pinned {
    background: color-mix(in srgb, var(--accent) 10%, transparent);
    border-color: var(--accent);
    color: var(--accent);
  }
  .here:hover:not(:disabled) {
    border-color: var(--accent);
    color: var(--accent);
  }
  .here.pinned:hover:not(:disabled) {
    background: color-mix(in srgb, var(--danger) 8%, transparent);
    border-color: var(--danger);
    color: var(--danger);
  }
  .name {
    max-width: 180px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .others-toggle {
    margin-left: auto;
    padding: 0.15rem 0.45rem;
    background: none;
    border: 1px solid transparent;
    border-radius: 4px;
    color: var(--text-muted);
    font-size: 0.7rem;
    cursor: pointer;
  }
  .others-toggle:hover:not(:disabled) {
    background: var(--bg-surface);
    color: var(--text-body);
  }
  .others-toggle.expanded {
    color: var(--text-body);
  }
  .others {
    display: flex;
    flex-direction: column;
    gap: 0.3rem;
    width: 100%;
    margin-top: 0.1rem;
    padding: 0.35rem 0 0.1rem;
    border-top: 1px solid var(--border-muted);
  }
  .pin {
    display: flex;
    align-items: center;
    gap: 0.2rem;
    max-width: 100%;
    padding: 0.1rem 0.2rem 0.1rem 0.45rem;
    background: var(--bg-surface);
    border: 1px solid var(--border-muted);
    border-radius: 4px;
  }
  .where {
    display: flex;
    flex: 1;
    align-items: center;
    gap: 0.25rem;
    min-width: 0;
    padding: 0;
    overflow: hidden;
    background: none;
    border: none;
    color: var(--text-body);
    font: inherit;
    text-align: left;
    text-overflow: ellipsis;
    white-space: nowrap;
    cursor: pointer;
  }
  .where:hover {
    color: var(--accent);
    text-decoration: underline;
  }
  .add {
    display: inline-flex;
    align-items: center;
    gap: 0.25rem;
    align-self: flex-start;
    padding: 0.15rem 0.45rem;
    background: none;
    border: 1px solid var(--border);
    border-radius: 4px;
    color: var(--text-muted);
    font-size: 0.7rem;
    line-height: 1.4;
    cursor: pointer;
  }
  .add:hover:not(:disabled) {
    border-color: var(--accent);
    color: var(--accent);
  }
  .action {
    display: flex;
    flex-shrink: 0;
    align-items: center;
    padding: 0.15rem 0.2rem;
    background: none;
    border: none;
    color: var(--text-muted);
    line-height: 1;
    cursor: pointer;
  }
  .action:hover:not(:disabled) {
    color: var(--text-primary);
  }
  .unpin:hover:not(:disabled) {
    color: var(--danger);
  }
</style>
