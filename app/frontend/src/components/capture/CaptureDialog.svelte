<script lang="ts">
  import { onDestroy, untrack } from 'svelte'
  import type { CaptureRequest } from '../../lib/capture/dialog.svelte'
  import { askReasons, captureOptions, captureWarnings, defaultChoices, platformName, WITH_DECK, type CaptureChoices, type CaptureTarget } from '../../lib/capture/options'
  import { Preflight } from '../../lib/capture/preflight.svelte'
  import { submitOnEnter } from '../../lib/forms'
  import { t } from '../../lib/i18n'
  import { errorMessage, showToast } from '../../lib/toast.svelte'
  import type { VaultStore } from '../../lib/vault.svelte'
  import Dialog from '../Dialog.svelte'
  import Spinner from '../Spinner.svelte'
  import CaptureMediaOptions from './CaptureMediaOptions.svelte'
  import PendingCaptures from './PendingCaptures.svelte'

  // Captures a post from its address: BRUV says what it found there, the
  // user decides what to keep of it and where the card goes. An address
  // no platform claims can still be kept, as a plain card holding the link.
  interface Props {
    vault: VaultStore
    request: CaptureRequest
    onclose: () => void
    onopencard: (cardId: string) => void
  }
  let { vault, request, onclose, onopencard }: Props = $props()

  const id = $props.id()
  const shared = untrack(() => request.shared)
  const deck = untrack(() => request.deck ?? null)
  const preflight = new Preflight((address) => vault.captures.preview(address))
  onDestroy(() => preflight.cancel())

  let url = $state(shared?.url ?? '')
  let choices = $state<CaptureChoices | null>(null)
  let categoryId = $state('')
  let inDeck = $state(deck !== null)
  let busy = $state(false)
  let failure = $state('')
  /** A share is captured without asking once, and only if nothing needs deciding. */
  let quick = untrack(() => request.quick === true)

  const preview = $derived(preflight.verdict(url))
  const reasons = $derived(preview ? askReasons(preview) : [])
  const categories = $derived(vault.view?.categories ?? [])
  const ready = $derived(preview !== null && !busy)

  if (shared?.url) void preflight.check(shared.url)

  $effect(() => {
    const found = preview
    untrack(() => {
      choices = found ? defaultChoices(found) : null
      if (found && quick && found.supported && !found.shouldAsk) void submit()
      if (found) quick = false
    })
  })

  function typed(next: string): void {
    url = next
    failure = ''
    preflight.schedule(next)
  }

  const target = (): CaptureTarget => ({ categoryId, deck: inDeck ? deck : null })

  async function capture(): Promise<void> {
    if (!preview || !choices) return
    const options = captureOptions(target(), choices, preview)
    const result = await vault.captures.capture(url.trim(), options)
    for (const warning of captureWarnings(result, options)) showToast(warning, 'info')
    if (result.pending) {
      // Still here, so the clip can be seen waiting in the list below.
      showToast(t('capture.done.pending'), 'info')
      url = ''
      void preflight.check('')
      return
    }
    showToast(t('capture.done.captured'), 'success')
    onclose()
    onopencard(result.cardId)
  }

  async function saveLink(): Promise<void> {
    const cardId = await vault.captures.saveLink({ title: shared?.title ?? '', text: shared?.text ?? '', url: url.trim() }, categoryId === WITH_DECK ? '' : categoryId)
    showToast(t('capture.done.link'), 'success')
    onclose()
    onopencard(cardId)
  }

  async function submit(): Promise<void> {
    if (!preview || busy) return
    busy = true
    failure = ''
    try {
      await (preview.supported ? capture() : saveLink())
    } catch (error) {
      failure = t(preview.supported ? 'capture.error.capture' : 'capture.error.link', { error: errorMessage(error) })
    } finally {
      busy = false
    }
  }
</script>

