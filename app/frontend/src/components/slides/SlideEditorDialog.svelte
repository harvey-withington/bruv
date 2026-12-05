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

  // One slide, edited as a draft beside a preview of it, laid out as
  // 1.0's: the kind of slide, the card it shows (if any), each field
  // written here or bound to one of that card's blocks, then how it
  // looks. Nothing is saved until Save.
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

  // Auto goes by the slide's address, bound or written here, and is offered only when there is one; it says which template that comes to.
  const url = $derived(fieldValue(draft.slide, 'url', linked).trim())
  const autoName = $derived(t(`slide.template.${resolveTemplate(AUTO_TEMPLATE, draft.contentTypeId, url || undefined, prefs).id}`))
  const templates = $derived(templatesFor(draft.contentTypeId))
  const chosen = $derived(draft.templateId === AUTO_TEMPLATE ? AUTO_TEMPLATE : resolveTemplate(draft.templateId, draft.contentTypeId).id)

  const save = () => onsave(draft.stored)
</script>

<Dialog title={t('slide.editor.title')} size="large" {onclose} onenter={submitOnEnter(save)}>
  <div class="editor">
    <form class="form" onsubmit={(event) => event.preventDefault()}>
      <div class="slide-field">
        <span class="slide-label" id="{id}-type">{t('slide.editor.type')}</span>
        <div class="seg-picker" role="group" aria-labelledby="{id}-type">
          {#each SLIDE_CONTENT_TYPES as type (type.id)}
            <button type="button" class="seg-btn" aria-pressed={draft.contentTypeId === type.id} onclick={() => draft.setContentType(type.id)}>{t(`slide.type.${type.id}`)}</button>
          {/each}
        </div>
      </div>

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

      {#if templates.length > 1 || url}
        <div class="slide-field">
          <span class="slide-label" id="{id}-template">{t('slide.editor.template')}</span>
          <div class="seg-picker" role="group" aria-labelledby="{id}-template">
            {#if url}
              <button type="button" class="seg-btn" aria-pressed={chosen === AUTO_TEMPLATE} onclick={() => (draft.templateId = AUTO_TEMPLATE)}>{t('slide.editor.template_auto', { name: autoName })}</button>
            {/if}
            {#each templates as each (each.id)}
              <button type="button" class="seg-btn" aria-pressed={chosen === each.id} onclick={() => (draft.templateId = each.id)}>{t(`slide.template.${each.id}`)}</button>
            {/each}
          </div>
        </div>
      {/if}

      <div class="slide-field">
        <label class="slide-label" for="{id}-name">{t('slide.editor.name')}</label>
        <input id="{id}-name" class="slide-input" type="text" autocomplete="off" placeholder={linked?.title || t('slide.editor.name_placeholder')} bind:value={draft.title} />
        <span class="slide-hint">{t(draft.cardId ? 'slide.editor.name_hint_linked' : 'slide.editor.name_hint')}</span>
      </div>

      <div class="slide-field">
        <span class="slide-label" id="{id}-overflow">{t('slide.editor.overflow')}</span>
        <div class="seg-picker" role="group" aria-labelledby="{id}-overflow">
          <button type="button" class="seg-btn" aria-pressed={!draft.scroll} onclick={() => (draft.scroll = false)}>{t('slide.editor.overflow_fit')}</button>
          <button type="button" class="seg-btn" aria-pressed={draft.scroll} onclick={() => (draft.scroll = true)}>{t('slide.editor.overflow_scroll')}</button>
        </div>
        <span class="slide-hint">{t('slide.editor.overflow_hint')}</span>
      </div>

      <div class="slide-field">
        <label class="slide-label" for="{id}-duration">{t('slide.editor.duration')}</label>
        <input id="{id}-duration" class="slide-input" type="number" inputmode="numeric" min="0" placeholder="0" bind:value={draft.durationSec} />
        <span class="slide-hint">{t('slide.editor.duration_hint')}</span>
      </div>

      <div class="slide-field">
        <label class="slide-label" for="{id}-notes">{t('slide.editor.notes')}</label>
        <textarea id="{id}-notes" class="slide-input" rows="2" placeholder={t('slide.editor.notes_placeholder')} bind:value={draft.notes}></textarea>
      </div>
    </form>

    <section class="preview" aria-labelledby="{id}-preview">
      <span class="slide-label" id="{id}-preview">
        {t('slide.editor.preview')}
        {#if overflowing}<span class="badge">{t(draft.scroll ? 'slide.editor.scrolls' : 'slide.editor.shrunk')}</span>{/if}
      </span>
      <div class="preview-frame">
        <SlideRenderer slide={draft.slide} card={linked} {theme} {prefs} mediaUrl={(value) => stage.mediaUrl(value)} onoverflow={(over) => (overflowing = over)} />
      </div>
      <p class="slide-hint">{t('slide.editor.preview_hint')}</p>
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
    grid-template-columns: minmax(0, 1fr) minmax(0, 1.1fr);
    gap: var(--space-6);
    align-items: start;
  }
  .form {
    display: flex;
    flex-direction: column;
    gap: 14px;
  }
  /* 1.0's slide editor fields, shared with the field editors inside it. */
  .editor :global(.slide-field) {
    display: flex;
    flex-direction: column;
    gap: var(--space-1);
  }
  .editor :global(.slide-label) {
    color: var(--text-muted);
    font-size: 11px;
    font-weight: 600;
    letter-spacing: 0.05em;
    text-transform: uppercase;
  }
  .editor :global(.slide-input) {
    width: 100%;
    padding: 6px 10px;
    background: var(--bg-base);
    border: 1px solid var(--border);
    border-radius: var(--radius);
    color: var(--text-primary);
    font-family: inherit;
    font-size: 13px;
  }
  .editor :global(.slide-input:focus) {
    border-color: var(--accent);
    outline: none;
  }
  .editor :global(.slide-hint) {
    margin: 0;
    color: var(--text-muted);
    font-size: 10px;
    font-style: italic;
  }
  /* A pop-down list under a field: blocks to bind, cards to link, attachments to pick. */
  .editor :global(.slide-picker) {
    display: flex;
    flex-direction: column;
    gap: 2px;
    margin: 0;
    padding: var(--space-1);
    background: var(--bg-elevated);
    border: 1px solid var(--border);
    border-radius: var(--radius);
    list-style: none;
  }
  .editor :global(.slide-picker button) {
    width: 100%;
    padding: var(--space-1) 6px;
    background: none;
    border: none;
    border-radius: var(--radius-sm);
    color: var(--text-primary);
    font-size: var(--text-sm);
    text-align: left;
    cursor: pointer;
  }
  .editor :global(.slide-picker button:hover),
  .editor :global(.slide-picker button:focus-visible) {
    background: var(--bg-hover);
  }
  .seg-picker {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-1);
  }
  .seg-btn {
    padding: 5px var(--space-3);
    background: var(--bg-base);
    border: 1px solid var(--border);
    border-radius: var(--radius);
    color: var(--text-muted);
    font-size: var(--text-sm);
    cursor: pointer;
  }
  .seg-btn:hover {
    background: var(--bg-hover);
    color: var(--text-primary);
  }
  .seg-btn[aria-pressed='true'] {
    background: var(--accent);
    border-color: var(--accent);
    color: var(--on-color);
  }
  .preview {
    position: sticky;
    top: 0;
    display: flex;
    flex-direction: column;
    gap: 6px;
  }
  .badge {
    margin-left: 6px;
    padding: 1px 7px;
    background: color-mix(in srgb, var(--accent) 18%, transparent);
    border-radius: 999px;
    color: var(--accent);
    font-size: 10px;
    font-weight: 600;
    vertical-align: 1px;
  }
  .preview-frame {
    overflow: hidden;
    border: 1px solid var(--border);
    border-radius: var(--radius);
  }
  @media (max-width: 780px) {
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
