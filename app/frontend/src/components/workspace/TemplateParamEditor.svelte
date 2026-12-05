<script lang="ts">
  import { GripVertical, Trash2 } from 'lucide-svelte'
  import { t } from '../../lib/i18n'
  import type { ParamDraft } from '../../lib/workspace/templates.svelte'

  // One parameter, as 1.0's box: name, prompt, placeholder and default
  // side by side, the match pattern across, then where it is replaced and
  // remove. Dragged by the handle at its right, shown on hover.
  interface Props {
    param: ParamDraft
    onchange: (patch: Partial<Omit<ParamDraft, 'id'>>) => void
    onremove: () => void
  }
  let { param, onchange, onremove }: Props = $props()

  type TextField = 'name' | 'prompt' | 'placeholder' | 'defaultValue'
  const FIELDS: readonly TextField[] = ['name', 'prompt', 'placeholder', 'defaultValue']
</script>

<div class="param">
  <div class="body">
    <div class="grid">
      {#each FIELDS as field (field)}
        <label>
          <span>{t(`foldertemplate.param.${field}`)}</span>
          <input class="field" type="text" autocomplete="off" spellcheck="false" value={param[field]} oninput={(event) => onchange({ [field]: event.currentTarget.value })} />
        </label>
      {/each}
      <label class="wide">
        <span>{t('foldertemplate.param.match')}</span>
        <input class="field" type="text" autocomplete="off" spellcheck="false" placeholder={param.name ? `\\{${param.name}\\}` : ''} value={param.match} oninput={(event) => onchange({ match: event.currentTarget.value })} />
      </label>
    </div>
    <div class="flags">
      <label class="check"><input type="checkbox" checked={param.inNames} onchange={(event) => onchange({ inNames: event.currentTarget.checked })} />{t('foldertemplate.param.in_names')}</label>
      <label class="check"><input type="checkbox" checked={param.inFiles} onchange={(event) => onchange({ inFiles: event.currentTarget.checked })} />{t('foldertemplate.param.in_files')}</label>
      <button type="button" class="icon-btn danger" title={t('foldertemplate.param.remove')} aria-label={t('foldertemplate.param.remove_named', { name: param.name || t('foldertemplate.param.unnamed') })} onclick={onremove}><Trash2 size={14} /></button>
    </div>
  </div>
  <span class="grip" title={t('common.drag')}><GripVertical size={14} /></span>
</div>

<style>
  .param {
    display: flex;
    align-items: flex-start;
    gap: 0.4rem;
    padding: 0.6rem;
    border: 1px solid var(--border-muted);
    border-radius: 8px;
  }
  .body {
    display: flex;
    flex: 1;
    flex-direction: column;
    gap: 0.5rem;
    min-width: 0;
  }
  .grid {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 0.5rem;
  }
  .wide {
    grid-column: 1 / -1;
  }
  .flags {
    display: flex;
    align-items: center;
    gap: 1rem;
  }
  .flags .check {
    flex-direction: row;
    align-items: center;
    gap: 0.35rem;
    font-size: 0.76rem;
  }
  .check input {
    margin: 0;
  }
  .flags .icon-btn {
    margin-left: auto;
  }
  /* 1.0's handle: revealed on the row's hover. */
  .grip {
    margin-top: 0.2rem;
    opacity: 0;
    transition: opacity var(--duration-fast) var(--ease-out);
  }
  .param:hover .grip,
  .grip:focus-visible {
    opacity: 1;
  }
  @media (hover: none) {
    .grip {
      opacity: 1;
    }
  }
</style>
