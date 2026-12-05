<script lang="ts" module>
  export type { DocumentLayout } from '../../lib/editor/documentPrefs'
</script>

<script lang="ts">
  import { Columns2, CopyPlus, ExternalLink, Eye, FolderSearch, ListTree, Pencil, Printer, X } from 'lucide-svelte'
  import type { DocumentLayout } from '../../lib/editor/documentPrefs'
  import { t } from '../../lib/i18n'
  import SaveIndicator from '../SaveIndicator.svelte'

  // 1.0's editor toolbar: the outline, the document's path, the save
  // state, the layouts, Print and Save as where the document has them,
  // the ways out to this computer (open in its own program, show in its
  // folder) and close. A way out this computer can't take stays, disabled,
  // and says why when hovered; one the document can't have at all (a
  // card's attachment has no folder) isn't shown.
  interface Props {
    path: string
    layout: DocumentLayout
    onlayout: (layout: DocumentLayout) => void
    saving: boolean
    /** Whether the outline is open; absent when the format has none. */
    outline?: boolean
    ontoggleoutline?: () => void
    /** Only for formats whose preview prints as it is (Fountain). */
    onprint?: () => void
    /** Only where the document can be saved as a copy (a card's attachment). */
    onsaveas?: () => void
    /** Why this computer can't open the file; empty when it can. */
    unreachable?: string
    onopenexternal?: () => void
    onreveal?: () => void
    onclose: () => void
  }
  let { path, layout, onlayout, saving, outline, ontoggleoutline, onprint, onsaveas, unreachable = '', onopenexternal, onreveal, onclose }: Props = $props()

  const LAYOUTS = [
    { id: 'edit', icon: Pencil },
    { id: 'split', icon: Columns2 },
    { id: 'preview', icon: Eye },
  ] as const
</script>

<header class="toolbar">
  {#if outline !== undefined && ontoggleoutline}
    <button class="tool" class:on={outline} title={t('document.outline')} aria-label={t('document.outline')} aria-pressed={outline} onclick={ontoggleoutline}><ListTree size={15} /></button>
  {/if}
  <span class="path" title={path}>{path}</span>
  <SaveIndicator {saving} />
  <div class="segmented" role="group" aria-label={t('document.layout')}>
    {#each LAYOUTS as option (option.id)}
      <button class="seg" class:on={layout === option.id} title={t(`document.layout.${option.id}`)} aria-label={t(`document.layout.${option.id}`)} aria-pressed={layout === option.id} onclick={() => onlayout(option.id)}>
        <option.icon size={14} />
        <span class="seg-label">{t(`document.layout.${option.id}`)}</span>
      </button>
    {/each}
  </div>
  {#if onprint}
    <button class="tool" title={t('document.print')} aria-label={t('document.print')} onclick={onprint}><Printer size={15} /></button>
  {/if}
  {#if onsaveas}
    <button class="tool" title={t('document.save_as')} aria-label={t('document.save_as')} onclick={onsaveas}><CopyPlus size={15} /></button>
  {/if}
  {#if onopenexternal}
    <button class="tool" disabled={unreachable !== ''} title={unreachable || t('workspace.device.open_file')} aria-label={t('workspace.device.open_file')} onclick={onopenexternal}><ExternalLink size={15} /></button>
  {/if}
  {#if onreveal}
    <button class="tool" disabled={unreachable !== ''} title={unreachable || t('workspace.device.reveal')} aria-label={t('workspace.device.reveal')} onclick={onreveal}><FolderSearch size={15} /></button>
  {/if}
  <button class="tool" title={t('common.close')} aria-label={t('common.close')} onclick={onclose}><X size={16} /></button>
</header>

<style>
  .toolbar {
    display: flex;
    align-items: center;
    gap: 0.4rem;
    padding: 0.45rem 0.75rem;
    background: var(--bg-elevated);
    border-bottom: 1px solid var(--border-muted);
  }
  .path {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    color: var(--text-muted);
    font-family: var(--font-mono);
    font-size: 0.8rem;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .segmented {
    display: inline-flex;
    margin: 0 0.35rem;
    overflow: hidden;
    border: 1px solid var(--border);
    border-radius: 6px;
  }
  .seg {
    display: inline-flex;
    align-items: center;
    gap: 0.3rem;
    padding: 0.3rem 0.6rem;
    background: var(--bg-base);
    border: none;
    color: var(--text-muted);
    font-size: 0.76rem;
    cursor: pointer;
  }
  .seg + .seg {
    border-left: 1px solid var(--border);
  }
  .seg:hover,
  .seg:focus-visible {
    background: var(--bg-subtle-hover);
    color: var(--text-primary);
    outline: none;
  }
  .seg.on {
    background: var(--accent-glow-2);
    color: var(--text-primary);
  }
  .tool {
    display: flex;
    padding: 0.3rem;
    background: none;
    border: none;
    border-radius: 6px;
    color: var(--text-muted);
    cursor: pointer;
  }
  .tool:hover:not(:disabled),
  .tool:focus-visible {
    background: var(--bg-subtle-hover);
    color: var(--text-primary);
    outline: none;
  }
  .tool.on {
    color: var(--accent-light);
  }
  .tool:disabled {
    opacity: 0.4;
    cursor: default;
  }
  @media (max-width: 900px) {
    .seg-label {
      display: none;
    }
  }
</style>
