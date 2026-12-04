<script lang="ts">
  import { Palette, Smile, Trash2 } from 'lucide-svelte'
  import type { ProjectTag, ProjectTagEdit } from '../lib/api/contract.gen'
  import { t } from '../lib/i18n'
  import { TAG_COLORS } from '../lib/swatches'
  import ColorSwatches from './ColorSwatches.svelte'
  import IconPicker from './IconPicker.svelte'
  import InlineEdit from './InlineEdit.svelte'
  import TagChip from './TagChip.svelte'

  // One of a project's tags, in the tags dialog: press the tag to rename
  // it; the buttons change its icon and colour, or delete it.
  interface Props {
    tag: ProjectTag
    /** How many of the project's cards carry it. */
    count: number
    onedit: (edit: ProjectTagEdit) => void
    ondelete: () => void
  }
  let { tag, count, onedit, ondelete }: Props = $props()

  let renaming = $state(false)
  let coloring = $state(false)
  let picking = $state(false)

  function rename(name: string): void {
    renaming = false
    if (name) onedit({ name })
  }

  function recolor(color: string): void {
    coloring = false
    if (color !== tag.color) onedit({ color })
  }
</script>

<li>
  <div class="row">
    {#if renaming}
      <InlineEdit value={tag.name} label={t('project_tags.rename', { name: tag.name })} oncommit={rename} oncancel={() => (renaming = false)} />
    {:else}
      <button class="tag" title={t('project_tags.rename', { name: tag.name })} aria-label={t('project_tags.rename', { name: tag.name })} onclick={() => (renaming = true)}>
        <TagChip look={{ name: tag.name, color: tag.color || undefined, icon: tag.icon || undefined }} />
      </button>
      <span class="count">{count > 0 ? t('project_tags.used', { count }) : t('project_tags.unused')}</span>
    {/if}
    <span class="actions">
      <button class="icon-btn small" title={t('project_tags.icon', { name: tag.name })} aria-label={t('project_tags.icon', { name: tag.name })} onclick={() => (picking = true)}><Smile size={14} /></button>
      <button class="icon-btn small" title={t('project_tags.color', { name: tag.name })} aria-label={t('project_tags.color', { name: tag.name })} aria-expanded={coloring} onclick={() => (coloring = !coloring)}><Palette size={14} /></button>
      <button class="icon-btn small danger" title={t('project_tags.delete', { name: tag.name })} aria-label={t('project_tags.delete', { name: tag.name })} onclick={ondelete}><Trash2 size={14} /></button>
    </span>
  </div>
  {#if coloring}
    <ColorSwatches colors={TAG_COLORS} value={tag.color} label={t('project_tags.color', { name: tag.name })} onpick={recolor} />
  {/if}
</li>

{#if picking}
  <IconPicker value={tag.icon ?? ''} onapply={(icon) => onedit({ icon })} onclose={() => (picking = false)} />
{/if}

<style>
  li {
    display: flex;
    flex-direction: column;
    gap: var(--space-1);
    padding: var(--space-1) 0;
  }
  .row {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    min-height: var(--hit);
  }
  .tag {
    display: inline-flex;
    min-width: 0;
    padding: 2px;
    background: none;
    border: 1px solid transparent;
    border-radius: var(--radius-sm);
    cursor: text;
  }
  .tag:hover,
  .tag:focus-visible {
    border-color: var(--border);
    outline: none;
  }
  .count {
    color: var(--text-faint);
    font-size: var(--text-sm);
    white-space: nowrap;
  }
  .actions {
    display: inline-flex;
    flex: none;
    margin-left: auto;
  }
</style>
