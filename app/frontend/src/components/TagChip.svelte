<script lang="ts">
  import { X } from 'lucide-svelte'
  import { t } from '../lib/i18n'
  import type { TagLook } from '../lib/tags'
  import Icon from './Icon.svelte'

  // A tag, in its colour when it has one. With `onremove` it carries a
  // button that takes it off (no confirm: it is one press to put back).
  interface Props {
    look: TagLook
    onremove?: () => void
  }
  let { look, onremove }: Props = $props()
</script>

<span class="tag-chip" class:colored={look.color} class:removable={onremove} style:--tag={look.color}>
  {#if look.icon}<Icon value={look.icon} size={10} />{/if}
  <span class="name">{look.name}</span>
  {#if onremove}
    <button title={t('tags.remove', { name: look.name })} aria-label={t('tags.remove', { name: look.name })} onclick={onremove}><X size={12} /></button>
  {/if}
</span>

<style>
  /* 1.0's tag: white on its colour, or on the border colour when it has none. */
  .tag-chip {
    display: inline-flex;
    align-items: center;
    gap: 0.2rem;
    min-width: 0;
    padding: 0.05rem 0.35rem;
    background: var(--border);
    border-radius: 3px;
    color: var(--on-color);
    font-size: 0.6rem;
    white-space: nowrap;
  }
  .tag-chip.colored {
    background: var(--tag);
  }
  /* On the open card, 1.0's larger chip. */
  .tag-chip.removable {
    gap: 0.3rem;
    padding: 0.15rem 0.5rem;
    border-radius: 4px;
    font-size: 0.75rem;
  }
  .name {
    overflow: hidden;
    text-overflow: ellipsis;
  }
  button {
    display: grid;
    place-items: center;
    padding: 2px;
    background: none;
    border: none;
    border-radius: 50%;
    color: inherit;
    cursor: pointer;
    opacity: 0.7;
  }
  button:hover {
    opacity: 1;
  }
  .removable button {
    padding: 0;
    color: var(--on-color-muted);
    opacity: 1;
  }
  .removable button:hover {
    color: var(--danger-light);
  }
</style>
