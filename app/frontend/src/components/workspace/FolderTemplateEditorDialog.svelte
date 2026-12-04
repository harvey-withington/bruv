<script lang="ts">
  import { Plus } from 'lucide-svelte'
  import { onMount, untrack } from 'svelte'
  import type { FolderTemplate } from '../../lib/api/contract.gen'
  import { draggable, dropZone, type DragItem } from '../../lib/dnd.svelte'
  import { submitOnEnter } from '../../lib/forms'
  import { t } from '../../lib/i18n'
  import { DROP_END } from '../../lib/reorder'
  import { errorMessage, showToast } from '../../lib/toast.svelte'
  import type { VaultStore } from '../../lib/vault.svelte'
  import { TemplateDraft } from '../../lib/workspace/templates.svelte'
  import Dialog from '../Dialog.svelte'
  import DropLine from '../DropLine.svelte'
  import TemplateParamEditor from './TemplateParamEditor.svelte'

  // A folder template's descriptor: what it is called, where it generates
  // by default, and what it asks for, in the order it asks. A draft until
  // Save; closing any other way throws the changes away.
  interface Props {
    vault: VaultStore
    template: FolderTemplate
    onclose: () => void
  }
  let { vault, template, onclose }: Props = $props()

  const ZONE = 'template-params'
  const id = $props.id()
  const draft = new TemplateDraft(untrack(() => template))
  let busy = $state(false)
  let failure = $state('')
  /** What the server finds wrong with the template as it is on disk. */
  let issues = $state<string[]>([])

  onMount(() => {
    void vault.workspaces.inspectTemplate(template.id).then(
      (inspection) => (issues = inspection.issues),
      () => undefined, // the list already read the template; its problems are only a help
    )
  })

  async function save(): Promise<void> {
    if (!draft.valid || busy) return
    busy = true
    failure = ''
    try {
      await vault.workspaces.saveTemplate(template.id, draft.descriptor())
      showToast(t('foldertemplate.editor.saved', { name: draft.name.trim() }), 'success')
      onclose()
    } catch (error) {
      failure = errorMessage(error)
    } finally {
      busy = false
    }
  }

  const accepts = (item: DragItem) => item.kind === 'template-param'
</script>

<Dialog title={t('foldertemplate.editor.title')} {onclose} onenter={submitOnEnter(() => void save())}>
  <form class="form" onsubmit={(event) => event.preventDefault()}>
    {#each issues as issue (issue)}
      <p class="form-warning">{issue}</p>
    {/each}

    <label class="form-label" for="{id}-name">{t('foldertemplate.editor.name')}</label>
    <input id="{id}-name" class="field" type="text" autocomplete="off" data-autofocus bind:value={draft.name} />

    <label class="form-label" for="{id}-description">{t('foldertemplate.editor.description')}</label>
    <textarea id="{id}-description" class="field" rows="2" bind:value={draft.description}></textarea>

    <label class="form-label" for="{id}-target">{t('foldertemplate.editor.target')}</label>
    <input id="{id}-target" class="field" type="text" autocomplete="off" spellcheck="false" bind:value={draft.defaultTargetPath} />
    <p class="form-hint">{t('foldertemplate.editor.target_hint')}</p>

    <div class="heading">
      <span class="form-label">{t('foldertemplate.editor.params')}</span>
      <button type="button" class="btn" onclick={() => draft.add()}><Plus size={14} />{t('foldertemplate.editor.add_param')}</button>
    </div>
    <p class="form-hint">{t('foldertemplate.editor.params_hint')}</p>
    {#if draft.params.length === 0}
      <p class="empty-note">{t('foldertemplate.editor.no_params')}</p>
    {/if}
    <ul use:dropZone={{ id: ZONE, accepts, ondrop: (item, before) => draft.move(item.id, before) }}>
      {#each draft.params as param (param.id)}
        <DropLine zone={ZONE} before={param.id} />
        <li use:draggable={{ kind: 'template-param', id: param.id, zone: ZONE, handle: '.grip' }}>
          <TemplateParamEditor {param} onchange={(patch) => draft.change(param.id, patch)} onremove={() => draft.remove(param.id)} />
        </li>
      {/each}
      <DropLine zone={ZONE} before={DROP_END} />
    </ul>

    {#if failure}
      <p class="form-failure" role="alert">{t('foldertemplate.editor.error', { error: failure })}</p>
    {/if}
  </form>
  {#snippet footer()}
    <button class="btn" onclick={onclose}>{t('common.cancel')}</button>
    <button class="btn primary" disabled={!draft.valid || busy} onclick={() => void save()}>{t('common.save')}</button>
  {/snippet}
</Dialog>

<style>
  .heading {
    display: flex;
    align-items: flex-end;
    justify-content: space-between;
    gap: var(--space-2);
  }
  ul {
    display: grid;
    gap: var(--space-1);
    margin: 0;
    padding: 0;
    list-style: none;
  }
</style>
