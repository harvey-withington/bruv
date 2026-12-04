<script lang="ts">
  import { untrack } from 'svelte'
  import type { Card, PromotedProject } from '../lib/api/contract.gen'
  import { submitOnEnter } from '../lib/forms'
  import { t } from '../lib/i18n'
  import { joinPath } from '../lib/pins'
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
  const streams = $derived((vault.tree?.brands ?? []).flatMap((brand) => brand.streams.map((stream) => ({ id: stream.id, label: joinPath([brand.name, stream.name]) }))))
  const hasDescription = $derived((card.description ?? '').trim() !== '')

  let name = $state(untrack(() => card.title))
  // Starts on the stream of the project on show, else the first there is.
  let streamId = $state(untrack(() => vault.path(vault.projectId)?.stream.id ?? streams[0]?.id ?? ''))
  let copyDescription = $state(false)
  let busy = $state(false)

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
  <form class="form" onsubmit={(event) => event.preventDefault()}>
    <p class="form-hint">{t('promote.intro')}</p>

    <label class="form-label" for="{fieldId}-name">{t('promote.name')}</label>
    <input id="{fieldId}-name" class="field" type="text" autocomplete="off" bind:value={name} data-autofocus onfocus={(event) => event.currentTarget.select()} />

    <label class="form-label" for="{fieldId}-stream">{t('promote.stream')}</label>
    <select id="{fieldId}-stream" class="field" bind:value={streamId} disabled={streams.length === 0}>
      {#each streams as stream (stream.id)}
        <option value={stream.id}>{stream.label}</option>
      {/each}
    </select>
    {#if streams.length === 0}
      <p class="form-hint">{t('promote.no_streams')}</p>
    {/if}

    {#if hasDescription}
      <label class="check">
        <input type="checkbox" bind:checked={copyDescription} />
        {t('promote.copy_description')}
      </label>
    {/if}
  </form>
  {#snippet footer()}
    <button class="btn" onclick={onclose}>{t('common.cancel')}</button>
    <button class="btn primary" disabled={!ready} onclick={() => void submit()}>{t(busy ? 'promote.working' : 'promote.submit')}</button>
  {/snippet}
</Dialog>

<style>
  .check {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    margin-top: var(--space-3);
    cursor: pointer;
  }
  .check input {
    margin: 0;
    accent-color: var(--accent);
  }
</style>
