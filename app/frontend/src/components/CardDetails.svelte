<script lang="ts">
  import type { CardDetail } from '../lib/api/contract.gen'
  import { isoToDateInput } from '../lib/dateTimeInput'
  import { t } from '../lib/i18n'
  import type { VaultStore } from '../lib/vault.svelte'
  import MarkdownField from './MarkdownField.svelte'
  import TagsField from './TagsField.svelte'
  import CardBlocks from './blocks/CardBlocks.svelte'

  // The open card's Details tab, as 1.0 laid it out: the due date and the
  // tags side by side, the description in full, then the card's blocks.
  interface Props {
    vault: VaultStore
    detail: CardDetail
    /** A block added a moment ago: it is opened, ready to type in. */
    freshBlockId: string | null
    ondescribe: (description: string) => void
  }
  let { vault, detail, freshBlockId, ondescribe }: Props = $props()

  /** The due date is a day; it is kept as that day's first moment, UTC. */
  function setDue(day: string): void {
    void vault.editCard({ due_date: day ? `${day}T00:00:00Z` : '' })
  }
</script>

<div class="fields">
  <label class="cell">
    <span class="label">{t('card.due')}</span>
    <input class="date" type="date" value={isoToDateInput(detail.card.due_date)} onchange={(event) => setDue(event.currentTarget.value)} />
  </label>
  <div class="cell tags">
    <span class="label">{t('card.tags')}</span>
    <TagsField tags={detail.card.tags} projectTags={vault.view?.tags} tagColors={vault.tagColors} onchange={(tags) => void vault.editCard({ tags })} />
  </div>
</div>

<section>
  <h3>{t('card.description')}</h3>
  <MarkdownField value={detail.card.description ?? ''} label={t('card.description')} placeholder={t('card.description_placeholder')} capped={false} onsave={ondescribe} />
</section>

<CardBlocks {vault} {detail} {freshBlockId} />

<style>
  .fields {
    display: flex;
    flex-wrap: wrap;
    align-items: start;
    gap: 0.75rem 1.5rem;
    margin-bottom: 0.5rem;
  }
  .cell {
    display: flex;
    flex-direction: column;
    gap: 0.25rem;
  }
  .tags {
    flex: 1;
    min-width: 200px;
  }
  .label {
    color: var(--text-secondary);
    font-size: 0.7rem;
    font-weight: 600;
    letter-spacing: 0.05em;
    text-transform: uppercase;
  }
  .date {
    width: auto;
    padding: 0.4rem 0.6rem;
    background: var(--bg-elevated);
    border: 1px solid var(--border);
    border-radius: 6px;
    color: var(--text-primary);
    font-size: 0.85rem;
    outline: none;
  }
  .date:focus {
    border-color: var(--accent);
  }
  h3 {
    margin: 0 0 0.5rem;
    color: var(--text-secondary);
    font-size: 0.8rem;
    font-weight: 600;
    letter-spacing: 0.05em;
    text-transform: uppercase;
  }
</style>
