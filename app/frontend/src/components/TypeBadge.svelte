<script lang="ts">
  import type { CardTypeInfo } from '../lib/api/contract.gen'
  import { isLight } from '../lib/color'
  import { t } from '../lib/i18n'
  import Icon from './Icon.svelte'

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

<span class="type-badge" class:colored={type?.color} class:light={isLight(type?.color)} style:--type={type?.color}>
  {#if type?.icon}<Icon value={type.icon} size={10} />{/if}
  {type?.label ?? (id || t('card.no_type'))}
</span>

<style>
  .type-badge {
    display: inline-flex;
    align-items: center;
    gap: 2px;
    padding: 0 var(--space-1);
    background: var(--bg-subtle);
    border-radius: var(--radius-sm);
    color: var(--text-secondary);
    font-size: 0.65rem;
    font-weight: 700;
    letter-spacing: 0.04em;
    line-height: 1.25rem;
    text-transform: uppercase;
    white-space: nowrap;
  }
  .type-badge.colored {
    background: var(--type);
    color: var(--on-color);
  }
  .type-badge.light {
    color: var(--on-light);
  }
</style>
