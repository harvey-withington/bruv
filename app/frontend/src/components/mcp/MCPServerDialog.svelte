<script lang="ts">
  import { untrack } from 'svelte'
  import type { MCPServerView } from '../../lib/api/contract.gen'
  import { t } from '../../lib/i18n'
  import type { MCPServerList } from '../../lib/mcp/servers.svelte'
  import { argsOf, argsText, blankSpec, cleaned, commandLine, specProblem } from '../../lib/mcp/spec'
  import { errorMessage } from '../../lib/toast.svelte'
  import ChipsField from '../ChipsField.svelte'
  import Dialog from '../Dialog.svelte'
  import SecretField from '../SecretField.svelte'
  import Spinner from '../Spinner.svelte'
  import Toggle from '../Toggle.svelte'

  // Adding an MCP server, or changing one. The settings go in the vault;
  // the values of its environment variables never do: each is kept in
  // this machine's keychain, is never shown again, and is sent only when
  // one has been typed. Saving approves the command, as it is shown, to
  // run on this machine.
  interface Props {
    list: MCPServerList
    /** The server being changed; absent for a new one. */
    server?: MCPServerView
    onclose: () => void
  }
  let { list, server, onclose }: Props = $props()

  const id = $props.id()
  let spec = $state(untrack(() => (server ? { ...server.spec } : blankSpec())))
  let args = $state(untrack(() => argsText(server?.spec.args)))
  let values = $state<Record<string, string>>({})
  let busy = $state(false)
  let failure = $state('')

  const taken = $derived(list.servers.map((each) => each.spec.name).filter((name) => name !== server?.spec.name))
  const next = $derived(cleaned({ ...spec, args: argsOf(args) }))
  const problem = $derived(specProblem(next, taken))
  const variables = $derived(next.env_names ?? [])
  const kept = (name: string): boolean => server?.secrets[name] === true

  function setVariables(names: string[]): void {
    spec.env_names = names
  }

  async function save(): Promise<void> {
    if (busy || problem) return
    busy = true
    failure = ''
    try {
      await list.save(next, server === undefined)
      await list.saveSecrets(next.name, Object.fromEntries(variables.map((name) => [name, values[name] ?? ''])))
      onclose()
    } catch (error) {
      failure = t('mcp.error.save', { error: errorMessage(error) })
    } finally {
      busy = false
    }
  }

  async function forget(name: string): Promise<void> {
    busy = true
    failure = ''
    try {
      await list.clearSecret(next.name, name)
    } catch (error) {
      failure = t('mcp.error.secret', { error: errorMessage(error) })
    } finally {
      busy = false
    }
  }
</script>

<Dialog title={t(server ? 'mcp.edit_title' : 'mcp.add_title')} size="medium" {onclose} onenter={(event) => (event.target instanceof HTMLTextAreaElement ? false : void save())}>
  <div class="form">
    <label class="form-label" for="{id}-name">{t('mcp.name')}</label>
    <input id="{id}-name" class="field" type="text" autocomplete="off" spellcheck="false" disabled={server !== undefined} placeholder={t('mcp.name_placeholder')} bind:value={spec.name} data-autofocus />
    <p class="form-hint">{t(server ? 'mcp.name_fixed' : 'mcp.name_hint')}</p>

    <label class="form-label" for="{id}-description">{t('mcp.description')}</label>
    <input id="{id}-description" class="field" type="text" autocomplete="off" bind:value={spec.description} />

    <label class="form-label" for="{id}-command">{t('mcp.command')}</label>
    <input id="{id}-command" class="field mono" type="text" autocomplete="off" spellcheck="false" placeholder={t('mcp.command_placeholder')} bind:value={spec.command} />

    <label class="form-label" for="{id}-args">{t('mcp.args')}</label>
    <textarea id="{id}-args" class="field mono" rows="3" autocomplete="off" spellcheck="false" bind:value={args}></textarea>
    <p class="form-hint">{t('mcp.args_hint')}</p>

    <span class="form-label">{t('mcp.env_names')}</span>
    <ChipsField values={spec.env_names ?? []} label={t('mcp.env_add')} placeholder={t('mcp.env_placeholder')} onchange={setVariables} />
    <p class="form-hint">{t('mcp.env_hint')}</p>
    {#if variables.length > 0 && !list.secretsAvailable}
      <p class="form-warning" role="note">{t('mcp.secrets_unavailable')}</p>
    {/if}
    {#each variables as name (name)}
      <label class="form-label mono" for="{id}-secret-{name}">{name}</label>
      <SecretField id="{id}-secret-{name}" placeholder={t(kept(name) ? 'mcp.secret_replace' : 'mcp.secret_placeholder')} bind:value={values[name]} />
      <p class="form-hint secret-state">
        <span>{t(kept(name) ? 'mcp.secret_set' : 'mcp.secret_none')}</span>
        <button class="btn" type="button" disabled={!kept(name) || busy} title={t(kept(name) ? 'mcp.secret_forget_hint' : 'mcp.secret_none')} aria-label={t('mcp.secret_forget_named', { name })} onclick={() => void forget(name)}>{t('mcp.secret_forget')}</button>
      </p>
    {/each}

    <div class="enabled">
      <Toggle checked={spec.enabled} label={t('mcp.enabled')} text={t('mcp.enabled')} onchange={(enabled) => (spec.enabled = enabled)} />
    </div>

    {#if commandLine(next)}
      <p class="form-warning" role="note">{t('mcp.save_approves')}<code>{commandLine(next)}</code></p>
    {/if}
    {#if failure}<p class="form-failure" role="alert">{failure}</p>{/if}
  </div>
  {#snippet footer()}
    {#if problem}<span class="form-hint problem">{t(problem)}</span>{/if}
    <button class="btn" type="button" onclick={onclose}>{t('common.cancel')}</button>
    <button class="btn primary" type="button" disabled={busy || problem !== ''} onclick={() => void save()}>
      {#if busy}<Spinner />{/if}{t(server ? 'common.save' : 'mcp.add')}
    </button>
  {/snippet}
</Dialog>

<style>
  .mono {
    font-family: var(--font-mono);
    font-size: var(--text-sm);
  }
  .secret-state {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: var(--space-2);
  }
  .enabled {
    margin-top: var(--space-2);
  }
  .form-warning {
    display: grid;
    gap: var(--space-1);
    margin-top: var(--space-2);
  }
  code {
    overflow-wrap: anywhere;
    font-family: var(--font-mono);
  }
  .problem {
    margin-right: auto;
  }
</style>
