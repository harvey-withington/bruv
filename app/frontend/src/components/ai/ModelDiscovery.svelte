<script lang="ts">
  import { onMount } from 'svelte'
  import type { DiscoveredModel } from '../../lib/api/contract.gen'
  import { t } from '../../lib/i18n'
  import { errorMessage } from '../../lib/toast.svelte'
  import Spinner from '../Spinner.svelte'

  // Find models: asks a provider what it offers and lets some be ticked
  // and added. The asking is also the test of the provider's address and
  // key: an answer means they work.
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
    <p class="form-hint busy" role="status"><Spinner />{t('llm.discover.loading')}</p>
  {:else if phase === 'error'}
    <p class="form-failure" role="alert">{t('llm.discover.failed', { error: failure })}</p>
  {:else if found.length === 0}
    <p class="form-hint" role="status">{t('llm.discover.none')}</p>
  {:else}
    <p class="form-hint" role="status">{t(found.length === 1 ? 'llm.discover.connected_one' : 'llm.discover.connected_many', { count: found.length })}</p>
    {#if found.length > FILTER_FROM}
      <input class="field" type="search" aria-label={t('llm.discover.filter')} placeholder={t('llm.discover.filter')} bind:value={filter} />
    {/if}
    <ul>
      {#each shown as model (model.id)}
        {@const added = existing.includes(model.id)}
        <li>
          <label>
            <input type="checkbox" checked={added || picked[model.id] === true} disabled={added} onchange={(event) => (picked[model.id] = event.currentTarget.checked)} />
            <span class="id">{model.id}</span>
            {#if model.label && model.label !== model.id}<span class="form-hint">{model.label}</span>{/if}
            {#if added}<span class="mark">{t('llm.discover.added')}</span>{/if}
          </label>
        </li>
      {/each}
    </ul>
    {#if shown.length === 0}<p class="form-hint">{t('llm.discover.no_match')}</p>{/if}
  {/if}
  <div class="actions">
    {#if phase === 'error'}<button class="btn" onclick={() => void ask()}>{t('common.retry')}</button>{/if}
    <button class="btn" onclick={onclose}>{t('common.cancel')}</button>
    <button class="btn primary" disabled={chosen.length === 0} onclick={() => onadd(chosen)}>{t('llm.discover.add', { count: chosen.length })}</button>
  </div>
</div>

<style>
  .discovery {
    display: grid;
    gap: var(--space-2);
    padding: var(--space-2);
    border: 1px solid var(--border);
    border-radius: var(--radius-sm);
  }
  .busy {
    display: flex;
    align-items: center;
    gap: var(--space-2);
  }
  .form-failure {
    margin: 0;
    overflow-wrap: anywhere;
  }
  ul {
    display: grid;
    max-height: 14rem;
    margin: 0;
    padding: 0;
    overflow-y: auto;
    list-style: none;
  }
  label {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-2);
    min-height: var(--hit);
    cursor: pointer;
  }
  label input {
    margin: 0;
    accent-color: var(--accent);
  }
  .id {
    font-family: monospace;
    overflow-wrap: anywhere;
  }
  .mark {
    padding: 0 var(--space-1);
    background: var(--bg-subtle);
    border-radius: var(--radius-sm);
    color: var(--text-muted);
    font-size: var(--text-sm);
  }
  .actions {
    display: flex;
    justify-content: flex-end;
    gap: var(--space-2);
  }
</style>
