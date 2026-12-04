<script lang="ts">
  import { MapPin, MapPinOff, MoveRight, Plus } from 'lucide-svelte'
  import type { CardDetail } from '../lib/api/contract.gen'
  import { askConfirm } from '../lib/confirm.svelte'
  import { t } from '../lib/i18n'
  import { pathLabel } from '../lib/pins'
  import { route } from '../lib/route.svelte'
  import type { CategoryPath, VaultStore } from '../lib/vault.svelte'
  import PinPicker from './PinPicker.svelte'

  // Where the open card is filed. A card can sit in many categories, in
  // any project; one in none is unfiled. Each place can be gone to, moved
  // from, or left, and there is always a way to file the card somewhere
  // more.
  interface Props {
    vault: VaultStore
    detail: CardDetail
  }
  let { vault, detail }: Props = $props()

  /** The picker: filing somewhere more, or moving from a category. */
  let picking = $state<{ moveFrom: string | null } | null>(null)
  let busy = $state(false)

  const pins = $derived(detail.category_ids.flatMap((id) => vault.categoryPath(id) ?? []))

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

  async function pick(path: CategoryPath): Promise<void> {
    const from = picking?.moveFrom ?? null
    picking = null
    if (from) await refile((api, cardId) => api.moveCard(cardId, from, path.category.id, ''))
    else await refile((api, cardId) => api.pinCard(cardId, path.category.id, ''))
    // Go where the card went, keeping it open.
    if (from || !route.project) route.replace({ project: path.project.id, card: detail.card.id })
  }
</script>

<div class="pins" role="group" aria-label={t('pins.label')}>
  {#each pins as path (path.category.id)}
    <span class="pin">
      <button class="where" title={t('pins.go', { project: path.project.name })} onclick={() => route.replace({ project: path.project.id, card: detail.card.id })}><MapPin size={12} />{pathLabel(path)}</button>
      <button class="icon-btn small" disabled={busy} title={t('pins.move')} aria-label={t('pins.move_from', { name: path.category.name })} onclick={() => (picking = { moveFrom: path.category.id })}><MoveRight size={12} /></button>
      <button class="icon-btn small danger" disabled={busy} title={t('pins.unpin_hint', { name: path.category.name })} aria-label={t('pins.unpin_hint', { name: path.category.name })} onclick={() => void unpin(path)}><MapPinOff size={12} /></button>
    </span>
  {:else}
    <span class="empty-note">{t('pins.unfiled')}</span>
  {/each}
  <button class="add" disabled={busy} onclick={() => (picking = { moveFrom: null })}><Plus size={12} />{t(pins.length === 0 ? 'pins.pin' : 'pins.pin_another')}</button>
</div>

{#if picking}
  <PinPicker title={t(picking.moveFrom ? 'pins.move_title' : 'pins.pin_title')} paths={vault.categoryPaths()} exclude={detail.category_ids} onpick={(path) => void pick(path)} onclose={() => (picking = null)} />
{/if}

<style>
  .pins {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-1) var(--space-2);
    width: 100%;
    font-size: var(--text-sm);
  }
  .pin {
    display: inline-flex;
    align-items: center;
    min-width: 0;
    background: var(--bg-subtle);
    border-radius: var(--radius-sm);
  }
  .where,
  .add {
    display: inline-flex;
    align-items: center;
    gap: var(--space-1);
    min-width: 0;
    min-height: 24px;
    padding: 0 var(--space-2);
    background: none;
    border: none;
    color: var(--text-secondary);
    cursor: pointer;
  }
  .where:hover,
  .add:hover:not(:disabled) {
    color: var(--text-primary);
  }
  .add {
    border: 1px dashed var(--border);
    border-radius: var(--radius-sm);
  }
  .add:disabled {
    opacity: 0.5;
    cursor: default;
  }
</style>
