<script lang="ts">
  import { ArrowLeft, FolderOpen, LayoutTemplate } from 'lucide-svelte'
  import { onDestroy } from 'svelte'
  import type { FolderTemplate } from '../../lib/api/contract.gen'
  import { submitOnEnter } from '../../lib/forms'
  import { t } from '../../lib/i18n'
  import { errorMessage, showToast } from '../../lib/toast.svelte'
  import type { VaultStore } from '../../lib/vault.svelte'
  import { TemplateFill } from '../../lib/workspace/templates.svelte'
  import Dialog from '../Dialog.svelte'
  import FolderTemplateList from './FolderTemplateList.svelte'
  import TemplateForm from './TemplateForm.svelte'

  // Connects a folder to a project as its workspace: one that already
  // exists, by its full path, or a new one generated from a folder
  // template. The folder is on the machine serving the vault, which is
  // not always the one the user is at; the words say which.
  interface Props {
    vault: VaultStore
    projectId: string
    /** True when the vault is served from this computer. */
    local: boolean
    onclose: () => void
  }
  let { vault, projectId, local, onclose }: Props = $props()

  type Step = 'choose' | 'folder' | 'templates' | 'fill'
  const id = $props.id()
  let step = $state<Step>('choose')
  let path = $state('')
  let template = $state<FolderTemplate | null>(null)
  let fill = $state<TemplateFill | null>(null)
  let target = $state('')
  let busy = $state(false)
  let failure = $state('')

  const canAttach = $derived(path.trim() !== '' && !busy)
  const canGenerate = $derived(fill?.loadState === 'ready' && (target.trim() !== '' || Boolean(template?.default_target_path)) && !busy)

  onDestroy(() => fill?.dispose())

  function go(next: Step): void {
    failure = ''
    step = next
  }

  function choose(chosen: FolderTemplate): void {
    fill?.dispose()
    template = chosen
    fill = new TemplateFill(vault.workspaces, chosen.id)
    void fill.load()
    go('fill')
  }

  /** Runs one of the two ways in; a refusal stays in the dialog, in the server's words. */
  async function run(connect: () => Promise<unknown>, doneKey: string): Promise<void> {
    busy = true
    failure = ''
    try {
      await connect()
      showToast(t(doneKey), 'success')
      onclose()
    } catch (error) {
      failure = errorMessage(error)
    } finally {
      busy = false
    }
  }

  function attach(): void {
    if (canAttach) void run(() => vault.workspaces.attach(projectId, path.trim()), 'workspace.attach.done')
  }

  function generate(): void {
    const filled = fill
    if (filled && canGenerate) void run(() => vault.workspaces.attachFromTemplate(projectId, filled.ref, target.trim(), { ...filled.values }), 'workspace.attach.generated')
  }

  function onenter(event: KeyboardEvent): boolean | void {
    if (step === 'folder') return submitOnEnter(attach)(event)
    if (step === 'fill') return submitOnEnter(generate)(event)
    return false
  }
</script>

<Dialog title={t('workspace.attach.title')} {onclose} {onenter}>
  {#if step !== 'choose'}
    <button class="btn back" disabled={busy} onclick={() => go(step === 'fill' ? 'templates' : 'choose')}><ArrowLeft size={14} />{t('workspace.attach.back')}</button>
  {/if}

  {#if step === 'choose'}
    <div class="tiles">
      <button class="tile" data-autofocus onclick={() => go('folder')}>
        <FolderOpen size={24} />
        <span class="tile-title">{t('workspace.attach.existing')}</span>
        <span class="form-hint">{t(local ? 'workspace.attach.existing_hint_local' : 'workspace.attach.existing_hint_server')}</span>
      </button>
      <button class="tile" onclick={() => go('templates')}>
        <LayoutTemplate size={24} />
        <span class="tile-title">{t('workspace.attach.from_template')}</span>
        <span class="form-hint">{t('workspace.attach.from_template_hint')}</span>
      </button>
    </div>
  {:else if step === 'folder'}
    <form class="form" onsubmit={(event) => event.preventDefault()}>
      <label class="form-label" for="{id}-path">{t('workspace.attach.folder')}</label>
      <input id="{id}-path" class="field mono" type="text" autocomplete="off" spellcheck="false" data-autofocus disabled={busy} placeholder={t('workspace.attach.folder_placeholder')} bind:value={path} />
      <p class="form-hint">{t(local ? 'workspace.attach.folder_hint_local' : 'workspace.attach.folder_hint_server')}</p>
      <p class="form-hint">{t('workspace.attach.no_picker')}</p>
    </form>
  {:else if step === 'templates'}
    <FolderTemplateList {vault} onchoose={choose} />
  {:else if fill && template}
    <form class="form" onsubmit={(event) => event.preventDefault()}>
      <h3>{template.name}</h3>
      <TemplateForm {fill} disabled={busy} />
      <label class="form-label" for="{id}-target">{t('workspace.attach.target')}</label>
      <input id="{id}-target" class="field mono" type="text" autocomplete="off" spellcheck="false" disabled={busy} placeholder={template.default_target_path ? t('foldertemplate.fill.target_default', { path: template.default_target_path }) : t('workspace.attach.target_placeholder')} bind:value={target} />
      <p class="form-hint">{t(local ? 'workspace.attach.target_hint_local' : 'workspace.attach.target_hint_server')}</p>
    </form>
  {/if}

  {#if failure}
    <p class="form-failure" role="alert">{t('workspace.attach.error', { error: failure })}</p>
  {/if}

  {#snippet footer()}
    <button class="btn" disabled={busy} onclick={onclose}>{t('common.cancel')}</button>
    {#if step === 'folder'}
      <button class="btn primary" disabled={!canAttach} onclick={attach}>{t(busy ? 'workspace.attach.working' : 'workspace.attach.submit')}</button>
    {:else if step === 'fill'}
      <button class="btn primary" disabled={!canGenerate} onclick={generate}>{t(busy ? 'foldertemplate.generate.working' : 'foldertemplate.generate.submit')}</button>
    {/if}
  {/snippet}
</Dialog>

<style>
  .back {
    margin-bottom: var(--space-2);
  }
  .tiles {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
    gap: var(--space-3);
  }
  .tile {
    display: grid;
    justify-items: start;
    gap: var(--space-1);
    padding: var(--space-4);
    background: var(--bg-elevated);
    border: 1px solid var(--border);
    border-radius: var(--radius);
    color: var(--text-body);
    text-align: left;
    cursor: pointer;
  }
  .tile:hover,
  .tile:focus-visible {
    border-color: var(--accent);
    outline: none;
  }
  .tile-title {
    color: var(--text-primary);
    font-weight: 600;
  }
  h3 {
    margin: 0;
    font-size: var(--text-md);
  }
  .mono {
    font-family: var(--font-mono);
  }
</style>
