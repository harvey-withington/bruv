<script lang="ts">
  import { CloudOff } from 'lucide-svelte'
  import { t } from '../lib/i18n'
  import { offline } from '../lib/offline.svelte'
  import { markTone, statusText } from '../lib/offline/text'

  // The "available offline" mark for a card, as 1.0's: a small cloud-off
  // icon whose colour says how its copy stands: quiet when synced, accent
  // with edits waiting, warning when it needs a choice or a retry. Nothing
  // for a card that isn't kept offline. On cards (11) and in the card
  // dialog's header (14).
  interface Props {
    cardId: string
    size?: number
  }
  let { cardId, size = 11 }: Props = $props()

  const summary = $derived(offline.summary(cardId))
</script>

{#if summary}
  {@const label = t('offline.mark', { status: statusText(summary, offline.working) })}
  <span class="offline-mark {markTone(summary)}" title={label} aria-label={label} role="img"><CloudOff {size} /></span>
{/if}

<style>
  .offline-mark {
    display: inline-flex;
    flex-shrink: 0;
    color: var(--text-muted);
  }
  .offline-mark.pending {
    color: var(--accent);
  }
  .offline-mark.attention {
    color: var(--warning);
  }
</style>
