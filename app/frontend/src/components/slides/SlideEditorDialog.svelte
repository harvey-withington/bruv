<script lang="ts">
  import { untrack } from 'svelte'
  import { submitOnEnter } from '../../lib/forms'
  import { t } from '../../lib/i18n'
  import { SLIDE_CONTENT_TYPES } from '../../lib/slides/contentTypes'
  import type { DeckSlide, DeckTheme } from '../../lib/slides/deck'
  import { SlideDraft, attachmentChoices, bindableBlocks, mediaName } from '../../lib/slides/draft.svelte'
  import { fieldValue } from '../../lib/slides/resolve'
  import { AUTO_TEMPLATE, resolveTemplate, templatesFor } from '../../lib/slides/templates'
  import type { VaultStore } from '../../lib/vault.svelte'
  import Dialog from '../Dialog.svelte'
  import LinkedCardField from './LinkedCardField.svelte'
  import SlideFieldEditor from './SlideFieldEditor.svelte'
  import SlideRenderer from './SlideRenderer.svelte'

  // One slide, edited as a draft beside a preview of it: what kind of
  // slide it is, the card it shows (if any), each field written here or
  // bound to one of that card's blocks, and how it looks. Nothing is
  // saved until Save.
  interface Props {
    vault: VaultStore
    /** The card the deck is on. */
    cardId: string
    slide: DeckSlide
    theme?: DeckTheme
    onsave: (slide: DeckSlide) => void
    onclose: () => void
  }
  let { vault, cardId, slide, theme, onsave, onclose }: Props = $props()

  const id = $props.id()
  const draft = new SlideDraft(untrack(() => $state.snapshot(slide) as DeckSlide))
  const stage = $derived(vault.stage)
  const host = $derived(stage.card(cardId))
  const linked = $derived(draft.cardId ? stage.card(draft.cardId) : undefined)
  const prefs = $derived(stage.prefs())
  let overflowing = $state(false)

  // Auto goes by the slide's address, bound or written here; the picker says which template that comes to.
  const url = $derived(fieldValue(draft.slide, 'url', linked).trim())
  const autoName = $derived(t(`slide.template.${resolveTemplate(AUTO_TEMPLATE, draft.contentTypeId, url || undefined, prefs).id}`))
  const templates = $derived(templatesFor(draft.contentTypeId))
  const chosen = $derived(draft.templateId === AUTO_TEMPLATE ? AUTO_TEMPLATE : resolveTemplate(draft.templateId, draft.contentTypeId).id)

  const save = () => onsave(draft.stored)
</script>

<Dialog title={t('slide.editor.title')} size="large" {onclose} onenter={submitOnEnter(save)}>
  <div class="editor">
    <form class="form" onsubmit={(event) => event.preventDefault()}>
      <label class="form-label" for="{id}-type">{t('slide.editor.type')}</label>
      <select id="{id}-type" class="field" value={draft.contentTypeId} onchange={(event) => draft.setContentType(event.currentTarget.value)}>
        {#each SLIDE_CONTENT_TYPES as type (type.id)}
          <option value={type.id}>{t(`slide.type.${type.id}`)}</option>
        {/each}
      </select>

      <LinkedCardField {vault} hostCardId={cardId} cardId={draft.cardId} onlink={(linkedId) => draft.link(linkedId)} onunlink={() => draft.unlink()} />

      {#each draft.fields as field (field.key)}
        <SlideFieldEditor
          {field}
          value={draft.values[field.key] ?? ''}
          linked={draft.cardId !== undefined}
          blocks={bindableBlocks(linked, field.type)}
          binding={draft.bindings[field.key]}
          bound={fieldValue(draft.slide, field.key, linked)}
          choices={attachmentChoices(field.type, host, linked)}
          nameOf={(value) => mediaName(value, host, linked)}
          oninput={(value) => draft.setValue(field.key, value)}
          onbind={(blockId) => draft.bind(field.key, blockId)}
          onunbind={() => draft.unbind(field.key)}
        />
      {/each}

      <label class="form-label" for="{id}-template">{t('slide.editor.template')}</label>
      <select id="{id}-template" class="field" value={chosen} onchange={(event) => (draft.templateId = event.currentTarget.value)}>
        <option value={AUTO_TEMPLATE}>{t('slide.editor.template_auto', { name: autoName })}</option>
        {#each templates as each (each.id)}
          <option value={each.id}>{t(`slide.template.${each.id}`)}</option>
        {/each}
      </select>
      <p class="form-hint">{t(url ? 'slide.editor.template_hint' : 'slide.editor.template_no_url')}</p>

      <label class="form-label" for="{id}-name">{t('slide.editor.name')}</label>
      <input id="{id}-name" class="field" type="text" autocomplete="off" placeholder={linked?.title ?? t('slide.editor.name_placeholder')} bind:value={draft.title} />
      <p class="form-hint">{t(draft.cardId ? 'slide.editor.name_hint_linked' : 'slide.editor.name_hint')}</p>

      <label class="form-label" for="{id}-overflow">{t('slide.editor.overflow')}</label>
      <select id="{id}-overflow" class="field" value={draft.scroll ? 'scroll' : 'fit'} onchange={(event) => (draft.scroll = event.currentTarget.value === 'scroll')}>
        <option value="fit">{t('slide.editor.overflow_fit')}</option>
        <option value="scroll">{t('slide.editor.overflow_scroll')}</option>
      </select>
      <p class="form-hint">{t('slide.editor.overflow_hint')}</p>

      <label class="form-label" for="{id}-duration">{t('slide.editor.duration')}</label>
      <input id="{id}-duration" class="field short" type="number" inputmode="numeric" min="0" bind:value={draft.durationSec} />
      <p class="form-hint">{t('slide.editor.duration_hint')}</p>

      <label class="form-label" for="{id}-notes">{t('slide.editor.notes')}</label>
      <textarea id="{id}-notes" class="field" rows="2" placeholder={t('slide.editor.notes_placeholder')} bind:value={draft.notes}></textarea>
    </form>

    <section class="preview" aria-label={t('slide.editor.preview')}>
      <h3>
        {t('slide.editor.preview')}
        {#if overflowing}<span class="badge">{t(draft.scroll ? 'slide.editor.scrolls' : 'slide.editor.shrunk')}</span>{/if}
      </h3>
      <SlideRenderer slide={draft.slide} card={linked} {theme} {prefs} mediaUrl={(value) => stage.mediaUrl(value)} onoverflow={(over) => (overflowing = over)} />
      <p class="form-hint">{t('slide.editor.preview_hint')}</p>
    </section>
  </div>

  {#snippet footer()}
    <button class="btn" onclick={onclose}>{t('common.cancel')}</button>
    <button class="btn primary" onclick={save}>{t('common.save')}</button>
  {/snippet}
</Dialog>

<style>
  .editor {
    display: grid;
    grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
    gap: var(--space-5);
    align-items: start;
  }
  .preview {
    position: sticky;
    top: 0;
    display: grid;
    gap: var(--space-2);
  }
  h3 {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    margin: 0;
    font-size: var(--text-md);
  }
  .badge {
    padding: 0 var(--space-2);
    background: var(--warning-bg);
    border: 1px solid var(--warning-border);
    border-radius: var(--radius-sm);
    color: var(--warning-text);
    font-size: var(--text-sm);
    font-weight: 400;
  }
  .short {
    width: 8rem;
  }
  @media (max-width: 800px) {
    /* One column, the preview first: what is typed below is seen above. */
    .editor {
      grid-template-columns: minmax(0, 1fr);
    }
    .preview {
      position: static;
      order: -1;
    }
  }
</style>
