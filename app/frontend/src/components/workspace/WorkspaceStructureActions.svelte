<script lang="ts">
  import { FilePlus, FolderPlus, LayoutTemplate } from 'lucide-svelte'
  import { t } from '../../lib/i18n'
  import type { NewAction } from '../../lib/workspace/workspaces.svelte'

  // 1.0's three structure actions: New file, New folder, From template, in
  // the workspace's own folder. Icons only in the panel's Files heading;
  // labelled in the file picker.
  interface Props {
    onnew: (action: NewAction) => void
    /** Icon-only buttons. */
    compact?: boolean
  }
  let { onnew, compact = false }: Props = $props()

  const ACTIONS = [
    { action: 'file', icon: FilePlus },
    { action: 'folder', icon: FolderPlus },
    { action: 'template', icon: LayoutTemplate },
  ] as const
</script>

<span class="structure-actions" class:compact>
  {#each ACTIONS as item (item.action)}
    <button class="act" title={t(`workspace.new.${item.action}`)} aria-label={t(`workspace.new.${item.action}`)} onclick={() => onnew(item.action)}>
      <item.icon size={13} />{#if !compact}<span>{t(`workspace.new.${item.action}`)}</span>{/if}
    </button>
  {/each}
</span>

<style>
  .structure-actions {
    display: flex;
    gap: 0.15rem;
  }
  .act {
    display: flex;
    align-items: center;
    gap: 0.3rem;
    padding: 0.2rem 0.4rem;
    background: none;
    border: none;
    border-radius: 4px;
    color: var(--text-muted);
    font-size: 0.74rem;
    cursor: pointer;
  }
  .compact .act {
    padding: 0.15rem;
  }
  .act:hover,
  .act:focus-visible {
    background: var(--bg-elevated);
    color: var(--text-primary);
  }
</style>
