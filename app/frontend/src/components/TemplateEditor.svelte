<script lang="ts">
  import { untrack } from 'svelte'
  import type { Block, CardTemplate } from '../lib/api/contract.gen'
  import type { BlockType } from '../lib/blocks/kinds'
  import { withKeys } from '../lib/blocks/keys'
  import { newBlock, type BlocksEdit } from '../lib/blocks/ops'
  import { askConfirm } from '../lib/confirm.svelte'
  import { t } from '../lib/i18n'
  import type { VaultStore } from '../lib/vault.svelte'
  import BlockList from './blocks/BlockList.svelte'
  import BlockPicker from './blocks/BlockPicker.svelte'
  import Dialog from './Dialog.svelte'

  // A card template: the blocks a card of a type starts with, edited with
  // the same tools as a card's own. What a block holds here is what a new
  // card starts with. Nothing is saved until Save.
  interface Props {
    vault: VaultStore
    /** The template to change; null makes a new one. */
    template: CardTemplate | null
    onclose: () => void
  }
  let { vault, template, onclose }: Props = $props()

  let name = $state(untrack(() => template?.name ?? ''))
  let blocks = $state.raw<readonly Block[]>(untrack(() => template?.blocks ?? []))
  let freshBlockId = $state<string | null>(null)
  let changed = $state(false)
  let busy = $state(false)
  const id = $props.id()

  const ready = $derived(name.trim() !== '' && !busy)

  function edit(change: BlocksEdit): void {
    blocks = change(blocks)
    changed = true
  }

  function add(type: BlockType): void {
    const block = newBlock(type, t(`block.type.${type}`))
    freshBlockId = block.id
    edit((all) => [...all, block])
  }

  async function save(): Promise<void> {
    if (!ready) return
    busy = true
    const draft = { name: name.trim(), blocks: withKeys(blocks) }
    const saved = await vault.changeCatalog('error.save', (api) => (template ? api.updateCardTemplate(template.id, draft) : api.createCardTemplate(draft)))
    busy = false
    if (saved) onclose()
  }

  async function close(): Promise<void> {
    if (changed && !(await askConfirm({ title: t('types.discard_title'), confirmLabel: t('types.discard') }))) return
    onclose()
  }

  function onenter(event: KeyboardEvent): boolean | void {
    if (!(event.ctrlKey || event.metaKey)) return false
    void save()
  }
</script>

<Dialog title={t(template ? 'types.edit_template' : 'types.new_template')} size="large" onclose={() => void close()} {onenter}>
  <div class="form">
    <label class="form-label" for="{id}-name">{t('types.template_name')}</label>
    <input id="{id}-name" class="field" type="text" autocomplete="off" data-autofocus bind:value={name} oninput={() => (changed = true)} />
    <p class="form-hint">{t('types.template_blocks_hint')}</p>
  </div>
  {#if blocks.length === 0}
    <p class="empty-note">{t('types.template_empty')}</p>
  {/if}
  <BlockList {blocks} onedit={edit} {freshBlockId} />
  {#snippet footer()}
    <span class="adder"><BlockPicker onpick={add} /></span>
    <button class="btn" onclick={() => void close()}>{t('common.cancel')}</button>
    <button class="btn primary" disabled={!ready} onclick={() => void save()}>{t('common.save')}</button>
  {/snippet}
</Dialog>

<style>
  .adder {
    margin-right: auto;
  }
</style>
