<script lang="ts">
  import { onMount } from 'svelte'
  import type { DiscoveredModel } from '../../lib/api/contract.gen'
  import { t } from '../../lib/i18n'
  import { layer } from '../../lib/layers'
  import { errorMessage } from '../../lib/toast.svelte'

  // Find models, as 1.0's: asks a provider what it offers and lets some
  // be ticked and added. Models already set up on it show as added.
  interface Props {
    /** Asks the provider; rejects with why it couldn't. */
    load: () => Promise<DiscoveredModel[]>
    /** The model names already set up on this provider. */
    existing: readonly string[]
    onadd: (models: DiscoveredModel[]) => void
    onclose: () => void
  }
  let { load, existing, onadd, onclose }: Props = $props()

  /** More models than this and a filter is worth showing. */
  const FILTER_FROM = 8

  let phase = $state<'loading' | 'ready' | 'error'>('loading')
  let failure = $state('')
  let found = $state<DiscoveredModel[]>([])
  let picked = $state<Record<string, boolean>>({})
  let filter = $state('')
  /** Enter in the filter is the filter's: it neither saves nor closes the dialog around it. */
  let filtering = $state(false)

  const shown = $derived.by(() => {
    const needle = filter.trim().toLowerCase()
    return needle ? found.filter((model) => model.id.toLowerCase().includes(needle) || (model.label ?? '').toLowerCase().includes(needle)) : found
  })
  const chosen = $derived(found.filter((model) => picked[model.id] && !existing.includes(model.id)))

  async function ask(): Promise<void> {
    phase = 'loading'
    try {
      found = await load()
      phase = 'ready'
    } catch (error) {
      failure = errorMessage(error)
      phase = 'error'
    }
  }
  onMount(() => void ask())
</script>

<div class="discovery" role="group" aria-label={t('llm.discover.title')}>
  {#if phase === 'loading'}
    <p class="discovery-status" role="status">{t('llm.discover.loading')}</p>
  {:else if phase === 'error'}
    <p class="discovery-status error" role="alert">{t('llm.discover.failed', { error: failure })}</p>
  {:else if found.length === 0}
    <p class="discovery-status" role="status">{t('llm.discover.none')}</p>
  {:else}
    {#if found.length > FILTER_FROM}
      <input class="discovery-filter" type="search" aria-label={t('llm.discover.filter')} placeholder={t('llm.discover.filter')} bind:value={filter} onfocus={() => (filtering = true)} onblur={() => (filtering = false)} use:layer={{ enabled: filtering, onEscape: () => false, onEnter: () => {} }} />
    {/if}
    <ul class="discovery-list">
      {#each shown as model (model.id)}
        {@const added = existing.includes(model.id)}
        <li>
          <label class="discovery-row" class:added>
            <input type="checkbox" checked={added || picked[model.id] === true} disabled={added} onchange={(event) => (picked[model.id] = event.currentTarget.checked)} />
            <span class="discovery-id">{model.id}</span>
            {#if model.label && model.label !== model.id}<span class="discovery-label">{model.label}</span>{/if}
            {#if added}<span class="discovery-added">{t('llm.discover.added')}</span>{/if}
          </label>
        </li>
      {/each}
    </ul>
  {/if}
  <div class="discovery-actions">
    <button class="btn primary" disabled={chosen.length === 0} onclick={() => onadd(chosen)}>{t('llm.discover.add', { count: chosen.length })}</button>
    {#if phase === 'error'}<button class="btn subtle" onclick={() => void ask()}>{t('common.retry')}</button>{/if}
    <button class="btn subtle" onclick={onclose}>{t('common.cancel')}</button>
  </div>
</div>

<style>
  .discovery {
    display: flex;
    flex-direction: column;
    gap: 0.4rem;
    padding: 0.5rem;
    background: var(--bg-surface);
    border: 1px solid var(--border-muted);
    border-radius: 6px;
  }
  .discovery-status {
    margin: 0;
    color: var(--text-muted);
    font-size: 0.78rem;
    overflow-wrap: anywhere;
  }
  .discovery-status.error {
    color: var(--danger);
  }
  .discovery-filter {
    padding: 0.3rem 0.5rem;
    background: var(--bg-base);
    border: 1px solid var(--border);
    border-radius: 5px;
    color: var(--text-primary);
    font-size: 0.8rem;
  }
  .discovery-list {
    display: flex;
    flex-direction: column;
    max-height: 14rem;
    margin: 0;
    padding: 0;
    overflow-y: auto;
    list-style: none;
  }
  .discovery-row {
    display: flex;
    align-items: center;
    gap: 0.4rem;
    padding: 0.2rem 0.25rem;
    border-radius: 4px;
    font-size: 0.78rem;
    cursor: pointer;
  }
  .discovery-row:hover {
    background: var(--bg-subtle-hover);
  }
  .discovery-row.added {
    opacity: 0.7;
    cursor: default;
  }
  .discovery-row input {
    margin: 0;
  }
  .discovery-id {
    color: var(--text-body);
    font-family: monospace;
  }
  .discovery-label {
    overflow: hidden;
    color: var(--text-muted);
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .discovery-added {
    margin-left: auto;
    color: var(--text-muted);
    font-size: 0.68rem;
  }
  .discovery-actions {
    display: flex;
    gap: 0.4rem;
  }
  .btn {
    min-height: 0;
    padding: 0.35rem 0.75rem;
    border-radius: 6px;
    font-size: 0.78rem;
  }
  .btn.subtle {
    background: none;
    border-color: transparent;
    color: var(--text-muted);
  }
</style>
