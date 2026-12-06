<script lang="ts">
  import { CloudOff } from 'lucide-svelte'
  import { t } from '../lib/i18n'
  import { keptFileLimit, offline } from '../lib/offline.svelte'

  // Whether one attachment of a card kept offline is on this device: the
  // card's own offline mark, quiet when the file is kept, warning when it
  // isn't (too big, or it couldn't be downloaded). Nothing for a card that
  // isn't kept, so a trip's documents can be checked before leaving.
  interface Props {
    cardId: string
    attachmentId: string
  }
  let { cardId, attachmentId }: Props = $props()

  const summary = $derived(offline.summary(cardId))
  const skipped = $derived(summary?.skipped.find((file) => file.id === attachmentId))
  const kept = $derived(summary?.kept.includes(attachmentId) ?? false)
  const label = $derived.by(() => {
    if (skipped?.reason === 'too_big') return t('offline.file.too_big', { size: keptFileLimit() })
    if (skipped) return t('offline.file.failed')
    return kept ? t('offline.file.kept') : ''
  })
</script>

{#if label}
  <span class="attachment-offline" class:missing={skipped !== undefined} title={label} aria-label={label} role="img"><CloudOff size={11} /></span>
{/if}

<style>
  .attachment-offline {
    display: inline-flex;
    flex-shrink: 0;
    color: var(--text-muted);
  }
  .attachment-offline.missing {
    color: var(--warning);
  }
</style>
