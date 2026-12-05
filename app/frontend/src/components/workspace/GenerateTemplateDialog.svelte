<script lang="ts">
  import { LayoutTemplate } from 'lucide-svelte'
  import { onDestroy, untrack } from 'svelte'
  import type { FolderTemplate } from '../../lib/api/contract.gen'
  import { submitOnEnter } from '../../lib/forms'
  import { t } from '../../lib/i18n'
  import { errorMessage, showToast } from '../../lib/toast.svelte'
  import type { VaultStore } from '../../lib/vault.svelte'
  import { cleanPath } from '../../lib/workspace/paths'
  import { TemplateFill } from '../../lib/workspace/templates.svelte'
  import CompactDialog from './CompactDialog.svelte'
  import FolderTemplateList from './FolderTemplateList.svelte'
  import TemplateForm from './TemplateForm.svelte'

  // 1.0's From template: choose the template (a workspace's only one is
  // chosen without asking), answer what it asks, say which folder of the
  // workspace it goes in. Made from a card, the card's title fills in a
  // title or a name.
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
      failure = t('foldertemplate.generate.error', { error: errorMessage(error) })
    } finally {
      busy = false
    }
  }

  const onenter = (event: KeyboardEvent): boolean | void => (fill ? submitOnEnter(() => void generate())(event) : false)
</script>

<CompactDialog title={t('foldertemplate.generate.title')} icon={LayoutTemplate} {onclose} {onenter} onback={fill ? back : undefined} backDisabled={busy}>
  {#if fill && template}
    <form class="params" onsubmit={(event) => event.preventDefault()}>
      <p class="name">{template.name}</p>
      <TemplateForm {fill} disabled={busy} />
      <label>
        <span>{t('foldertemplate.generate.target')}</span>
        <!-- Blank is the template's own default folder, shown as the placeholder. -->
        <input class="field" type="text" autocomplete="off" spellcheck="false" disabled={busy} placeholder={template.default_target_path ? t('foldertemplate.fill.target_default', { path: template.default_target_path }) : t('foldertemplate.generate.target_placeholder')} bind:value={target} />
      </label>
      {#if failure}
        <p class="form-failure" role="alert">{failure}</p>
      {/if}
      <footer>
        <button type="button" class="btn subtle" disabled={busy} onclick={onclose}>{t('common.cancel')}</button>
        <button type="button" class="btn primary" disabled={!ready} onclick={() => void generate()}>{t(busy ? 'foldertemplate.generate.working' : 'foldertemplate.generate.submit')}</button>
      </footer>
    </form>
  {:else}
    <div class="list">
      <FolderTemplateList {vault} {projectId} onchoose={choose} chooseOnly={!choosing} />
    </div>
  {/if}
</CompactDialog>

<style>
  .params {
    display: flex;
    flex-direction: column;
    gap: 0.7rem;
    padding: 0.9rem;
  }
  .name {
    margin: 0;
    color: var(--text-primary);
    font-size: 0.82rem;
    font-weight: 600;
  }
  .list {
    display: flex;
    flex-direction: column;
    gap: 0.35rem;
    padding: 0.6rem;
  }
  .form-failure {
    margin: 0;
  }
</style>
