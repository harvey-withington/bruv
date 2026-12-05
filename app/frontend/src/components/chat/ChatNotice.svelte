<script lang="ts">
  import { Info, TriangleAlert } from 'lucide-svelte'
  import type { ChatNotice } from '../../lib/api/contract.gen'
  import { noticeText, noticeWarns } from '../../lib/chat/labels'

  // Why a turn ended unusually (cut off, refused, stopped, over budget):
  // the whole of a system message, or a footer under an answer's text.
  interface Props {
    notice: ChatNotice
    footer?: boolean
  }
  let { notice, footer = false }: Props = $props()

  const warning = $derived(noticeWarns(notice))
</script>

<div class="notice" class:footer class:warning role="note">
  {#if warning}<TriangleAlert size={11} />{:else}<Info size={11} />{/if}
  <span>{noticeText(notice)}</span>
</div>

<style>
  .notice {
    display: flex;
    align-items: flex-start;
    gap: 5px;
    color: var(--text-muted);
    font-size: 0.75rem;
    font-style: normal;
  }
  .notice :global(svg) {
    flex-shrink: 0;
    margin-top: 2px;
  }
  .warning {
    color: var(--warning);
  }
  .footer {
    margin-top: 6px;
    padding-top: 6px;
    border-top: 1px solid var(--border-muted);
  }
</style>
