<script lang="ts">
  import type { CardDetail } from '../../lib/api/contract.gen'
  import type { BlocksEdit } from '../../lib/blocks/ops'
  import { t } from '../../lib/i18n'
  import { showToast } from '../../lib/toast.svelte'
  import type { VaultStore } from '../../lib/vault.svelte'
  import BlockList from './BlockList.svelte'
  import type { BlockHost } from './types'

  // The blocks of the open card: every change goes to the vault, which
  // shows it at once and saves.
  interface Props {
    vault: VaultStore
    detail: CardDetail
    /** A block added a moment ago: it is opened, ready to type in. */
    freshBlockId?: string | null
  }
  let { vault, detail, freshBlockId = null }: Props = $props()

  const host = $derived<BlockHost>({ vault, cardId: detail.card.id, cardTitle: detail.card.title, categoryIds: detail.category_ids })

  const edit = (change: BlocksEdit, failKey?: string) => void vault.editBlocks(change, failKey)

  /** Makes a card of a checklist item, filed where this card is. */
  async function promoteItem(title: string): Promise<boolean> {
    const shown = detail.category_ids.find((id) => vault.category(id) !== null)
    const draft = { title, type: detail.card.type || undefined, category_id: shown ?? detail.category_ids[0] }
    const created = await vault.attempt('error.create', (api) => api.createCard(draft))
    if (created) showToast(t('block.items.promoted', { title }), 'success')
    return created !== undefined
  }
</script>

<BlockList blocks={detail.card.blocks} onedit={edit} {freshBlockId} onpromoteitem={promoteItem} {host} />
