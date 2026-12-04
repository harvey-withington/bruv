<script lang="ts">
  import { X } from 'lucide-svelte'
  import { t } from '../lib/i18n'
  import { isLight } from '../lib/color'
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

<span class="tag-chip" class:colored={look.color} class:light={isLight(look.color)} style:--tag={look.color}>
  {#if look.icon}<Icon value={look.icon} size={10} />{/if}
  <span class="name">{look.name}</span>
  {#if onremove}
    <button title={t('tags.remove', { name: look.name })} aria-label={t('tags.remove', { name: look.name })} onclick={onremove}><X size={10} /></button>
  {/if}
</span>

<style>
  .tag-chip {
    display: inline-flex;
    align-items: center;
    gap: 2px;
    min-width: 0;
    padding: 0 var(--space-1);
    background: var(--bg-subtle);
    border-radius: var(--radius-sm);
    color: var(--text-secondary);
    font-size: 0.7rem;
    line-height: 1.25rem;
    white-space: nowrap;
  }
  .tag-chip.colored {
    background: var(--tag);
    color: var(--on-color);
  }
  .tag-chip.light {
    color: var(--on-light);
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
</style>
