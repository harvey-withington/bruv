<script lang="ts">
  import type { CardTypeInfo } from '../lib/api/contract.gen'
  import { t } from '../lib/i18n'

  // A card's type, as a small coloured label. A type the vault no longer
  // has is shown by its id; no type at all says "None".
  interface Props {
    /** The card's type id. */
    id: string
    /** The type itself, when the vault knows it. */
    type?: CardTypeInfo | null
  }
  let { id, type = null }: Props = $props()
</script>

<span class="type-badge" class:colored={id !== ''} style:--type={id ? (type?.color ?? 'var(--text-muted)') : undefined}>{type?.label ?? (id || t('card.no_type'))}</span>

<style>
  /* 1.0's type badge: white on the type's colour; no type is muted on the surface. */
  .type-badge {
    display: inline-block;
    padding: 0.1rem 0.4rem;
    background: var(--bg-elevated);
    border-radius: 3px;
    color: var(--text-muted);
    font-size: 0.65rem;
    font-weight: 600;
    letter-spacing: 0.05em;
    line-height: 1.4;
    text-transform: uppercase;
    white-space: nowrap;
  }
  .type-badge.colored {
    background: var(--type);
    color: var(--on-color);
  }
</style>
