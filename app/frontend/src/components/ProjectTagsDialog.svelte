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
    const sure = await askConfirm({
      title: t('project_tags.delete_title', { name: tag.name }),
      message: count > 0 ? t('project_tags.delete_used', { count }) : t('project_tags.delete_unused'),
      confirmLabel: t('common.delete'),
    })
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
    <input class="field" type="search" aria-label={t('project_tags.search')} placeholder={t('project_tags.search')} bind:value={query} data-autofocus />
  </span>
  <ul aria-label={t('project_tags.title')}>
    {#each shown as tag (tag.id)}
      <ProjectTagRow {tag} count={usage(tag)} onedit={(edit) => void vault.changeProjectTags('error.tag_update', (api, projectId) => api.updateProjectTag(projectId, tag.id, edit))} ondelete={() => void remove(tag)} />
    {/each}
    {#if creatable}
      <li><button class="menu-item" onclick={() => void create()}><Plus size={14} />{t('project_tags.create', { name: wanted })}</button></li>
    {:else if tags.length === 0}
      <li class="empty-note">{t('project_tags.none')}</li>
    {/if}
  </ul>
</Dialog>

<style>
  ul {
    min-height: 8rem;
    margin: var(--space-2) 0 0;
    padding: 0;
    list-style: none;
  }
  .empty-note {
    padding: var(--space-2);
  }
</style>
