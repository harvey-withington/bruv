<script lang="ts">
  import { untrack } from 'svelte'
  import type { CapturePrefs, CaptureTriggers } from '../../lib/api/contract.gen'
  import { ASK_MODES, IMAGE_MODES, VIDEO_MODES } from '../../lib/capture/options'
  import { t } from '../../lib/i18n'
  import { session } from '../../lib/session.svelte'
  import { allVisible, CAPTURE_KEYS, type FieldVisible } from '../../lib/settingsSearch'
  import { errorMessage, showToast } from '../../lib/toast.svelte'
  import LoadError from '../LoadError.svelte'

  // Settings, Capture, as 1.0's: what a capture keeps when nobody is
  // asked, and the user's own definition of "worth asking about". These
  // belong to the open vault, so every device that captures into it
  // agrees. Each change is saved as it is made.
  interface Props {
    /** The dialog's search: the section shows while any of its fields match. */
    visible?: FieldVisible
  }
  let { visible = allVisible }: Props = $props()

  const captures = $derived(session.vault?.captures ?? null)
  const prefs = $derived(captures?.prefs ?? null)
  let saving = $state(false)
  /** Counts failed saves: the fields are drawn afresh, so they show what the vault holds rather than what was typed. */
  let failures = $state(0)

  $effect(() => {
    const store = captures
    untrack(() => void store?.loadPrefs())
  })

  async function save(change: Partial<CapturePrefs>): Promise<void> {
    if (!captures || !prefs) return
    saving = true
    try {
      await captures.savePrefs({ ...prefs, ...change })
    } catch (error) {
      showToast(t('capture.error.save_prefs', { error: errorMessage(error) }), 'error')
      // What is on show goes back to what the vault holds.
      await captures.loadPrefs()
      failures++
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

{#if CAPTURE_KEYS.some(visible)}
  {#if !captures}
    <p class="intro">{t('capture.settings.no_vault')}</p>
  {:else if captures.prefsState === 'error'}
    <LoadError message={t('capture.error.load_prefs', { error: captures.prefsError })} onretry={() => void captures.loadPrefs()} />
  {:else if !prefs}
    <p class="intro">{t('common.loading')}</p>
  {:else}
    {#key failures}
    <p class="intro">{t('capture.settings.intro')}</p>

    <div class="field-section-label">{t('capture.settings.section_defaults')}</div>

    <label class="field-row">
      <span class="field-label">{t('capture.settings.video_mode')}</span>
      <span class="field-value">
        <select value={prefs.videoMode ?? 'fit'} disabled={saving} onchange={(event) => void save({ videoMode: event.currentTarget.value })}>
          {#each VIDEO_MODES as mode (mode)}
            <option value={mode}>{t(`capture.settings.video.${mode}`)}</option>
          {/each}
        </select>
      </span>
    </label>

    {#if (prefs.videoMode ?? 'fit') === 'fit'}
      <label class="field-row">
        <span class="field-label">{t('capture.settings.budget')}</span>
        <span class="field-value">
          <input type="number" min="1" max="10000" class="field-input-short" disabled={saving} value={prefs.videoBudgetMB ?? 50} onchange={(event) => void save({ videoBudgetMB: count(event.currentTarget.value, 1) })} />
          <span class="field-hint">{t('capture.settings.budget_hint')}</span>
        </span>
      </label>
    {/if}

    <label class="field-row">
      <span class="field-label">{t('capture.settings.image_mode')}</span>
      <span class="field-value">
        <select value={prefs.imageMode ?? 'all'} disabled={saving} onchange={(event) => void save({ imageMode: event.currentTarget.value })}>
          {#each IMAGE_MODES as mode (mode)}
            <option value={mode}>{t(`capture.settings.images.${mode}`)}</option>
          {/each}
        </select>
      </span>
    </label>

    <div class="field-section-label">{t('capture.settings.section_ask')}</div>

    <label class="field-row">
      <span class="field-label">{t('capture.settings.ask_mode')}</span>
      <span class="field-value">
        <select value={prefs.askMode ?? 'triggers'} disabled={saving} onchange={(event) => void save({ askMode: event.currentTarget.value })}>
          {#each ASK_MODES as mode (mode)}
            <option value={mode}>{t(`capture.settings.ask.${mode}`)}</option>
          {/each}
        </select>
      </span>
    </label>

    {#if (prefs.askMode ?? 'triggers') === 'triggers'}
      <p class="intro triggers-hint">{t('capture.settings.triggers_hint')}</p>

      <label class="field-row">
        <span class="field-label">{t('capture.settings.trigger_video_size')}</span>
        <span class="field-value">
          <input type="number" min="0" max="10000" class="field-input-short" disabled={saving} value={prefs.triggers.videoOverMB ?? 0} onchange={(event) => void trigger({ videoOverMB: count(event.currentTarget.value, 0) })} />
          <span class="field-hint">{t('capture.settings.trigger_video_size_hint')}</span>
        </span>
      </label>

      <label class="field-row">
        <span class="field-label">{t('capture.settings.trigger_gallery_size')}</span>
        <span class="field-value">
          <input type="number" min="0" max="1000" class="field-input-short" disabled={saving} value={prefs.triggers.galleryOverCount ?? 0} onchange={(event) => void trigger({ galleryOverCount: count(event.currentTarget.value, 0) })} />
          <span class="field-hint">{t('capture.settings.trigger_gallery_size_hint')}</span>
        </span>
      </label>

      <label class="settings-field toggle-field">
        <span class="field-label">{t('capture.settings.trigger_unsupported')}</span>
        <input type="checkbox" disabled={saving} checked={prefs.triggers.unsupportedUrl === true} onchange={(event) => void trigger({ unsupportedUrl: event.currentTarget.checked })} />
      </label>

      <label class="settings-field toggle-field">
        <span class="field-label">{t('capture.settings.trigger_blocked')}</span>
        <input type="checkbox" disabled={saving} checked={prefs.triggers.blocked === true} onchange={(event) => void trigger({ blocked: event.currentTarget.checked })} />
      </label>
    {/if}
    {/key}
  {/if}
{/if}

<style>
  /* Field styles are the dialog's global .settings-form vocabulary
     (app.css); only this section's own pieces live here. */
  .intro {
    font-size: 0.8rem;
    color: var(--text-muted);
    margin: 0;
    line-height: 1.45;
  }
  .triggers-hint {
    margin-top: -0.25rem;
  }
</style>
