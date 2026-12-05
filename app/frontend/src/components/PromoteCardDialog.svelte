<script lang="ts">
  import { untrack } from 'svelte'
  import type { Card, PromotedProject } from '../lib/api/contract.gen'
  import { submitOnEnter } from '../lib/forms'
  import { t } from '../lib/i18n'
  import type { VaultStore } from '../lib/vault.svelte'
  import Dialog from './Dialog.svelte'

  // Making a project of a card: a new project in a stream, with the card
  // filed in its first category. The card stays wherever else it is.
  interface Props {
    vault: VaultStore
    card: Card
    /** The project was made. Whoever opened the dialog closes it. */
    onpromoted: (promoted: PromotedProject) => void
    onclose: () => void
  }
  let { vault, card, onpromoted, onclose }: Props = $props()

  const fieldId = $props.id()
  const brands = $derived(vault.tree?.brands ?? [])
  const hasDescription = $derived((card.description ?? '').trim() !== '')

  let name = $state(untrack(() => card.title))
  // Starts on the brand and stream of the project on show, else the first there are.
  const shown = untrack(() => vault.path(vault.projectId))
  let brandId = $state(untrack(() => shown?.brand.id ?? brands[0]?.id ?? ''))
  const streams = $derived(brands.find((brand) => brand.id === brandId)?.streams ?? [])
  let streamId = $state(untrack(() => shown?.stream.id ?? streams[0]?.id ?? ''))
  let copyDescription = $state(false)
  let busy = $state(false)

  /** A brand picked: its first stream, as 1.0 did. */
  function pickBrand(): void {
    streamId = streams[0]?.id ?? ''
  }

  const ready = $derived(name.trim() !== '' && streamId !== '' && !busy)

  async function submit(): Promise<void> {
    if (!ready) return
    busy = true
    const promoted = await vault.promoteCard(card.id, { stream_id: streamId, name: name.trim(), copy_description: hasDescription && copyDescription })
    busy = false
    if (promoted) onpromoted(promoted)
  }
</script>

<Dialog title={t('promote.title')} size="small" {onclose} onenter={submitOnEnter(() => void submit())}>
  <form class="body" onsubmit={(event) => event.preventDefault()}>
    <p class="intro">{t('promote.intro')}</p>

    <div class="field-row">
      <label class="field-label" for="{fieldId}-name">{t('promote.name')}</label>
      <input id="{fieldId}-name" class="field-input" type="text" autocomplete="off" placeholder={t('promote.name_placeholder')} bind:value={name} data-autofocus onfocus={(event) => event.currentTarget.select()} />
    </div>

    <div class="field-row">
      <span class="field-label">{t('promote.stream')}</span>
      {#if brands.length === 0}
        <span class="hint">{t('promote.no_streams')}</span>
      {:else}
        <div class="picker-row">
          <select class="field-select" aria-label={t('promote.brand')} bind:value={brandId} onchange={pickBrand}>
            {#each brands as brand (brand.id)}
              <option value={brand.id}>{brand.name}</option>
            {/each}
          </select>
          <select class="field-select" aria-label={t('promote.stream')} bind:value={streamId} disabled={streams.length === 0}>
            {#each streams as stream (stream.id)}
              <option value={stream.id}>{stream.name}</option>
            {/each}
          </select>
        </div>
        {#if streams.length === 0}
          <span class="hint">{t('promote.no_streams')}</span>
        {/if}
      {/if}
    </div>

    {#if hasDescription}
      <label class="check-row">
        <input type="checkbox" bind:checked={copyDescription} />
        <span>{t('promote.copy_description')}</span>
      </label>
    {/if}
  </form>
  {#snippet footer()}
    <button class="btn" onclick={onclose}>{t('common.cancel')}</button>
    <button class="btn primary" disabled={!ready} onclick={() => void submit()}>{t(busy ? 'promote.working' : 'promote.submit')}</button>
  {/snippet}
</Dialog>

<style>
  /* 1.0's promote dialog body. */
  .body {
    display: flex;
    flex-direction: column;
    gap: 0.85rem;
  }
  .intro {
    margin: 0;
    color: var(--text-muted);
    font-size: 0.8rem;
  }
  .field-row {
    display: flex;
    flex-direction: column;
    gap: 0.35rem;
  }
  .field-label {
    color: var(--text-muted);
    font-size: 0.85rem;
    font-weight: 500;
  }
  .field-input,
  .field-select {
    min-width: 0;
    background: var(--bg-elevated);
    border: 1px solid var(--border);
    border-radius: 6px;
    color: var(--text-primary);
    font-size: 0.85rem;
    outline: none;
  }
  .field-input {
    width: 100%;
    padding: 0.45rem 0.6rem;
  }
  .field-select {
    flex: 1;
    padding: 0.45rem 0.4rem;
  }
  .field-input:focus,
  .field-select:focus {
    border-color: var(--accent);
  }
  .field-select:disabled {
    opacity: 0.5;
  }
  .picker-row {
    display: flex;
    gap: 0.5rem;
  }
  .check-row {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    color: var(--text-primary);
    font-size: 0.85rem;
    cursor: pointer;
  }
  .check-row input {
    cursor: pointer;
  }
  .hint {
    color: var(--text-muted);
    font-size: 0.75rem;
  }
</style>
