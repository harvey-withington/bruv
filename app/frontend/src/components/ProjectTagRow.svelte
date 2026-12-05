<script lang="ts">
  import { Palette, Smile, Trash2 } from 'lucide-svelte'
  import type { ProjectTag, ProjectTagEdit } from '../lib/api/contract.gen'
  import { t } from '../lib/i18n'
  import { TAG_COLORS } from '../lib/swatches'
  import ColorSwatches from './ColorSwatches.svelte'
  import IconPicker from './IconPicker.svelte'
  import InlineEdit from './InlineEdit.svelte'
  import Icon from './Icon.svelte'

  // One of a project's tags, in the tags dialog, as 1.0's tag editor row:
  // press the tag to rename it; the buttons, shown on hover, change its
  // icon and colour, or take it out of the project.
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
  <div class="tag-row">
    {#if renaming}
      <InlineEdit value={tag.name} label={t('project_tags.rename', { name: tag.name })} oncommit={rename} oncancel={() => (renaming = false)} />
    {:else}
      <button class="tag-chip" style:--tag={tag.color || undefined} title={t('project_tags.rename', { name: tag.name })} aria-label={t('project_tags.rename', { name: tag.name })} onclick={() => (renaming = true)}>
        {#if tag.icon}<span class="tag-chip-icon"><Icon value={tag.icon} size={11} /></span>{/if}
        <span class="name">{tag.name}</span>
      </button>
      <span class="tag-usage" class:unused={count === 0}>{count === 0 ? t('project_tags.unused') : count}</span>
      <span class="tag-actions">
        <button class="action-btn icon" title={t('project_tags.icon')} aria-label={t('project_tags.icon')} onclick={() => (picking = true)}><Smile size={12} /></button>
        <button class="action-btn" title={t('project_tags.color')} aria-label={t('project_tags.color')} aria-expanded={coloring} onclick={() => (coloring = !coloring)}><Palette size={12} /></button>
        <button class="action-btn delete" title={t('project_tags.delete')} aria-label={t('project_tags.delete')} onclick={ondelete}><Trash2 size={12} /></button>
      </span>
    {/if}
  </div>
  {#if coloring}
    <div class="color-picker">
      <ColorSwatches colors={TAG_COLORS} value={tag.color} label={t('project_tags.color')} onpick={recolor} />
    </div>
  {/if}
</li>

{#if picking}
  <IconPicker value={tag.icon ?? ''} onapply={(icon) => onedit({ icon })} onclose={() => (picking = false)} />
{/if}

<style>
  /* 1.0's tag editor row. */
  li {
    display: flex;
    flex-direction: column;
  }
  .tag-row {
    display: flex;
    align-items: center;
    gap: 0.4rem;
    padding: 0.25rem 0.3rem;
    border-radius: 6px;
  }
  .tag-row:hover {
    background: var(--bg-elevated);
  }
  .tag-chip {
    display: inline-flex;
    flex: 1;
    align-items: center;
    gap: 0.3rem;
    min-width: 0;
    padding: 0.15rem 0.5rem;
    background: var(--tag, var(--border));
    border: none;
    border-radius: 4px;
    color: var(--on-color);
    font-size: 0.75rem;
    font-weight: 600;
    text-align: left;
    cursor: pointer;
  }
  .name {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .tag-chip-icon {
    display: inline-flex;
    flex-shrink: 0;
    align-items: center;
  }
  .tag-usage {
    min-width: 2rem;
    color: var(--text-muted);
    font-size: 0.7rem;
    text-align: right;
    white-space: nowrap;
  }
  .tag-usage.unused {
    color: var(--text-faint);
    font-style: italic;
  }
  .tag-actions {
    display: flex;
    gap: 0.15rem;
    opacity: 0;
    transition: opacity var(--duration-normal);
  }
  .tag-row:hover .tag-actions,
  .tag-row:focus-within .tag-actions {
    opacity: 1;
  }
  .action-btn {
    display: flex;
    align-items: center;
    padding: 0.2rem;
    background: none;
    border: none;
    border-radius: 3px;
    color: var(--text-faint);
    cursor: pointer;
    transition: color var(--duration-normal);
  }
  .action-btn:hover {
    color: var(--accent);
  }
  .action-btn.icon:hover {
    color: var(--icon-picker-accent);
  }
  .action-btn.delete:hover {
    color: var(--danger);
  }
  .color-picker {
    padding: 0.3rem 0.3rem 0.3rem 0.5rem;
  }
  @media (hover: none) {
    .tag-actions {
      opacity: 1;
    }
  }
</style>
