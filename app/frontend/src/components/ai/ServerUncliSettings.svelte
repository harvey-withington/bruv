<script lang="ts">
  import { untrack } from 'svelte'
  import type { LLMConfig, ServerApi, ServerUncli, UncliProvider } from '../../lib/api/contract.gen'
  import type { UncliReach } from '../../lib/chat/engine.svelte'
  import { t } from '../../lib/i18n'
  import { session } from '../../lib/session.svelte'
  import { errorMessage } from '../../lib/toast.svelte'
  import RunsOnSelect from './RunsOnSelect.svelte'
  import UncliCliList from './UncliCliList.svelte'

  // Settings, AI, CLI providers: what chats run on for the devices that
  // have no CLI of their own, phones and browsers (decision 0011). BRUV's
  // own engine, or the CLIs of the server's computer through its UNCLI,
  // signed in with that computer's accounts, which every paired device
  // then uses: then those CLIs, each ready or set up from here, and which
  // one and model new chats open on. The server's settings
  // (LLMConfig.chat_engine, uncli_runs_on), saved with the dialog.
  interface Props {
    /** The server's AI settings as the dialog has them. */
    llm: LLMConfig
    /** The same, as last saved: once the choice is saved, the server lets this device in. */
    saved: LLMConfig | null
    server: ServerApi
    /** Where this device reaches the server's UNCLI. */
    reach: UncliReach
  }
  let { llm, saved, server, reach }: Props = $props()

  const id = $props.id()
  let status = $state<ServerUncli | null>(null)
  let providers = $state<UncliProvider[] | null>(null)
  let error = $state('')
  let listError = $state('')
  const uncli = $derived(llm.chat_engine === 'uncli')

  async function readStatus(): Promise<void> {
    try {
      status = await server.getUncli()
      error = ''
    } catch (e) {
      error = t('uncli.server.error', { error: errorMessage(e) })
    }
  }

  async function readProviders(): Promise<void> {
    try {
      providers = await server.listUncliProviders()
      listError = ''
    } catch (e) {
      listError = t('uncli.error.providers', { computer: session.serverPlace, error: errorMessage(e) })
    }
  }

  // How the server's UNCLI stands, and its CLIs, are read once it is
  // chosen; how it stands again once the choice is saved, which opens it
  // to this device.
  $effect(() => {
    if (uncli && !status && !error) void readStatus().then(readProviders)
  })
  $effect(() => {
    const engine = saved?.chat_engine
    untrack(() => {
      if (engine && status && status.offered !== (engine === 'uncli')) void readStatus()
    })
  })

  const problem = $derived.by(() => {
    if (error) return error
    if (!status || status.ready) return ''
    if (status.reason === 'service_account') return t('uncli.server.service_account', { account: status.account ?? '' })
    return t('uncli.server.failed', { error: status.detail ?? '' })
  })
  // Set up reaches the server's UNCLI, which lets a device in only once the choice is saved.
  const setupReach = $derived(status?.ready && status.offered ? reach : null)
</script>

<div class="settings-field">
  <label class="field-label" for="{id}-server-engine">{t('uncli.server.label')}</label>
  <select id="{id}-server-engine" bind:value={llm.chat_engine}>
    <option value="builtin">{t('uncli.engine.builtin')}</option>
    <option value="uncli">{t('uncli.on', { computer: session.serverPlace })}</option>
  </select>
  {#if uncli}
    <span class="field-hint warning" role="note">{t('uncli.server.warning')}</span>
    {#if problem}
      <span class="field-hint error" role="alert">{problem}</span>
    {/if}
  {:else}
    <span class="field-hint">{t('uncli.server.builtin_hint')}</span>
  {/if}
</div>

{#if uncli && status?.ready}
  <UncliCliList {providers} computer={session.serverPlace} error={listError} reach={setupReach} unavailable={t('uncli.cli.save_first')} onchanged={() => void readProviders()} />
  {#if providers?.length}
    <RunsOnSelect {providers} value={llm.uncli_runs_on} onchange={(r) => (llm.uncli_runs_on = r)} />
  {/if}
{/if}

<style>
  .warning {
    color: var(--warning);
  }
  .error {
    color: var(--danger);
  }
</style>
