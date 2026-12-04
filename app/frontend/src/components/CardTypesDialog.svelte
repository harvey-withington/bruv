<script lang="ts">
  import { Download, Pencil, Plus, Trash2, Upload } from 'lucide-svelte'
  import type { CardTemplate, CardTypeInfo, RepoInfo } from '../lib/api/contract.gen'
  import { askConfirm } from '../lib/confirm.svelte'
  import { downloadText } from '../lib/download'
  import { t } from '../lib/i18n'
  import type { VaultStore } from '../lib/vault.svelte'
  import CardTypeEditor from './CardTypeEditor.svelte'
  import Dialog from './Dialog.svelte'
  import ImportTypesDialog from './ImportTypesDialog.svelte'
  import TemplateEditor from './TemplateEditor.svelte'
  import TypeBadge from './TypeBadge.svelte'

  // The vault's card types and the templates behind them: the vault's own
  // types, the built-in ones (whose look and template can be changed) and
  // the templates. Types travel between vaults by export and import.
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
  const templateName = (id: string | undefined) => vault.cardTemplates.find((template) => template.id === id)?.name
  const usedBy = (template: CardTemplate) => vault.cardTypes.filter((type) => type.template_id === template.id).map((type) => type.label)

  async function removeType(type: CardTypeInfo): Promise<void> {
    const sure = await askConfirm({ title: t('types.delete_type_title', { name: type.label }), message: t('types.delete_type_message'), confirmLabel: t('common.delete') })
    if (sure) await vault.changeCatalog('error.delete', (api) => api.deleteCardType(type.id).then(() => true))
  }

  async function removeTemplate(template: CardTemplate): Promise<void> {
    const sure = await askConfirm({ title: t('types.delete_template_title', { name: template.name }), message: t('types.delete_template_message'), confirmLabel: t('common.delete') })
    if (sure) await vault.changeCatalog('error.delete', (api) => api.deleteCardTemplate(template.id).then(() => true))
  }

  async function exportTypes(): Promise<void> {
    const doc = await vault.attempt('types.export_error', (api) => api.exportCardTypes())
    if (doc) downloadText('bruv-card-types.json', JSON.stringify(doc, null, 2))
  }
</script>

{#snippet typeRow(type: CardTypeInfo)}
  <li>
    <span class="what"><TypeBadge id={type.id} {type} /></span>
    <span class="about">{type.description}</span>
    <span class="uses">{templateName(type.template_id) ?? ''}</span>
    <button class="icon-btn small" title={t('types.edit_type')} aria-label={t('types.edit_named', { name: type.label })} onclick={() => (editingType = type)}><Pencil size={14} /></button>
    {#if !type.builtin}
      <button class="icon-btn small" title={t('common.delete')} aria-label={t('types.delete_named', { name: type.label })} onclick={() => void removeType(type)}><Trash2 size={14} /></button>
    {/if}
  </li>
{/snippet}

<Dialog title={t('types.title')} size="large" {onclose}>
  <section aria-labelledby="types-own">
    <header>
      <h3 id="types-own">{t('types.own')}</h3>
      <button class="btn" onclick={() => (editingType = NEW)}><Plus size={14} />{t('types.new_type')}</button>
    </header>
    {#if own.length === 0}
      <p class="empty-note">{t('types.own_empty')}</p>
    {:else}
      <ul>
        {#each own as type (type.id)}{@render typeRow(type)}{/each}
      </ul>
    {/if}
  </section>

  <section aria-labelledby="types-templates">
    <header>
      <h3 id="types-templates">{t('types.templates')}</h3>
      <button class="btn" onclick={() => (editingTemplate = NEW)}><Plus size={14} />{t('types.new_template')}</button>
    </header>
    {#if vault.cardTemplates.length === 0}
      <p class="empty-note">{t('types.templates_empty')}</p>
    {:else}
      <ul>
        {#each vault.cardTemplates as template (template.id)}
          <li>
            <span class="what">{template.name}</span>
            <span class="about">{t('types.template_fields', { count: template.blocks.length })}</span>
            <span class="uses">{usedBy(template).join(', ')}</span>
            <button class="icon-btn small" title={t('types.edit_template')} aria-label={t('types.edit_named', { name: template.name })} onclick={() => (editingTemplate = template)}><Pencil size={14} /></button>
            <button class="icon-btn small" title={t('common.delete')} aria-label={t('types.delete_named', { name: template.name })} onclick={() => void removeTemplate(template)}><Trash2 size={14} /></button>
          </li>
        {/each}
      </ul>
    {/if}
  </section>

  <section aria-labelledby="types-builtin">
    <header><h3 id="types-builtin">{t('types.builtin')}</h3></header>
    <ul>
      {#each builtin as type (type.id)}{@render typeRow(type)}{/each}
    </ul>
  </section>

  {#snippet footer()}
    <button class="btn" title={t('types.import_hint')} onclick={() => (importing = true)}><Upload size={14} />{t('types.import')}</button>
    <button class="btn" title={t('types.export_hint')} onclick={() => void exportTypes()}><Download size={14} />{t('types.export')}</button>
    <button class="btn primary" onclick={onclose}>{t('common.done')}</button>
  {/snippet}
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
  section + section {
    margin-top: var(--space-4);
  }
  header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    min-height: var(--hit);
    border-bottom: 1px solid var(--border-muted);
  }
  h3 {
    margin: 0;
    color: var(--text-muted);
    font-size: var(--text-sm);
    font-weight: 600;
    text-transform: uppercase;
  }
  ul {
    margin: 0;
    padding: 0;
    list-style: none;
  }
  li {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    min-height: var(--hit);
    border-bottom: 1px solid var(--border-muted);
  }
  .what {
    flex: 0 0 140px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .about {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    color: var(--text-muted);
    font-size: var(--text-sm);
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .uses {
    color: var(--text-faint);
    font-size: var(--text-sm);
    white-space: nowrap;
  }
  .empty-note {
    padding: var(--space-2) 0;
  }
  @media (max-width: 600px) {
    .what {
      flex-basis: 100px;
    }
    .uses {
      display: none;
    }
  }
</style>
