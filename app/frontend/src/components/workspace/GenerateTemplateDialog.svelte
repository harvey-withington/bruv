<script lang="ts">
  import { ArrowLeft } from 'lucide-svelte'
  import { onDestroy, untrack } from 'svelte'
  import type { FolderTemplate } from '../../lib/api/contract.gen'
  import { submitOnEnter } from '../../lib/forms'
  import { t } from '../../lib/i18n'
  import { errorMessage, showToast } from '../../lib/toast.svelte'
  import type { VaultStore } from '../../lib/vault.svelte'
  import { cleanPath } from '../../lib/workspace/paths'
  import { TemplateFill } from '../../lib/workspace/templates.svelte'
  import Dialog from '../Dialog.svelte'
  import FolderTemplateList from './FolderTemplateList.svelte'
  import TemplateForm from './TemplateForm.svelte'

  // Generates a folder from a folder template inside a workspace: choose
  // the template, answer what it asks, say which folder it goes in. Made
  // from a card, the card's title fills in a title or a name.
  interface Props {
    vault: VaultStore
    projectId: string
    /** The folder it was opened on, which the new folder goes in unless changed; '' is the workspace's own. */
    dir: string
    /** The card it is made from, when it is. */
    card?: { id: string; title: string }
    /** A folder was generated, at this path. Whoever opened the dialog closes it. */
    oncreated: (path: string) => void
    onclose: () => void
  }
  let { vault, projectId, dir, card, oncreated, onclose }: Props = $props()

  const id = $props.id()
  let template = $state<FolderTemplate | null>(null)
  let fill = $state<TemplateFill | null>(null)
  let target = $state(untrack(() => dir))
  let busy = $state(false)
  let failure = $state('')
  /** A workspace's one template is chosen without asking, until the user asks for the list. */
  let choosing = $state(false)
  const ready = $derived(fill?.loadState === 'ready' && !busy)

  onDestroy(() => fill?.dispose())

  function choose(chosen: FolderTemplate): void {
    fill?.dispose()
    failure = ''
    template = chosen
    fill = new TemplateFill(vault.workspaces, chosen.id, card?.title)
    void fill.load()
  }

  function back(): void {
    fill?.dispose()
    failure = ''
    choosing = true
    template = fill = null
  }

  async function generate(): Promise<void> {
    const filled = fill
    if (!filled || !ready) return
    busy = true
    failure = ''
    try {
      const made = await vault.workspaces.generateFolder(projectId, filled.ref, cleanPath(target), card?.id ?? '', { ...filled.values })
      showToast(t('foldertemplate.generate.done', { path: made }), 'success')
      oncreated(made)
    } catch (error) {
      failure = errorMessage(error)
    } finally {
      busy = false
    }
  }

  const onenter = (event: KeyboardEvent): boolean | void => (fill ? submitOnEnter(() => void generate())(event) : false)
</script>

<Dialog title={t('foldertemplate.generate.title')} {onclose} {onenter}>
  {#if fill && template}
    <button class="btn back" disabled={busy} onclick={back}><ArrowLeft size={14} />{t('foldertemplate.generate.back')}</button>
    <form class="form" onsubmit={(event) => event.preventDefault()}>
      <h3>{template.name}</h3>
      <TemplateForm {fill} disabled={busy} />
      <label class="form-label" for="{id}-target">{t('foldertemplate.generate.target')}</label>
      <input id="{id}-target" class="field" type="text" autocomplete="off" spellcheck="false" disabled={busy} placeholder={template.default_target_path ? t('foldertemplate.fill.target_default', { path: template.default_target_path }) : t('foldertemplate.generate.target_placeholder')} bind:value={target} />
      <p class="form-hint">{t('foldertemplate.generate.target_hint')}</p>
      {#if failure}
        <p class="form-failure" role="alert">{t('foldertemplate.generate.error', { error: failure })}</p>
      {/if}
    </form>
  {:else}
    <FolderTemplateList {vault} {projectId} onchoose={choose} chooseOnly={!choosing} />
  {/if}

  {#snippet footer()}
    <button class="btn" disabled={busy} onclick={onclose}>{t('common.cancel')}</button>
    {#if fill}
      <button class="btn primary" disabled={!ready} onclick={() => void generate()}>{t(busy ? 'foldertemplate.generate.working' : 'foldertemplate.generate.submit')}</button>
    {/if}
  {/snippet}
</Dialog>

<style>
  .back {
    margin-bottom: var(--space-2);
  }
  h3 {
    margin: 0;
    font-size: var(--text-md);
  }
</style>
