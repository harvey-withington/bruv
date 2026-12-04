<script lang="ts">
  import { File, Folder } from 'lucide-svelte'
  import { t } from '../../lib/i18n'
  import type { TemplateFill } from '../../lib/workspace/templates.svelte'

  // What a folder template asks for, and under it what the template would
  // make with the answers so far. Whoever shows the form owns the fill,
  // adds where the folder goes, and generates.
  interface Props {
    fill: TemplateFill
    disabled?: boolean
  }
  let { fill, disabled = false }: Props = $props()

  const id = $props.id()
</script>

{#if fill.loadState === 'loading'}
  <p class="form-hint">{t('common.loading')}</p>
{:else if fill.loadState === 'error'}
  <p class="form-failure" role="alert">{t('foldertemplate.error.load', { error: fill.error })}</p>
{:else}
  {#each fill.params as param, index (param.name)}
    <label class="form-label" for="{id}-{param.name}">{param.prompt}</label>
    <input id="{id}-{param.name}" class="field" type="text" autocomplete="off" data-autofocus={index === 0 ? '' : undefined} {disabled} placeholder={param.placeholder ?? ''} value={fill.values[param.name] ?? ''} oninput={(event) => fill.set(param.name, event.currentTarget.value)} />
  {:else}
    <p class="form-hint">{t('foldertemplate.fill.no_params')}</p>
  {/each}

  <section aria-label={t('foldertemplate.preview.title')}>
    <h3 class="form-label">{t('foldertemplate.preview.title')}</h3>
    {#if fill.previewError}
      <p class="form-failure" role="alert">{t('foldertemplate.preview.error', { error: fill.previewError })}</p>
    {:else if !fill.preview}
      <p class="form-hint">{t('common.loading')}</p>
    {:else}
      {#each fill.preview.warnings as warning (warning)}
        <p class="form-warning">{warning}</p>
      {/each}
      {#if fill.preview.entries.length === 0}
        <p class="empty-note">{t('foldertemplate.preview.empty')}</p>
      {/if}
      <ul>
        {#each fill.preview.entries as entry (entry.output_path)}
          <li>
            {#if entry.is_dir}<Folder size={14} />{:else}<File size={14} />{/if}
            <span>{entry.output_path}</span>
          </li>
        {/each}
      </ul>
    {/if}
  </section>
{/if}

<style>
  section {
    display: grid;
    gap: var(--space-1);
  }
  h3 {
    margin-bottom: 0;
    font-size: inherit;
  }
  ul {
    max-height: 180px;
    margin: 0;
    padding: var(--space-2);
    overflow: auto;
    background: var(--bg-base);
    border: 1px solid var(--border-muted);
    border-radius: var(--radius-sm);
    list-style: none;
  }
  li {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    color: var(--text-secondary);
    font-family: var(--font-mono);
    font-size: var(--text-sm);
    overflow-wrap: anywhere;
  }
</style>
