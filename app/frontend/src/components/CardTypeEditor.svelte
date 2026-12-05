<script lang="ts">
  import { ChevronDown, Pencil } from 'lucide-svelte'
  import { untrack } from 'svelte'
  import type { CardTemplate, CardTypeInfo } from '../lib/api/contract.gen'
  import { submitOnEnter } from '../lib/forms'
  import { t } from '../lib/i18n'
  import { DEFAULT_TYPE_COLOR } from '../lib/swatches'
  import { showToast } from '../lib/toast.svelte'
  import type { VaultStore } from '../lib/vault.svelte'
  import CardTypeLook from './CardTypeLook.svelte'
  import Dialog from './Dialog.svelte'
  import Popover from './Popover.svelte'
  import TemplateEditor from './TemplateEditor.svelte'

  // One card type, new or existing, as 1.0's editor: label, colour, icon,
  // description, AI hint and template. Of a built-in type only the colour,
  // the icon and the template can change. Nothing is saved until Save; a
  // template made or changed from here is saved by its own editor.
  interface Props {
    vault: VaultStore
    /** The type to change; null makes a new one. */
    type: CardTypeInfo | null
    onclose: () => void
  }
  let { vault, type, onclose }: Props = $props()

  const builtin = untrack(() => type?.builtin ?? false)
  let label = $state(untrack(() => type?.label ?? ''))
  let color = $state(untrack(() => type?.color || DEFAULT_TYPE_COLOR))
  let icon = $state(untrack(() => type?.icon ?? ''))
  let description = $state(untrack(() => type?.description ?? ''))
  let aiHint = $state(untrack(() => type?.ai_hint ?? ''))
  let templateId = $state(untrack(() => type?.template_id ?? ''))
  let busy = $state(false)
  let picking = $state(false)
  let pickerButton = $state<HTMLButtonElement | null>(null)
  /** The template open in its editor: null makes a new one. */
  let editingTemplate = $state<CardTemplate | null | undefined>(undefined)
  let templatesBefore: ReadonlySet<string> = new Set()
  const id = $props.id()

  const slug = $derived(label.trim().toLowerCase().replace(/[^a-z0-9]+/g, '-').replace(/^-|-$/g, ''))
  const selected = $derived(vault.cardTemplates.find((template) => template.id === templateId))

  function openTemplate(template: CardTemplate | null): void {
    picking = false
    templatesBefore = new Set(vault.cardTemplates.map((each) => each.id))
    editingTemplate = template
  }

  // A template made from here is the one the type then uses.
  function closeTemplate(): void {
    const made = vault.cardTemplates.find((template) => !templatesBefore.has(template.id))
    if (editingTemplate === null && made) templateId = made.id
    editingTemplate = undefined
  }

  function choose(templateChoice: string): void {
    templateId = templateChoice
    picking = false
  }

  async function save(): Promise<void> {
    if (busy) return
    if (!label.trim()) {
      showToast(t('types.label_required'), 'error')
      return
    }
    busy = true
    const look = { color, icon, template_id: templateId }
    const draft = builtin ? look : { ...look, label: label.trim(), description: description.trim(), ai_hint: aiHint.trim() }
    const saved = await vault.changeCatalog('error.save', (api) => (type ? api.updateCardType(type.id, draft) : api.createCardType({ ...draft, label: label.trim() })))
    busy = false
    if (saved) onclose()
  }
</script>

