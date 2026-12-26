<script lang="ts">
  import { FolderInput, FolderOpen, LayoutTemplate } from 'lucide-svelte'
  import { onDestroy } from 'svelte'
  import type { FolderTemplate } from '../../lib/api/contract.gen'
  import { submitOnEnter } from '../../lib/forms'
  import { t } from '../../lib/i18n'
  import { session } from '../../lib/session.svelte'
  import { thisComputer } from '../../lib/thisComputer.svelte'
  import { errorMessage, showToast } from '../../lib/toast.svelte'
  import type { VaultStore } from '../../lib/vault.svelte'
  import { TemplateFill } from '../../lib/workspace/templates.svelte'
  import FolderField from '../FolderField.svelte'
  import CompactDialog from './CompactDialog.svelte'
  import FolderTemplateList from './FolderTemplateList.svelte'
  import TemplateForm from './TemplateForm.svelte'

  // 1.0's Attach Workspace: an existing folder or one generated from a
  // folder template. The folder is on the machine serving the vault: on
  // this computer an existing one is picked in the system's dialog; on
  // another server its path is typed, in that server's terms.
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
  const server = $derived(session.serverLabel)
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

  /** On this computer 1.0 went straight to the system's folder dialog; elsewhere the path is typed. */
  async function existing(): Promise<void> {
    if (!(local && thisComputer.local)) return go('folder')
    busy = true
    const chosen = await thisComputer.chooseFolder(t('workspace.attach.pick_folder'))
    busy = false
    if (chosen) void run(() => vault.workspaces.attach(projectId, chosen), 'workspace.attach.done', 'workspace.attach.error')
  }

  function choose(chosen: FolderTemplate): void {
    fill?.dispose()
    template = chosen
    fill = new TemplateFill(vault.workspaces, chosen.id)
    void fill.load()
    go('fill')
  }

  /** Runs one of the two ways in; a refusal stays in the dialog, in the server's words. */
  async function run(connect: () => Promise<unknown>, doneKey: string, failKey: string): Promise<void> {
    busy = true
    failure = ''
    try {
      await connect()
      showToast(t(doneKey), 'success')
      onclose()
    } catch (error) {
      failure = t(failKey, { error: errorMessage(error) })
    } finally {
      busy = false
    }
  }

  function attach(): void {
    if (canAttach) void run(() => vault.workspaces.attach(projectId, path.trim()), 'workspace.attach.done', 'workspace.attach.error')
  }

  function generate(): void {
    const filled = fill
    if (filled && canGenerate) void run(() => vault.workspaces.attachFromTemplate(projectId, filled.ref, target.trim(), { ...filled.values }), 'workspace.attach.generated', 'foldertemplate.generate.error')
  }

  function onenter(event: KeyboardEvent): boolean | void {
    if (step === 'folder') return submitOnEnter(attach)(event)
    if (step === 'fill') return submitOnEnter(generate)(event)
    return false
  }

  const back = $derived(step === 'choose' ? undefined : () => go(step === 'fill' ? 'templates' : 'choose'))
</script>

<CompactDialog title={t('workspace.attach.title')} {onclose} {onenter} onback={back} backDisabled={busy}>
  {#if step === 'choose'}
    <div class="choices">
      <button class="choice" data-autofocus disabled={busy} onclick={() => void existing()}>
        <FolderOpen size={22} />
        <strong>{t('workspace.attach.existing')}</strong>
        <span>{local ? t('workspace.attach.existing_hint_local') : t('workspace.attach.existing_hint_server', { server })}</span>
      </button>
      <button class="choice" disabled={busy} onclick={() => go('templates')}>
        <LayoutTemplate size={22} />
        <strong>{t('workspace.attach.from_template')}</strong>
        <span>{t('workspace.attach.from_template_hint')}</span>
      </button>
    </div>
  {:else if step === 'folder'}
    <form class="server-folder" onsubmit={(event) => event.preventDefault()}>
      <p class="hint">{local ? t('workspace.attach.folder_hint_local') : t('workspace.attach.server_hint', { server })}</p>
      <div class="group">
        <label for="{id}-path">{local ? t('workspace.attach.folder') : t('workspace.attach.server_folder', { server })}</label>
        <FolderField id="{id}-path" label={t('workspace.attach.pick_folder')} autofocus disabled={busy} placeholder={t('workspace.attach.folder_placeholder')} bind:value={path} />
      </div>
      {#if !local}<p class="hint note">{t('workspace.attach.server_note')}</p>{/if}
      <div class="actions">
        <button type="button" class="btn primary" disabled={!canAttach} onclick={attach}><FolderInput size={14} />{t('workspace.attach.submit')}</button>
      </div>
    </form>
  {:else if step === 'templates'}
    <div class="list">
      <FolderTemplateList {vault} onchoose={choose} />
    </div>
  {:else if fill && template}
    <form class="params" onsubmit={(event) => event.preventDefault()}>
      <TemplateForm {fill} disabled={busy} />
      <div class="group">
        <label for="{id}-target">{t('workspace.attach.target')}</label>
        <FolderField id="{id}-target" label={t('workspace.attach.pick_target')} disabled={busy} placeholder={template.default_target_path ? t('foldertemplate.fill.target_default', { path: template.default_target_path }) : t('workspace.attach.target_placeholder')} bind:value={target} />
      </div>
      {#if !local}<p class="hint">{t('workspace.attach.target_hint_server')}</p>{/if}
      <footer>
        <button type="button" class="btn subtle" disabled={busy} onclick={onclose}>{t('common.cancel')}</button>
        <button type="button" class="btn primary" disabled={!canGenerate} onclick={generate}>{t(busy ? 'foldertemplate.generate.working' : 'foldertemplate.generate.submit')}</button>
      </footer>
    </form>
  {/if}

  {#if failure}
    <p class="form-failure failure" role="alert">{failure}</p>
  {/if}
</CompactDialog>

<style>
  .choices {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 0.75rem;
    padding: 1rem;
  }
  .choice {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: 0.4rem;
    padding: 0.9rem;
    background: var(--bg-base);
    border: 1px solid var(--border);
    border-radius: 8px;
    color: var(--text-secondary);
    text-align: left;
    cursor: pointer;
  }
  .choice:hover:not(:disabled) {
    border-color: var(--accent);
    color: var(--text-primary);
  }
  .choice strong {
    color: var(--text-primary);
    font-size: 0.85rem;
  }
  .choice span {
    color: var(--text-faint);
    font-size: 0.72rem;
  }
  .server-folder,
  .params {
    display: flex;
    flex-direction: column;
    gap: 0.7rem;
    padding: 0.9rem;
  }
  .server-folder {
    gap: 0.75rem;
    padding: 1rem;
  }
  .hint {
    margin: 0;
    color: var(--text-muted);
    font-size: 0.85rem;
  }
  .note,
  .params .hint {
    font-size: 0.75rem;
  }
  .group {
    display: flex;
    flex-direction: column;
    gap: 0.3rem;
  }
  .actions {
    display: flex;
    justify-content: flex-end;
  }
  .list {
    display: flex;
    flex-direction: column;
    gap: 0.35rem;
    padding: 0.6rem;
  }
  .failure {
    margin: 0 0.9rem 0.9rem;
  }
</style>
