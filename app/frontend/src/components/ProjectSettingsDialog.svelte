<script lang="ts">
  import type { CategoryEdit, NodeEdit } from '../lib/api/contract.gen'
  import { dropZone } from '../lib/dnd.svelte'
  import { t } from '../lib/i18n'
  import { DROP_END } from '../lib/reorder'
  import { showToast } from '../lib/toast.svelte'
  import { editNode } from '../lib/treeOps'
  import type { VaultStore } from '../lib/vault.svelte'
  import Dialog from './Dialog.svelte'
  import DraftField from './DraftField.svelte'
  import DropLine from './DropLine.svelte'
  import IconPicker from './IconPicker.svelte'
  import ProjectExportButton from './ProjectExportButton.svelte'
  import ProjectSettingsCategory from './ProjectSettingsCategory.svelte'

  // 1.0's project settings: the project's name and description, its
  // categories as an accordion (name, description, icon, the card types
  // each takes; dragged to reorder), and Export. Every field saves itself
  // as it is left; there is no Save.
  interface Props {
    vault: VaultStore
    onclose: () => void
  }
  let { vault, onclose }: Props = $props()

  const ZONE = 'project-settings-categories'

  /** The category opened in the accordion. */
  let expandedId = $state<string | null>(null)
  /** The category whose icon is being chosen. */
  let picking = $state<{ id: string; icon: string } | null>(null)

  async function editProject(id: string, edit: NodeEdit): Promise<void> {
    const saved = await editNode(vault, 'project', id, edit)
    if (saved !== undefined) showToast(t('project_settings.saved'), 'success')
  }

  // A project always has a name: emptying the field leaves it as it was.
  function rename(id: string, name: string): void {
    if (name) void editProject(id, { name })
  }

  const editCategory = (id: string, edit: CategoryEdit) => void vault.attempt(edit.name === undefined ? 'error.save' : 'error.rename', (api) => api.updateCategory(id, edit))

  // Ctrl+Enter, after the field has saved, closes as 1.0's did.
  const onenter = (event: KeyboardEvent): boolean | void => (event.ctrlKey || event.metaKey ? onclose() : false)
</script>

<Dialog title={t('project_settings.title')} size="small" {onclose} {onenter}>
  {#if vault.view}
    {@const view = vault.view}
    <div class="sections">
      <section class="section">
        <h3 class="section-label">{t('project_settings.info')}</h3>
        <label class="labelled">
          <span class="field-label">{t('project_settings.name')}</span>
          <DraftField value={view.project.name} label={t('project_settings.name')} oncommit={(name) => rename(view.project.id, name)} />
        </label>
        <label class="labelled">
          <span class="field-label">{t('project_settings.description')}</span>
          <DraftField value={view.project.description ?? ''} label={t('project_settings.description')} placeholder={t('project_settings.description_placeholder')} multiline oncommit={(description) => void editProject(view.project.id, { description })} />
        </label>
      </section>

      <section class="section">
        <h3 class="section-label">{t('project_settings.categories')} <span class="section-count">{view.categories.length}</span></h3>
        <div class="cat-list" use:dropZone={{ id: ZONE, accepts: (item) => item.kind === 'category', ondrop: (item, before) => void vault.placeCategory(item.id, before) }}>
          {#each view.categories as category (category.id)}
            <DropLine zone={ZONE} before={category.id} />
            <ProjectSettingsCategory
              {category}
              cardTypes={vault.cardTypes}
              zone={ZONE}
              expanded={expandedId === category.id}
              ontoggle={() => (expandedId = expandedId === category.id ? null : category.id)}
              onedit={(edit) => editCategory(category.id, edit)}
              onicon={() => (picking = { id: category.id, icon: category.icon ?? '' })}
            />
          {/each}
          <DropLine zone={ZONE} before={DROP_END} />
        </div>
      </section>

      <section class="section">
        <h3 class="section-label">{t('project_settings.export_section')}</h3>
        <p class="field-hint">{t('export.hint')}</p>
        <ProjectExportButton {vault} />
      </section>
    </div>
  {:else}
    <p class="loading">{t('common.loading')}</p>
  {/if}
</Dialog>

{#if picking}
  {@const target = picking}
  <IconPicker value={target.icon} onapply={(icon) => editCategory(target.id, { icon })} onclose={() => (picking = null)} />
{/if}

<style>
  /* 1.0's ProjectSettingsDialog. */
  .sections {
    display: flex;
    flex-direction: column;
    gap: 1.25rem;
  }
  .section,
  .cat-list {
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
  }
  .section-label {
    display: flex;
    align-items: center;
    gap: 0.35rem;
    margin: 0;
    color: var(--text-secondary);
    font-size: 0.7rem;
    font-weight: 600;
    letter-spacing: 0.05em;
    text-transform: uppercase;
  }
  .section-count {
    padding: 0 0.3rem;
    background: var(--bg-elevated);
    border: 1px solid var(--border-muted);
    border-radius: 3px;
    color: var(--text-muted);
    font-size: 0.6rem;
  }
  .labelled {
    display: flex;
    flex-direction: column;
    gap: 0.2rem;
  }
  .field-label {
    color: var(--text-secondary);
    font-size: 0.75rem;
    font-weight: 500;
  }
  .field-hint {
    margin: 0;
    color: var(--text-muted);
    font-size: 0.7rem;
  }
  .labelled :global(.field) {
    padding: 0.4rem 0.5rem;
    background: var(--bg-surface);
    border: 1px solid var(--border);
    border-radius: 5px;
    color: var(--text-primary);
    font-family: inherit;
    font-size: 0.85rem;
    outline: none;
    resize: vertical;
  }
  .labelled :global(.field:focus) {
    border-color: var(--accent);
  }
  .loading {
    margin: 0;
    padding: 2rem;
    color: var(--text-muted);
    text-align: center;
  }
</style>
