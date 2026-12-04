<script lang="ts">
  import { GripVertical, Trash2 } from 'lucide-svelte'
  import { t } from '../../lib/i18n'
  import type { ParamDraft } from '../../lib/workspace/templates.svelte'

  // One thing a folder template asks for: its name (what `{name}` in a
  // file name and `{{$name}}` in a file stand for), how it is asked, and
  // where it is filled in. Dragged by its grip to change the asking order.
  interface Props {
    param: ParamDraft
    onchange: (patch: Partial<Omit<ParamDraft, 'id'>>) => void
    onremove: () => void
  }
  let { param, onchange, onremove }: Props = $props()

  const id = $props.id()
  type TextField = 'name' | 'prompt' | 'placeholder' | 'defaultValue' | 'match'
  const FIELDS: readonly TextField[] = ['name', 'prompt', 'placeholder', 'defaultValue']
</script>

<div class="param">
  <span class="grip" title={t('common.drag')}><GripVertical size={14} /></span>
  <div class="fields">
    {#each FIELDS as field (field)}
      <label for="{id}-{field}">{t(`foldertemplate.param.${field}`)}</label>
      <input id="{id}-{field}" class="field" type="text" autocomplete="off" spellcheck="false" value={param[field]} oninput={(event) => onchange({ [field]: event.currentTarget.value })} />
    {/each}
    <label for="{id}-match">{t('foldertemplate.param.match')}</label>
    <input id="{id}-match" class="field" type="text" autocomplete="off" spellcheck="false" placeholder={param.name ? `\\{${param.name}\\}` : ''} value={param.match} oninput={(event) => onchange({ match: event.currentTarget.value })} />
    <span>{t('foldertemplate.param.replace')}</span>
    <span class="checks">
      <label><input type="checkbox" checked={param.inNames} onchange={(event) => onchange({ inNames: event.currentTarget.checked })} />{t('foldertemplate.param.in_names')}</label>
      <label><input type="checkbox" checked={param.inFiles} onchange={(event) => onchange({ inFiles: event.currentTarget.checked })} />{t('foldertemplate.param.in_files')}</label>
    </span>
  </div>
  <button type="button" class="icon-btn danger" title={t('foldertemplate.param.remove')} aria-label={t('foldertemplate.param.remove_named', { name: param.name || t('foldertemplate.param.unnamed') })} onclick={onremove}><Trash2 size={14} /></button>
</div>

<style>
  .param {
    display: flex;
    align-items: flex-start;
    gap: var(--space-2);
    padding: var(--space-2);
    background: var(--bg-elevated);
    border: 1px solid var(--border-muted);
    border-radius: var(--radius-sm);
  }
  .fields {
    display: grid;
    flex: 1;
    grid-template-columns: auto 1fr;
    align-items: center;
    gap: var(--space-1) var(--space-2);
    min-width: 0;
    font-size: var(--text-sm);
  }
  .checks {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-3);
  }
  .checks label {
    display: inline-flex;
    align-items: center;
    gap: var(--space-1);
    cursor: pointer;
  }
  .checks input {
    margin: 0;
    accent-color: var(--accent);
  }
</style>
