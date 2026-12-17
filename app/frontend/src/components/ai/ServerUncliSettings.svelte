<script lang="ts">
  import type { LLMConfig, ServerApi, ServerUncli } from '../../lib/api/contract.gen'
  import { t } from '../../lib/i18n'
  import { errorMessage } from '../../lib/toast.svelte'

  // Settings, AI: what chats run on for the devices that have no CLI of
  // their own, phones and browsers (decision 0011). BRUV's own engine, or
  // the CLIs of the server's computer through its UNCLI, signed in with
  // that computer's accounts, which every paired device then uses. The
  // server's setting (LLMConfig.chat_engine), saved with the dialog.
  interface Props {
    /** The server's AI settings as the dialog has them. */
    llm: LLMConfig
    server: ServerApi
  }
  let { llm, server }: Props = $props()

  const id = $props.id()
  let status = $state<ServerUncli | null>(null)
  let error = $state('')
  const uncli = $derived(llm.chat_engine === 'uncli')

  // How the server's UNCLI stands is read once it is chosen.
  $effect(() => {
    if (!uncli || status) return
    server.getUncli().then(
      (s) => (status = s),
      (e: unknown) => (error = t('uncli.server.error', { error: errorMessage(e) })),
    )
  })

  const problem = $derived.by(() => {
    if (error) return error
    if (!status || status.ready) return ''
    if (status.reason === 'service_account') return t('uncli.server.service_account', { account: status.account ?? '' })
    return t('uncli.server.failed', { error: status.detail ?? '' })
  })
</script>

<div class="settings-field">
  <label class="field-label" for="{id}-server-engine">{t('uncli.server.label')}</label>
  <select id="{id}-server-engine" bind:value={llm.chat_engine}>
    <option value="builtin">{t('uncli.engine.builtin')}</option>
    <option value="uncli">{t('uncli.server.uncli')}</option>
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

<style>
  .warning {
    color: var(--warning);
  }
  .error {
    color: var(--danger);
  }
</style>
