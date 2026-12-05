<script lang="ts">
  import { CloudOff } from 'lucide-svelte'
  import { t } from '../lib/i18n'
  import { offline } from '../lib/offline.svelte'
  import { markTone, statusText } from '../lib/offline/text'

  // A card kept on this device says so wherever it is listed: quietly when
  // it is up to date, louder when it has changes waiting or needs a choice.
  interface Props {
    cardId: string
  }
  let { cardId }: Props = $props()

  const summary = $derived(offline.summary(cardId))
</script>

{#if summary}
  {@const label = t('offline.mark', { status: statusText(summary, offline.working) })}
  <span class="mark {markTone(summary)}" title={label} aria-label={label} role="img"><CloudOff size={11} /></span>
{/if}

<style>
  .mark {
    display: inline-flex;
    flex: none;
    color: var(--text-faint);
  }
  .pending {
    color: var(--accent);
  }
  .attention {
    color: var(--warning);
  }
</style>
