<script lang="ts">
  import { File, Folder } from 'lucide-svelte'
  import { t } from '../../lib/i18n'
  import type { TemplateFill } from '../../lib/workspace/templates.svelte'

  // What a folder template asks for, as 1.0's labelled fields, and under
  // them what the template would make with the answers so far. Whoever
  // shows the form owns the fill, adds where the folder goes, and generates.
  interface Props {
    fill: TemplateFill
    disabled?: boolean
  }
  let { fill, disabled = false }: Props = $props()
</script>

{#if fill.loadState === 'loading'}
  <p class="muted">{t('common.loading')}</p>
{:else if fill.loadState === 'error'}
  <p class="form-failure" role="alert">{t('foldertemplate.error.load', { error: fill.error })}</p>
{:else}
  {#each fill.params as param, index (param.name)}
    <label>
      <span>{param.prompt}</span>
      <input class="field" type="text" autocomplete="off" data-autofocus={index === 0 ? '' : undefined} {disabled} placeholder={param.placeholder ?? ''} value={fill.values[param.name] ?? ''} oninput={(event) => fill.set(param.name, event.currentTarget.value)} />
    </label>
  {/each}

  <section aria-label={t('foldertemplate.preview.title')}>
    <h4>{t('foldertemplate.preview.title')}</h4>
    {#if fill.previewError}
      <p class="form-failure" role="alert">{t('foldertemplate.preview.error', { error: fill.previewError })}</p>
    {:else if !fill.preview}
      <p class="muted">{t('common.loading')}</p>
    {:else}
      {#each fill.preview.warnings as warning (warning)}
        <p class="form-warning">{warning}</p>
      {/each}
      {#if fill.preview.entries.length === 0}
        <p class="muted">{t('foldertemplate.preview.empty')}</p>
      {:else}
        <ul>
          {#each fill.preview.entries as entry (entry.output_path)}
            <li>
              {#if entry.is_dir}<Folder size={13} />{:else}<File size={13} />{/if}
              <span>{entry.output_path}</span>
            </li>
          {/each}
        </ul>
      {/if}
    {/if}
  </section>
{/if}

<style>
  section {
    display: flex;
    flex-direction: column;
    gap: 0.25rem;
  }
  h4 {
    margin: 0;
    color: var(--text-faint);
    font-size: 0.66rem;
    font-weight: 600;
    letter-spacing: 0.05em;
    text-transform: uppercase;
  }
  ul {
    max-height: 180px;
    margin: 0;
    padding: 0.4rem 0.55rem;
    overflow: auto;
    background: var(--bg-base);
    border: 1px solid var(--border-muted);
    border-radius: 6px;
    list-style: none;
  }
  li {
    display: flex;
    align-items: center;
    gap: 0.35rem;
    color: var(--text-secondary);
    font-family: var(--font-mono);
    font-size: 0.74rem;
    overflow-wrap: anywhere;
  }
  .form-failure,
  .form-warning {
    margin: 0;
  }
</style>
