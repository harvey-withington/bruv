<script lang="ts">
  import { Download, Pencil, Plus, Trash2, Upload } from 'lucide-svelte'
  import type { CardTemplate, CardTypeInfo, RepoInfo } from '../lib/api/contract.gen'
  import { askConfirm } from '../lib/confirm.svelte'
  import { downloadText } from '../lib/download'
  import { t } from '../lib/i18n'
  import { showToast } from '../lib/toast.svelte'
  import type { VaultStore } from '../lib/vault.svelte'
  import CardTypeEditor from './CardTypeEditor.svelte'
  import Dialog from './Dialog.svelte'
  import ImportTypesDialog from './ImportTypesDialog.svelte'
  import TemplateEditor from './TemplateEditor.svelte'

  // The vault's card types and the templates behind them, as 1.0's Card
  // Types dialog: your own types, the built-in ones (whose look and
  // template can be changed) and the templates. Export and import, in the
  // header, carry types between vaults.
  interface Props {
    vault: VaultStore
    /** The other vaults card types can be brought in from. */
    otherVaults: RepoInfo[]
    onclose: () => void
  }
  let { vault, otherVaults, onclose }: Props = $props()

  const NEW = Symbol('new')
  let editingType = $state<CardTypeInfo | typeof NEW | null>(null)
  let editingTemplate = $state<CardTemplate | typeof NEW | null>(null)
  let importing = $state(false)

  const own = $derived(vault.cardTypes.filter((type) => !type.builtin))
  const builtin = $derived(vault.cardTypes.filter((type) => type.builtin))

  async function removeType(type: CardTypeInfo): Promise<void> {
    const sure = await askConfirm({ title: t('types.delete_type_title', { name: type.label }), confirmLabel: t('common.delete') })
    if (sure) await vault.changeCatalog('error.delete', (api) => api.deleteCardType(type.id).then(() => true))
  }

  async function removeTemplate(template: CardTemplate): Promise<void> {
    const sure = await askConfirm({ title: t('types.delete_template_title', { name: template.name }), confirmLabel: t('common.delete') })
    if (sure) await vault.changeCatalog('error.delete', (api) => api.deleteCardTemplate(template.id).then(() => true))
  }

  async function exportTypes(): Promise<void> {
    const doc = await vault.attempt('types.export_error', (api) => api.exportCardTypes())
    if (!doc) return
    downloadText('bruv-card-types.json', JSON.stringify(doc, null, 2))
    showToast(t('types.export_done'), 'success')
  }
</script>

