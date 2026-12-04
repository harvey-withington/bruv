<script lang="ts">
  import { onMount } from 'svelte'
  import type { WorkspacePublishReport } from '../../lib/api/contract.gen'
  import { formatSize } from '../../lib/files'
  import { t } from '../../lib/i18n'
  import { errorMessage } from '../../lib/toast.svelte'
  import type { VaultStore } from '../../lib/vault.svelte'
  import { publishPlan } from '../../lib/workspace/publish'
  import Dialog from '../Dialog.svelte'
  import LoadError from '../LoadError.svelte'

  // Before a workspace is published: what the machine holding its folder
  // found there, and what publishing would do to it. Nothing is written
  // until Publish; where it can't be done the button stays, disabled,
  // under the reason.
  interface Props {
    vault: VaultStore
    projectId: string
    onclose: () => void
  }
  let { vault, projectId, onclose }: Props = $props()

  let report = $state<WorkspacePublishReport | null>(null)
  let failure = $state('')
  let busy = $state(false)
  const plan = $derived(report ? publishPlan(report) : null)

  async function load(): Promise<void> {
    failure = ''
    try {
      report = await vault.workspaces.publishReport(projectId)
    } catch (error) {
      failure = errorMessage(error)
    }
  }
  onMount(() => void load())

  async function publish(): Promise<void> {
    if (!plan?.allowed || busy) return
    busy = true
    const started = await vault.workspaces.update({ published: true }, 'workspace.publish.error')
    busy = false
    if (started) onclose()
  }

  function onenter(event: KeyboardEvent): boolean | void {
    if (!(event.ctrlKey || event.metaKey)) return false
    void publish()
  }
</script>

<Dialog title={t('workspace.publish.title')} size="small" {onclose} {onenter}>
  {#if failure}
    <LoadError message={t('workspace.publish.report_error', { error: failure })} onretry={() => void load()} />
  {:else if !report || !plan}
    <p class="form-hint" role="status">{t('workspace.publish.inspecting')}</p>
  {:else}
    <p class="intro">{t('workspace.publish.intro')}</p>
    <dl>
      <dt>{t('workspace.details.folder')}</dt>
      <dd class="path">{report.path}</dd>
      <dt>{t('workspace.publish.git')}</dt>
      <dd>{report.git_available ? report.git_version || t('workspace.publish.git_found') : t('workspace.publish.git_missing')}</dd>
      <dt>{t('workspace.publish.repository')}</dt>
      <dd>{report.is_repo ? t('workspace.publish.repository_yes', { branch: report.branch || t('workspace.publish.no_branch') }) : t('workspace.publish.repository_no')}</dd>
      <dt>{t('workspace.publish.contents')}</dt>
      <dd>{t(report.truncated ? 'workspace.publish.contents_many' : 'workspace.publish.contents_count', { files: report.files, size: formatSize(report.bytes) })}</dd>
      <dt>{t('workspace.publish.gitignore')}</dt>
      <dd>{t(report.has_gitignore ? 'workspace.publish.gitignore_yes' : 'workspace.publish.gitignore_no')}</dd>
    </dl>
    {#if plan.allowed}
      <p class="form-warning">{t(plan.line.key, plan.line.params)}</p>
    {:else}
      <p class="form-failure" role="alert">{t(plan.line.key, plan.line.params)}</p>
    {/if}
  {/if}
  {#snippet footer()}
    <button class="btn" onclick={onclose}>{t('common.cancel')}</button>
    <button class="btn primary" disabled={!plan?.allowed || busy} onclick={() => void publish()}>{t('workspace.publish.submit')}</button>
  {/snippet}
</Dialog>

<style>
  .intro {
    margin: 0 0 var(--space-3);
  }
  dl {
    display: grid;
    grid-template-columns: auto 1fr;
    gap: var(--space-1) var(--space-3);
    margin: 0 0 var(--space-3);
    font-size: var(--text-sm);
  }
  dt {
    color: var(--text-muted);
  }
  dd {
    min-width: 0;
    margin: 0;
    overflow-wrap: anywhere;
  }
  .path {
    font-family: var(--font-mono);
  }
</style>