<Dialog title={t(type ? 'types.edit_type' : 'types.new_type')} size="small" {onclose} onenter={submitOnEnter(() => void save())}>
  <form class="editor" onsubmit={(event) => event.preventDefault()}>
    {#if !builtin}
      <div class="field-row">
        <label class="field-label" for="{id}-label">{t('types.label')}</label>
        <input id="{id}-label" class="field-input" type="text" autocomplete="off" placeholder={t('types.label_placeholder')} data-autofocus bind:value={label} />
        {#if !type && slug}
          <span class="slug-preview">{t('types.id_preview')}: <code>{slug}</code></span>
        {/if}
      </div>
    {/if}

    <CardTypeLook bind:color bind:icon preview={label || t('types.label_placeholder')} />

    {#if !builtin}
      <div class="field-row">
        <label class="field-label" for="{id}-description">{t('types.description')}</label>
        <textarea id="{id}-description" class="field-input textarea" rows="2" placeholder={t('types.description_placeholder')} bind:value={description}></textarea>
      </div>

      <div class="field-row">
        <label class="field-label" for="{id}-hint">{t('types.ai_hint')}</label>
        <textarea id="{id}-hint" class="field-input textarea" rows="2" placeholder={t('types.ai_hint_placeholder')} bind:value={aiHint}></textarea>
      </div>
    {/if}

    <div class="field-row">
      <span class="field-label" id="{id}-template">{t('types.template')}</span>
      <div class="template-row">
        <button type="button" class="template-picker-btn" aria-labelledby="{id}-template" aria-haspopup="listbox" aria-expanded={picking} bind:this={pickerButton} onclick={() => (picking = !picking)}>
          <span class="template-picker-label">{selected?.name || t('types.template_none')}</span>
          <ChevronDown size={14} />
        </button>
        {#if selected}
          <button type="button" class="template-action-btn" title={t('types.template_edit')} aria-label={t('types.template_edit')} onclick={() => openTemplate(selected)}><Pencil size={14} /></button>
        {/if}
      </div>
      <button type="button" class="link-btn" onclick={() => openTemplate(null)}>{t('types.template_new')}</button>
    </div>
  </form>
  {#snippet footer()}
    <button class="btn-secondary" onclick={onclose}>{t('common.cancel')}</button>
    <button class="btn-primary" disabled={busy} onclick={() => void save()}>{t(busy ? 'common.saving' : 'common.save')}</button>
  {/snippet}
</Dialog>

{#if picking}
  <Popover anchor={pickerButton} label={t('types.template')} role="listbox" matchWidth onclose={() => (picking = false)}>
    <button class="template-dropdown-option" class:active={!templateId} role="option" aria-selected={!templateId} onclick={() => choose('')}>{t('types.template_none')}</button>
    {#each vault.cardTemplates as template (template.id)}
      <button class="template-dropdown-option" class:active={templateId === template.id} role="option" aria-selected={templateId === template.id} onclick={() => choose(template.id)}>{template.name}</button>
    {/each}
  </Popover>
{/if}

{#if editingTemplate !== undefined}
  <TemplateEditor {vault} template={editingTemplate} onclose={closeTemplate} />
{/if}

<style>
  /* 1.0's CardTypeEditor. */
  .editor { display: flex; flex-direction: column; gap: 0.85rem; padding-top: 0.25rem; }
  .field-row { display: flex; flex-direction: column; gap: 0.35rem; }
  .field-label { font-size: 0.85rem; font-weight: 500; color: var(--text-muted); }
  .field-input {
    width: 100%;
    padding: 0.45rem 0.6rem;
    background: var(--bg-elevated);
    border: 1px solid var(--border);
    border-radius: 6px;
    color: var(--text-primary);
    font-family: inherit;
    font-size: 0.85rem;
    outline: none;
  }
  .field-input:focus { border-color: var(--accent); }
  .field-input.textarea { resize: vertical; min-height: 56px; }

  .slug-preview { font-size: 0.7rem; color: var(--text-muted); }
  .slug-preview code { color: var(--text-primary); padding: 1px 4px; border-radius: 3px; }

  .template-row { display: flex; gap: 6px; align-items: center; }
  .template-picker-btn {
    display: flex;
    flex: 1;
    min-width: 0;
    align-items: center;
    justify-content: space-between;
    gap: 0.5rem;
    padding: 0.45rem 0.6rem;
    background: var(--bg-elevated);
    border: 1px solid var(--border);
    border-radius: 6px;
    color: var(--text-primary);
    font-size: 0.85rem;
    text-align: left;
    cursor: pointer;
  }
  .template-picker-btn:hover { border-color: var(--accent); }
  .template-picker-label { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }

  .template-dropdown-option {
    display: block;
    width: 100%;
    padding: 0.4rem 0.6rem;
    background: none;
    border: none;
    border-radius: 5px;
    color: var(--text-primary);
    font-size: 0.85rem;
    text-align: left;
    cursor: pointer;
  }
  .template-dropdown-option:hover,
  .template-dropdown-option.active { background: var(--bg-surface); }

  .template-action-btn {
    flex-shrink: 0;
    padding: 6px 8px;
    background: none;
    border: 1px solid var(--border);
    border-radius: 6px;
    color: var(--text-muted);
    line-height: 1;
    cursor: pointer;
  }
  .template-action-btn:hover { color: var(--text-primary); background: var(--bg-hover); }

  .link-btn {
    align-self: flex-start;
    padding: 0;
    background: none;
    border: none;
    color: var(--accent);
    font-size: 0.8rem;
    text-align: left;
    cursor: pointer;
  }
  .link-btn:hover { text-decoration: underline; }

  .btn-primary,
  .btn-secondary {
    padding: 0.5rem 1rem;
    border-radius: 6px;
    font-size: 0.85rem;
    cursor: pointer;
  }
  .btn-primary {
    background: var(--accent);
    border: none;
    color: var(--on-color);
    font-weight: 500;
  }
  .btn-primary:hover { opacity: 0.9; }
  .btn-primary:disabled { opacity: 0.5; cursor: not-allowed; }
  .btn-secondary {
    background: none;
    border: 1px solid var(--border);
    color: var(--text-primary);
  }
  .btn-secondary:hover { background: var(--bg-hover); }
</style>
