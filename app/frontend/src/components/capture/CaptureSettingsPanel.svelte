<script lang="ts">
  import type { CaptureTriggers } from '../../lib/api/contract.gen'
  import { ASK_MODES, IMAGE_MODES, VIDEO_MODES } from '../../lib/capture/options'
  import { t } from '../../lib/i18n'
  import type { SettingsForm } from '../../lib/settingsForm.svelte'
  import { captureAskSummary, captureSummary } from '../../lib/settingsSummary'
  import SettingsFold from '../SettingsFold.svelte'
  import { allVisible, CAPTURE_KEYS, type FieldVisible } from '../../lib/settingsSearch'

  // Settings, Capture, as 1.0's: what a capture keeps when nobody is
  // asked, and the user's own definition of "worth asking about". These
  // belong to the open vault, so every device that captures into it
  // agrees. They are the form's `capture` section, saved with the dialog.
  // The budget and the conditions stay on show while they don't apply,
  // disabled, saying what turns them on.
  interface Props {
    form: SettingsForm
    /** The dialog's search: the section shows while any of its fields match. */
    visible?: FieldVisible
  }
  let { form, visible = allVisible }: Props = $props()

  const id = $props.id()
  const prefs = $derived(form.capture.draft)
  const fitting = $derived((prefs?.videoMode ?? 'fit') === 'fit')
  const asking = $derived((prefs?.askMode ?? 'triggers') === 'triggers')

  /** A whole number of at least `least`; a blank or lesser field is `least`. */
  function count(raw: string, least: number): number {
    const value = Math.floor(Number(raw))
    return Number.isFinite(value) && value > least ? value : least
  }

  function trigger(change: Partial<CaptureTriggers>): void {
    if (prefs) prefs.triggers = { ...prefs.triggers, ...change }
  }
</script>

{#if CAPTURE_KEYS.some(visible)}
  {#if form.capture.state === 'absent'}
    <p class="intro">{t('capture.settings.no_vault')}</p>
  {:else if prefs}
    <p class="intro">{t('capture.settings.intro')}</p>

    <SettingsFold id="capture_defaults" title={t('capture.settings.section_defaults')} summary={captureSummary(prefs)}>
      <label class="field-row">
        <span class="field-label">{t('capture.settings.video_mode')}</span>
        <span class="field-value">
          <select value={prefs.videoMode ?? 'fit'} onchange={(event) => (prefs.videoMode = event.currentTarget.value)}>
            {#each VIDEO_MODES as mode (mode)}
              <option value={mode}>{t(`capture.settings.video.${mode}`)}</option>
            {/each}
          </select>
        </span>
      </label>

      <div class="field-row">
        <label class="field-label" for="{id}-budget">{t('capture.settings.budget')}</label>
        <span class="field-value">
          <input id="{id}-budget" type="number" min="1" max="10000" class="field-input-short" disabled={!fitting} value={prefs.videoBudgetMB ?? 50} onchange={(event) => (prefs.videoBudgetMB = count(event.currentTarget.value, 1))} />
          <span class="field-hint">{t(fitting ? 'capture.settings.budget_hint' : 'capture.settings.budget_off')}</span>
        </span>
      </div>

      <label class="field-row">
        <span class="field-label">{t('capture.settings.image_mode')}</span>
        <span class="field-value">
          <select value={prefs.imageMode ?? 'all'} onchange={(event) => (prefs.imageMode = event.currentTarget.value)}>
            {#each IMAGE_MODES as mode (mode)}
              <option value={mode}>{t(`capture.settings.images.${mode}`)}</option>
            {/each}
          </select>
        </span>
      </label>
    </SettingsFold>

    <SettingsFold id="capture_ask" title={t('capture.settings.section_ask')} summary={captureAskSummary(prefs)}>
      <label class="field-row">
        <span class="field-label">{t('capture.settings.ask_mode')}</span>
        <span class="field-value">
          <select value={prefs.askMode ?? 'triggers'} onchange={(event) => (prefs.askMode = event.currentTarget.value)}>
            {#each ASK_MODES as mode (mode)}
              <option value={mode}>{t(`capture.settings.ask.${mode}`)}</option>
            {/each}
          </select>
        </span>
      </label>

      <p class="intro triggers-hint">{t(asking ? 'capture.settings.triggers_hint' : 'capture.settings.triggers_off')}</p>

      <div class="field-row">
        <label class="field-label" for="{id}-video-over">{t('capture.settings.trigger_video_size')}</label>
        <span class="field-value">
          <input id="{id}-video-over" type="number" min="0" max="10000" class="field-input-short" disabled={!asking} value={prefs.triggers.videoOverMB ?? 0} onchange={(event) => trigger({ videoOverMB: count(event.currentTarget.value, 0) })} />
          <span class="field-hint">{t('capture.settings.trigger_video_size_hint')}</span>
        </span>
      </div>

      <div class="field-row">
        <label class="field-label" for="{id}-gallery-over">{t('capture.settings.trigger_gallery_size')}</label>
        <span class="field-value">
          <input id="{id}-gallery-over" type="number" min="0" max="1000" class="field-input-short" disabled={!asking} value={prefs.triggers.galleryOverCount ?? 0} onchange={(event) => trigger({ galleryOverCount: count(event.currentTarget.value, 0) })} />
          <span class="field-hint">{t('capture.settings.trigger_gallery_size_hint')}</span>
        </span>
      </div>

      <label class="settings-field toggle-field">
        <span class="field-label">{t('capture.settings.trigger_unsupported')}</span>
        <input type="checkbox" disabled={!asking} checked={prefs.triggers.unsupportedUrl === true} onchange={(event) => trigger({ unsupportedUrl: event.currentTarget.checked })} />
      </label>

      <label class="settings-field toggle-field">
        <span class="field-label">{t('capture.settings.trigger_blocked')}</span>
        <input type="checkbox" disabled={!asking} checked={prefs.triggers.blocked === true} onchange={(event) => trigger({ blocked: event.currentTarget.checked })} />
      </label>
    </SettingsFold>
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
