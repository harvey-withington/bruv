<script lang="ts">
  import { untrack } from 'svelte'
  import type { CardTypeInfo } from '../lib/api/contract.gen'
  import { submitOnEnter } from '../lib/forms'
  import { t } from '../lib/i18n'
  import { DEFAULT_TYPE_COLOR, TYPE_COLORS } from '../lib/swatches'
  import type { VaultStore } from '../lib/vault.svelte'
  import ColorSwatches from './ColorSwatches.svelte'
  import Dialog from './Dialog.svelte'
  import Icon from './Icon.svelte'
  import IconPicker from './IconPicker.svelte'
  import TypeBadge from './TypeBadge.svelte'

  // One card type, new or existing. Of a built-in type only the colour,
  // the icon and the template can change. Nothing is saved until Save.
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
  let choosingIcon = $state(false)
  let busy = $state(false)
  const id = $props.id()

  const ready = $derived(label.trim() !== '' && !busy)
  const preview = $derived<CardTypeInfo>({ id: type?.id ?? '', label: label.trim() || t('types.new_type'), color, icon, description, builtin })

  async function save(): Promise<void> {
    if (!ready) return
    busy = true
    const look = { color, icon, template_id: templateId }
    const draft = builtin ? look : { ...look, label: label.trim(), description: description.trim(), ai_hint: aiHint.trim() }
    const saved = await vault.changeCatalog('error.save', (api) => (type ? api.updateCardType(type.id, draft) : api.createCardType({ ...draft, label: label.trim() })))
    busy = false
    if (saved) onclose()
  }
</script>

<Dialog title={t(type ? 'types.edit_type' : 'types.new_type')} size="small" {onclose} onenter={submitOnEnter(() => void save())}>
  <form class="form" onsubmit={(event) => event.preventDefault()}>
    <div class="preview"><TypeBadge id={preview.id} type={preview} /></div>

    <label class="form-label" for="{id}-label">{t('types.label')}</label>
    <input id="{id}-label" class="field" type="text" autocomplete="off" disabled={builtin} data-autofocus bind:value={label} />
    {#if builtin}<p class="form-hint">{t('types.builtin_hint')}</p>{/if}

    <span class="form-label">{t('types.color')}</span>
    <ColorSwatches colors={TYPE_COLORS} value={color} label={t('types.color')} onpick={(picked) => (color = picked)} />

    <span class="form-label">{t('types.icon')}</span>
    <div><button type="button" class="btn" onclick={() => (choosingIcon = true)}>{#if icon}<Icon value={icon} size={14} />{/if}{t(icon ? 'types.icon_change' : 'types.icon_choose')}</button></div>

    <label class="form-label" for="{id}-template">{t('types.template')}</label>
    <select id="{id}-template" class="field" bind:value={templateId}>
      <option value="">{t(builtin ? 'types.template_builtin' : 'types.template_none')}</option>
      {#each vault.cardTemplates as template (template.id)}
        <option value={template.id}>{template.name}</option>
      {/each}
    </select>
    <p class="form-hint">{t('types.template_hint')}</p>

    {#if !builtin}
      <label class="form-label" for="{id}-description">{t('types.description')}</label>
      <input id="{id}-description" class="field" type="text" autocomplete="off" bind:value={description} />

      <label class="form-label" for="{id}-hint">{t('types.ai_hint')}</label>
      <textarea id="{id}-hint" class="field" rows="2" bind:value={aiHint}></textarea>
      <p class="form-hint">{t('types.ai_hint_hint')}</p>
    {/if}
  </form>
  {#snippet footer()}
    <button class="btn" onclick={onclose}>{t('common.cancel')}</button>
    <button class="btn primary" disabled={!ready} onclick={() => void save()}>{t('common.save')}</button>
  {/snippet}
</Dialog>

{#if choosingIcon}
  <IconPicker value={icon} onapply={(picked) => (icon = picked)} onclose={() => (choosingIcon = false)} />
{/if}

<style>
  .preview {
    display: flex;
    justify-content: center;
    padding: var(--space-2);
    background: var(--bg-subtle);
    border-radius: var(--radius-sm);
  }
</style>
