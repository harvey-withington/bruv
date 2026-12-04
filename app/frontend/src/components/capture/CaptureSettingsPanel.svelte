<script lang="ts">
  import { untrack } from 'svelte'
  import type { CapturePrefs, CaptureTriggers } from '../../lib/api/contract.gen'
  import { ASK_MODES, IMAGE_MODES, VIDEO_MODES } from '../../lib/capture/options'
  import { t } from '../../lib/i18n'
  import { session } from '../../lib/session.svelte'
  import { errorMessage, showToast } from '../../lib/toast.svelte'
  import LoadError from '../LoadError.svelte'
  import RadioRows from '../RadioRows.svelte'
  import Toggle from '../Toggle.svelte'

  // Settings, Capture: what a capture keeps when nobody is asked, and
  // when to ask. These belong to the open vault, so every device that
  // captures into it agrees. Each change is saved as it is made.
  const id = $props.id()
  const captures = $derived(session.vault?.captures ?? null)
  const prefs = $derived(captures?.prefs ?? null)
  let saving = $state(false)

  $effect(() => {
    const store = captures
    untrack(() => void store?.loadPrefs())
  })

  const rows = (modes: readonly string[], group: string) => modes.map((mode) => ({ value: mode, label: t(`capture.settings.${group}.${mode}`), hint: t(`capture.settings.${group}.${mode}_hint`) }))
  const videoRows = rows(VIDEO_MODES, 'video')
  const imageRows = rows(IMAGE_MODES, 'images')
  const askRows = rows(ASK_MODES, 'ask')
  const asksByTrigger = $derived((prefs?.askMode ?? 'triggers') === 'triggers')

  async function save(change: Partial<CapturePrefs>): Promise<void> {
    if (!captures || !prefs) return
    saving = true
    try {
      await captures.savePrefs({ ...prefs, ...change })
    } catch (error) {
      showToast(t('capture.error.save_prefs', { error: errorMessage(error) }), 'error')
      // What is on show goes back to what the vault holds.
      await captures.loadPrefs()
    } finally {
      saving = false
    }
  }

  const trigger = (change: Partial<CaptureTriggers>) => (prefs ? save({ triggers: { ...prefs.triggers, ...change } }) : undefined)

  /** A whole number of at least `least`; a blank or lesser field is `least`. */
  function count(raw: string, least: number): number {
    const value = Math.floor(Number(raw))
    return Number.isFinite(value) && value > least ? value : least
  }
</script>

{#if !captures}
  <p class="empty-note">{t('capture.settings.no_vault')}</p>
{:else if captures.prefsState === 'error'}
  <LoadError message={t('capture.error.load_prefs', { error: captures.prefsError })} onretry={() => void captures.loadPrefs()} />
{:else if !prefs}
  <p class="empty-note">{t('common.loading')}</p>
{:else}
  <p class="form-hint">{t('capture.settings.intro')}</p>

  <section class="form">
    <RadioRows legend={t('capture.video.title')} rows={videoRows} value={prefs.videoMode ?? 'fit'} disabled={saving} onchange={(videoMode) => void save({ videoMode })} />
    <label class="form-label" for="{id}-budget">{t('capture.settings.budget')}</label>
    <input id="{id}-budget" class="field short" type="number" inputmode="numeric" min="1" disabled={saving} value={prefs.videoBudgetMB ?? 50} onchange={(event) => void save({ videoBudgetMB: count(event.currentTarget.value, 1) })} />
    <p class="form-hint">{t('capture.settings.budget_hint')}</p>
  </section>

  <section class="form">
    <RadioRows legend={t('capture.images.title')} rows={imageRows} value={prefs.imageMode ?? 'all'} disabled={saving} onchange={(imageMode) => void save({ imageMode })} />
  </section>

  <section class="form">
    <RadioRows legend={t('capture.settings.ask.title')} rows={askRows} value={prefs.askMode ?? 'triggers'} disabled={saving} onchange={(askMode) => void save({ askMode })} />

    <fieldset class="form" disabled={saving || !asksByTrigger}>
      <legend>{t('capture.settings.triggers.title')}</legend>
      {#if !asksByTrigger}<p class="form-hint">{t('capture.settings.triggers.off')}</p>{/if}
      <label class="form-label" for="{id}-video-over">{t('capture.settings.triggers.video_over')}</label>
      <input id="{id}-video-over" class="field short" type="number" inputmode="numeric" min="0" value={prefs.triggers.videoOverMB ?? 0} onchange={(event) => void trigger({ videoOverMB: count(event.currentTarget.value, 0) })} />
      <label class="form-label" for="{id}-gallery-over">{t('capture.settings.triggers.gallery_over')}</label>
      <input id="{id}-gallery-over" class="field short" type="number" inputmode="numeric" min="0" value={prefs.triggers.galleryOverCount ?? 0} onchange={(event) => void trigger({ galleryOverCount: count(event.currentTarget.value, 0) })} />
      <p class="form-hint">{t('capture.settings.triggers.zero_hint')}</p>
      <Toggle checked={prefs.triggers.unsupportedUrl === true} disabled={saving || !asksByTrigger} label={t('capture.settings.triggers.unsupported')} text={t('capture.settings.triggers.unsupported')} onchange={(unsupportedUrl) => void trigger({ unsupportedUrl })} />
      <Toggle checked={prefs.triggers.blocked === true} disabled={saving || !asksByTrigger} label={t('capture.settings.triggers.blocked')} text={t('capture.settings.triggers.blocked')} onchange={(blocked) => void trigger({ blocked })} />
    </fieldset>
  </section>
{/if}

<style>
  section {
    margin-top: var(--space-4);
  }
  fieldset {
    min-width: 0;
    margin: var(--space-3) 0 0;
    padding: var(--space-2) var(--space-3) var(--space-3);
    border: 1px solid var(--border);
    border-radius: var(--radius-sm);
  }
  legend {
    padding: 0 var(--space-1);
    color: var(--text-body);
    font-weight: 500;
  }
  .short {
    width: 8rem;
  }
</style>
