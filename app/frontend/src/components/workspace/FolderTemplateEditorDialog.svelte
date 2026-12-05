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
  import DropLine from '../DropLine.svelte'
  import CompactDialog from './CompactDialog.svelte'
  import TemplateParamEditor from './TemplateParamEditor.svelte'

  // 1.0's Template Editor: name, description, default target path, and
  // the parameters in the order they are asked, dragged by the handle at
  // each one's right. A draft until Save; closing any other way throws
  // the changes away.
  interface Props {
    vault: VaultStore
    template: FolderTemplate
    onclose: () => void
  }
  let { vault, template, onclose }: Props = $props()

  const ZONE = 'template-params'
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
      showToast(t('foldertemplate.editor.saved'), 'success')
      onclose()
    } catch (error) {
      failure = errorMessage(error)
    } finally {
      busy = false
    }
  }

  const accepts = (item: DragItem) => item.kind === 'template-param'
</script>

<CompactDialog title={t('foldertemplate.editor.title')} size="medium" {onclose} onenter={submitOnEnter(() => void save())}>
  <form class="form" onsubmit={(event) => event.preventDefault()}>
    {#each issues as issue (issue)}
      <p class="form-warning">{issue}</p>
    {/each}

    <label>
      <span>{t('foldertemplate.editor.name')}</span>
      <input class="field" type="text" autocomplete="off" data-autofocus bind:value={draft.name} />
    </label>
    <label>
      <span>{t('foldertemplate.editor.description')}</span>
      <input class="field" type="text" autocomplete="off" bind:value={draft.description} />
    </label>
    <label>
      <span>{t('foldertemplate.editor.target')}</span>
      <input class="field" type="text" autocomplete="off" spellcheck="false" bind:value={draft.defaultTargetPath} />
    </label>

    <div class="params-head">
      <span class="label">{t('foldertemplate.editor.params')}</span>
      <button type="button" class="btn subtle" onclick={() => draft.add()}><Plus size={13} />{t('foldertemplate.editor.add_param')}</button>
    </div>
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
    <footer>
      <button type="button" class="btn subtle" onclick={onclose}>{t('common.cancel')}</button>
      <button type="button" class="btn primary" disabled={!draft.valid || busy} onclick={() => void save()}>{t(busy ? 'common.saving' : 'common.save')}</button>
    </footer>
  </form>
</CompactDialog>

<style>
  .form {
    display: flex;
    flex-direction: column;
    gap: 0.65rem;
    padding: 0.9rem;
  }
  .form :global(label) {
    gap: 0.2rem;
    font-size: 0.74rem;
  }
  .form :global(.field) {
    padding: 0.35rem 0.5rem;
    font-size: 0.8rem;
  }
  .params-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-top: 0.3rem;
  }
  .label {
    color: var(--text-faint);
    font-size: 0.66rem;
    font-weight: 600;
    letter-spacing: 0.05em;
    text-transform: uppercase;
  }
  ul {
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
    margin: 0;
    padding: 0;
    list-style: none;
  }
  .form-warning,
  .form-failure {
    margin: 0;
  }
</style>