<Dialog title={t('capture.title')} {onclose} onenter={submitOnEnter(() => void submit())}>
  <form class="form" onsubmit={(event) => event.preventDefault()}>
    <label class="form-label" for="{id}-url">{t('capture.address')}</label>
    <input id="{id}-url" class="field" type="url" inputmode="url" autocomplete="off" spellcheck="false" placeholder={t('capture.address_placeholder')} disabled={busy} value={url} oninput={(event) => typed(event.currentTarget.value)} />
    <p class="form-hint" role="status">
      {#if preflight.checking}
        {t('capture.checking')}
      {:else if preview?.supported}
        {t('capture.found', { platform: platformName(preview.platform) })}
      {:else if !preview && !preflight.error}
        {t('capture.address_hint')}
      {/if}
    </p>

    {#if preflight.error}
      <p class="form-failure" role="alert">
        {t('capture.error.check', { error: preflight.error })}
        <button class="btn" type="button" onclick={() => void preflight.check(url)}>{t('common.retry')}</button>
      </p>
    {:else if preview && !preview.supported}
      <p class="form-warning">{t('capture.unsupported')}</p>
    {:else if preview?.blocked}
      <p class="form-warning">{t('capture.blocked')}{preview.blockedError ? ` ${t('capture.blocked_reason', { error: preview.blockedError })}` : ''}</p>
    {/if}

    {#if preview?.supported && choices}
      {#if reasons.length > 0}<p class="form-hint">{reasons.join(' ')}</p>{/if}
      {#if !preview.blocked}
        <label class="form-label" for="{id}-title">{t('capture.card_title')}</label>
        <input id="{id}-title" class="field" type="text" autocomplete="off" disabled={busy} bind:value={choices.title} />
        {#if preview.author || preview.text}
          <blockquote>
            {#if preview.author}<cite>{preview.author}{preview.handle ? ` · ${preview.handle}` : ''}</cite>{/if}
            {#if preview.text}<p>{preview.text}</p>{/if}
          </blockquote>
        {/if}
        <CaptureMediaOptions {preview} video={choices.video} imageMode={choices.imageMode} disabled={busy} onvideo={(choice) => choices && (choices.video = choice)} onimages={(mode) => choices && (choices.imageMode = mode)} />
      {/if}
    {/if}

    <label class="form-label" for="{id}-category">{t('capture.file_in')}</label>
    <select id="{id}-category" class="field" disabled={busy} bind:value={categoryId}>
      <option value="">{t('capture.unfiled')}</option>
      {#if deck}<option value={WITH_DECK}>{t('capture.with_deck')}</option>{/if}
      {#each categories as category (category.id)}
        <option value={category.id}>{category.name}</option>
      {/each}
    </select>
    {#if categories.length === 0}<p class="form-hint">{t('capture.no_project')}</p>{/if}

    <label class="check">
      <input type="checkbox" disabled={!deck || busy} bind:checked={inDeck} />
      <span>{deck ? t('capture.deck.add', { title: deck.title }) : t('capture.deck.label')}</span>
    </label>
    {#if !deck}<p class="form-hint">{t('capture.deck.none')}</p>{/if}

    {#if failure}<p class="form-failure" role="alert">{failure}</p>{/if}
  </form>

  <PendingCaptures
    {vault}
    onopencard={(cardId) => {
      onclose()
      onopencard(cardId)
    }}
  />

  {#snippet footer()}
    <button class="btn" onclick={onclose}>{t('common.cancel')}</button>
    <button class="btn primary" disabled={!ready} onclick={() => void submit()}>
      {#if busy}<Spinner />{/if}{t(preview && !preview.supported ? 'capture.save_link' : 'capture.submit')}
    </button>
  {/snippet}
</Dialog>

<style>
  blockquote {
    display: grid;
    gap: var(--space-1);
    margin: var(--space-2) 0 0;
    padding: var(--space-2) var(--space-3);
    background: var(--bg-subtle);
    border-left: 3px solid var(--border);
    border-radius: var(--radius-sm);
    font-size: var(--text-sm);
  }
  cite {
    color: var(--text-muted);
    font-style: normal;
  }
  blockquote p {
    display: -webkit-box;
    margin: 0;
    overflow: hidden;
    -webkit-line-clamp: 4;
    line-clamp: 4;
    -webkit-box-orient: vertical;
    white-space: pre-line;
  }
  .form-failure .btn {
    margin-left: var(--space-2);
  }
  .check {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    min-height: var(--hit);
    margin-top: var(--space-2);
  }
  .form :global(fieldset) {
    margin-top: var(--space-2);
  }
</style>