{#snippet typeRow(type: CardTypeInfo)}
  <li class="type-row">
    <span class="type-swatch" style:background={type.color}></span>
    <div class="type-info">
      <span class="type-label">{type.label}</span>
      {#if type.description}<span class="type-desc">{type.description}</span>{/if}
    </div>
    <div class="type-actions">
      <button class="row-btn" title={t('types.edit')} aria-label={t('types.edit_named', { name: type.label })} onclick={() => (editingType = type)}><Pencil size={13} /></button>
      {#if !type.builtin}
        <button class="row-btn danger" title={t('common.delete')} aria-label={t('types.delete_named', { name: type.label })} onclick={() => void removeType(type)}><Trash2 size={13} /></button>
      {/if}
    </div>
    {#if type.builtin}<span class="builtin-badge">{t('types.builtin_badge')}</span>{/if}
  </li>
{/snippet}

<Dialog title={t('types.title')} size="small" {onclose}>
  {#snippet heading()}
    <h2>{t('types.title')}</h2>
    <div class="header-actions">
      <button class="row-btn" title={t('types.export_hint')} aria-label={t('types.export_hint')} onclick={() => void exportTypes()}><Download size={14} /></button>
      <button class="row-btn" title={t('types.import_hint')} aria-label={t('types.import_hint')} onclick={() => (importing = true)}><Upload size={14} /></button>
    </div>
  {/snippet}
  <div class="sections">
    <section class="section" aria-labelledby="types-own">
      <div class="section-header">
        <h3 class="section-title" id="types-own">{t('types.own')}</h3>
        <button class="add-btn" onclick={() => (editingType = NEW)}><Plus size={13} /> {t('types.add')}</button>
      </div>
      {#if own.length === 0}
        <p class="empty-hint">{t('types.own_empty')}</p>
      {:else}
        <ul class="type-list">
          {#each own as type (type.id)}{@render typeRow(type)}{/each}
        </ul>
      {/if}
    </section>

    <section class="section" aria-labelledby="types-builtin">
      <div class="section-header"><h3 class="section-title" id="types-builtin">{t('types.builtin')}</h3></div>
      <ul class="type-list">
        {#each builtin as type (type.id)}{@render typeRow(type)}{/each}
      </ul>
    </section>

    <section class="section" aria-labelledby="types-templates">
      <div class="section-header">
        <h3 class="section-title" id="types-templates">{t('types.templates')}</h3>
        <button class="add-btn" onclick={() => (editingTemplate = NEW)}><Plus size={13} /> {t('types.new_template')}</button>
      </div>
      {#if vault.cardTemplates.length === 0}
        <p class="empty-hint">{t('types.templates_empty')}</p>
      {:else}
        <ul class="type-list">
          {#each vault.cardTemplates as template (template.id)}
            <li class="type-row">
              <div class="type-info"><span class="type-label">{template.name}</span></div>
              <div class="type-actions">
                <button class="row-btn" title={t('types.edit')} aria-label={t('types.edit_named', { name: template.name })} onclick={() => (editingTemplate = template)}><Pencil size={13} /></button>
                <button class="row-btn danger" title={t('common.delete')} aria-label={t('types.delete_named', { name: template.name })} onclick={() => void removeTemplate(template)}><Trash2 size={13} /></button>
              </div>
            </li>
          {/each}
        </ul>
      {/if}
    </section>
  </div>
</Dialog>

{#if editingType}
  <CardTypeEditor {vault} type={editingType === NEW ? null : editingType} onclose={() => (editingType = null)} />
{/if}
{#if editingTemplate}
  <TemplateEditor {vault} template={editingTemplate === NEW ? null : editingTemplate} onclose={() => (editingTemplate = null)} />
{/if}
{#if importing}
  <ImportTypesDialog {vault} {otherVaults} onclose={() => (importing = false)} />
{/if}

<style>
  /* 1.0's CardTypesTab. Its rows and buttons named a --radius it never
     defined, so their corners are square here too. */
  h2 {
    flex: 1;
    margin: 0;
    color: var(--text-primary);
    font-size: 1.1rem;
    font-weight: 600;
  }
  .header-actions { display: flex; align-items: center; gap: 4px; }
  .sections { display: flex; flex-direction: column; gap: 24px; padding-top: 0.25rem; }

  .section { display: flex; flex-direction: column; gap: 10px; }
  .section-header { display: flex; align-items: center; justify-content: space-between; }
  .section-title { margin: 0; font-size: 13px; font-weight: 600; }

  .add-btn {
    display: flex;
    align-items: center;
    gap: 5px;
    padding: 5px 10px;
    background: none;
    border: 1px solid var(--border);
    color: var(--text-muted);
    font-size: 12px;
    cursor: pointer;
  }
  .add-btn:hover { color: var(--text-primary); border-color: var(--text-muted); }

  .empty-hint { margin: 0; padding: 8px 0; color: var(--text-muted); font-size: 12px; }

  .type-list { display: flex; flex-direction: column; gap: 4px; margin: 0; padding: 0; list-style: none; }
  .type-row {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 8px 10px;
    border: 1px solid var(--border);
  }
  .type-swatch { flex-shrink: 0; width: 12px; height: 12px; border-radius: 50%; }
  .type-info { display: flex; flex: 1; flex-direction: column; gap: 2px; min-width: 0; }
  .type-label { font-size: 13px; font-weight: 500; }
  .type-desc { overflow: hidden; color: var(--text-muted); font-size: 11px; text-overflow: ellipsis; white-space: nowrap; }

  .type-actions { display: flex; gap: 4px; }
  .row-btn {
    display: inline-flex;
    padding: 3px;
    background: none;
    border: none;
    border-radius: 4px;
    color: var(--text-muted);
    line-height: 1;
    cursor: pointer;
  }
  .row-btn:hover { color: var(--text-primary); background: var(--bg-hover); }
  .row-btn.danger:hover { color: var(--danger); }

  .builtin-badge {
    flex-shrink: 0;
    padding: 1px 6px;
    background: var(--bg-elevated);
    border: 1px solid var(--border);
    border-radius: 4px;
    color: var(--text-muted);
    font-size: 10px;
    font-weight: 600;
    letter-spacing: 0.05em;
    text-transform: uppercase;
  }
</style>
