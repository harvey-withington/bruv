<script lang="ts">
  import { RefreshCw } from 'lucide-svelte'
  import { untrack } from 'svelte'
  import type { PendingCapture } from '../../lib/api/contract.gen'
  import { captureWarnings, platformName, targetOptions } from '../../lib/capture/options'
  import { t } from '../../lib/i18n'
  import { errorMessage, showToast } from '../../lib/toast.svelte'
  import type { VaultStore } from '../../lib/vault.svelte'
  import LoadError from '../LoadError.svelte'
  import Spinner from '../Spinner.svelte'

  // The clips waiting to be finished: posts a platform wouldn't let the
  // server read, kept as cards holding only the address. Each can be
  // tried again from here; the clipper extension finishes them too.
  interface Props {
    vault: VaultStore
    onopencard: (cardId: string) => void
  }
  let { vault, onopencard }: Props = $props()

  const pending = $derived(vault.captures.pending)
  let finishing = $state<string | null>(null)

  $effect(() => {
    const list = pending
    untrack(() => void list.refresh())
  })

  /** Why a clip can't be tried again from here; "" when it can. */
  function stuck(clip: PendingCapture): string {
    if (!clip.url) return t('capture.pending.no_address')
    if (!clip.platform) return t('capture.pending.no_platform')
    return ''
  }

  async function finish(clip: PendingCapture): Promise<void> {
    finishing = clip.cardId
    try {
      const result = await vault.captures.finish(clip.cardId)
      showToast(t('capture.pending.finished'), 'success')
      for (const warning of captureWarnings(result, targetOptions({ categoryId: '', deck: null }))) showToast(warning, 'info')
      await pending.refresh()
    } catch (error) {
      showToast(t('capture.error.finish', { error: errorMessage(error) }), 'error')
    } finally {
      finishing = null
    }
  }
</script>

<section class="pending" aria-label={t('capture.pending.title')}>
  <h3>{t('capture.pending.title')}</h3>
  {#if pending.state === 'error'}
    <LoadError message={t('capture.error.pending', { error: pending.error })} onretry={() => void pending.refresh()} />
  {:else if pending.state !== 'ready'}
    <p class="empty-note">{t('common.loading')}</p>
  {:else if pending.items.length === 0}
    <p class="empty-note">{t('capture.pending.none')}</p>
  {:else}
    <p class="form-hint">{t('capture.pending.hint')}</p>
    <ul>
      {#each pending.items as clip (clip.cardId)}
        {@const why = stuck(clip)}
        <li>
          <button class="open" title={t('capture.pending.open')} onclick={() => onopencard(clip.cardId)}>
            <span class="title">{clip.title}</span>
            <span class="where">{clip.platform ? platformName(clip.platform) : ''} {clip.url}</span>
          </button>
          <button class="btn" disabled={why !== '' || finishing !== null} title={why || t('capture.pending.retry_hint')} aria-label={t('capture.pending.retry_named', { title: clip.title })} onclick={() => void finish(clip)}>
            {#if finishing === clip.cardId}<Spinner />{t('capture.pending.retrying')}{:else}<RefreshCw size={14} />{t('capture.pending.retry')}{/if}
          </button>
        </li>
      {/each}
    </ul>
  {/if}
</section>

<style>
  .pending {
    display: grid;
    gap: var(--space-2);
    margin-top: var(--space-4);
    padding-top: var(--space-3);
    border-top: 1px solid var(--border);
  }
  h3 {
    margin: 0;
    font-size: var(--text-md);
  }
  ul {
    display: grid;
    gap: var(--space-1);
    margin: 0;
    padding: 0;
    list-style: none;
  }
  li {
    display: flex;
    align-items: center;
    gap: var(--space-2);
  }
  .open {
    display: grid;
    flex: 1;
    min-width: 0;
    padding: var(--space-1) var(--space-2);
    background: none;
    border: 0;
    border-radius: var(--radius-sm);
    color: inherit;
    text-align: left;
    cursor: pointer;
  }
  .open:hover {
    background: var(--bg-subtle);
  }
  .title,
  .where {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .where {
    color: var(--text-muted);
    font-size: var(--text-sm);
  }
</style>
