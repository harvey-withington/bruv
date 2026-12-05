<script lang="ts">
  import { Plus } from 'lucide-svelte'
  import type { ProjectTag } from '../lib/api/contract.gen'
  import { askConfirm } from '../lib/confirm.svelte'
  import { t } from '../lib/i18n'
  import { layer } from '../lib/layers'
  import { hasTag } from '../lib/tags'
  import type { VaultStore } from '../lib/vault.svelte'
  import Dialog from './Dialog.svelte'
  import ProjectTagRow from './ProjectTagRow.svelte'

  // The tags of the project on show: the names its cards are offered,
  // each with a colour and an icon. One field both narrows the list and
  // creates a tag that is not in it yet.
  interface Props {
    vault: VaultStore
    onclose: () => void
  }
  let { vault, onclose }: Props = $props()

  let query = $state('')

  const tags = $derived(vault.view?.tags ?? [])
  const wanted = $derived(query.trim())
  const shown = $derived(tags.filter((tag) => tag.name.toLowerCase().includes(wanted.toLowerCase())))
  const creatable = $derived(wanted !== '' && !hasTag(tags.map((tag) => tag.name), wanted))

  /** How many of the project's cards carry a tag; a card in two categories counts once. */
  function usage(tag: ProjectTag): number {
    const cards = new Set<string>()
    for (const category of vault.view?.categories ?? []) {
      for (const card of category.cards) if (hasTag(card.tags, tag.name)) cards.add(card.id)
    }
    return cards.size
  }

  async function create(): Promise<void> {
    if (!creatable) return
    if (await vault.changeProjectTags('error.tag_create', (api, projectId) => api.createProjectTag(projectId, { name: wanted }))) query = ''
  }

  async function remove(tag: ProjectTag): Promise<void> {
    const count = usage(tag)
    // 1.0's wording: the count when cards carry it, else that it is unused.
    const sure = await askConfirm(
      count > 0
        ? { title: t('project_tags.delete_title', { name: tag.name }), message: t('project_tags.delete_used', { count }), confirmLabel: t('common.delete') }
        : { title: t('project_tags.delete_unused', { name: tag.name }), confirmLabel: t('common.delete') },
    )
    if (sure) await vault.changeProjectTags('error.tag_delete', (api, projectId) => api.deleteProjectTag(projectId, tag.id))
  }

  // Escape first empties the field; with nothing typed it is the dialog's.
  function onEscape(): boolean | void {
    if (query === '') return false
    query = ''
  }
</script>

<Dialog title={t('project_tags.title')} size="small" {onclose}>
  <span use:layer={{ onEscape, onEnter: () => void create() }}>
    <input class="search-input" type="text" aria-label={t('project_tags.search')} placeholder={t('project_tags.search')} bind:value={query} data-autofocus />
  </span>
  <ul class="tag-list" aria-label={t('project_tags.title')}>
    {#each shown as tag (tag.id)}
      <ProjectTagRow {tag} count={usage(tag)} onedit={(edit) => void vault.changeProjectTags('error.tag_update', (api, projectId) => api.updateProjectTag(projectId, tag.id, edit))} ondelete={() => void remove(tag)} />
    {/each}
    {#if shown.length === 0 && !creatable}
      <li class="empty-msg">{t('project_tags.none')}</li>
    {/if}
    {#if creatable}
      <li><button class="create-row" onclick={() => void create()}><Plus size={14} />{t('project_tags.create', { name: wanted })}</button></li>
    {/if}
  </ul>
</Dialog>

<style>
  /* 1.0's tag editor. */
  .search-input {
    width: 100%;
    margin-bottom: 0.5rem;
    padding: 0.4rem 0.6rem;
    background: var(--bg-elevated);
    border: 1px solid var(--border);
    border-radius: 6px;
    color: var(--text-strong);
    font-size: 0.85rem;
    outline: none;
  }
  .search-input:focus {
    border-color: var(--accent);
  }
  .tag-list {
    display: flex;
    flex-direction: column;
    gap: 0.2rem;
    min-height: 60px;
    max-height: 400px;
    margin: 0;
    padding: 0;
    overflow-y: auto;
    list-style: none;
  }
  .create-row {
    display: flex;
    align-items: center;
    gap: 0.3rem;
    width: 100%;
    margin-top: 0.2rem;
    padding: 0.35rem 0.4rem;
    background: none;
    border: 1px dashed var(--border);
    border-radius: 6px;
    color: var(--accent);
    font-size: 0.8rem;
    font-weight: 500;
    cursor: pointer;
    transition: background var(--duration-normal), border-color var(--duration-normal);
  }
  .create-row:hover {
    background: var(--bg-elevated);
    border-color: var(--accent);
  }
  .empty-msg {
    margin: 0;
    padding: 0.5rem;
    color: var(--text-muted);
    font-size: 0.8rem;
    text-align: center;
  }
</style>
