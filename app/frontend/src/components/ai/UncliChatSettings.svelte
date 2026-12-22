<script lang="ts">
  import type { LocalUncli, ShellApi, UIPreferences, UncliProvider } from '../../lib/api/contract.gen'
  import { t } from '../../lib/i18n'
  import { errorMessage } from '../../lib/toast.svelte'
  import RunsOnSelect from './RunsOnSelect.svelte'
  import UncliCliList from './UncliCliList.svelte'

  // Settings, AI, CLI providers: what this device's card and project chats
  // run on (decision 0011). BRUV's own engine, on the API providers; a CLI
  // on this computer through UNCLI, then its CLIs, each ready or set up
  // from here, and which one and model new chats open on; or the CLIs of
  // the server the window shows, as a phone's, set below with the server's
  // settings. The device's own, saved with its other settings. A phone or
  // browser has no CLI of its own, and says it chats through the server's
  // (ServerUncliSettings).
  interface Props {
    /** The device's settings as the dialog has them; null in a browser. */
    ui: UIPreferences | null
    shell: ShellApi | null
    /** Whether the server shares its CLIs, as the dialog has its settings; null when they can't be read. */
    serverShares: boolean | null
  }
  let { ui, shell, serverShares }: Props = $props()

  const id = $props.id()
  let providers = $state<UncliProvider[] | null>(null)
  let local = $state<LocalUncli | null>(null)
  let error = $state('')
  const engine = $derived(ui?.chat_engine ?? 'builtin')

  async function read(api: ShellApi): Promise<void> {
    try {
      const [status, list] = await Promise.all([api.getLocalUncli(), api.listLocalUncliProviders()])
      local = status
      providers = list
      error = ''
    } catch (e) {
      error = t('uncli.error.providers', { error: errorMessage(e) })
    }
  }

  // The CLIs are read once UNCLI is chosen: checking their sign-in takes a moment.
  $effect(() => {
    if (engine === 'uncli' && shell && !providers && !error) void read(shell)
  })
</script>

{#if ui}
  <div class="settings-field">
    <label class="field-label" for="{id}-engine">{t('uncli.engine.label')}</label>
    <select id="{id}-engine" bind:value={ui.chat_engine}>
      <option value="builtin">{t('uncli.engine.builtin')}</option>
      <option value="uncli">{t('uncli.engine.uncli')}</option>
      <option value="server">{t('uncli.engine.server')}</option>
    </select>
    <span class="field-hint">{t(`uncli.engine.${engine}_hint`)}</span>
    {#if engine === 'server' && serverShares === false}
      <span class="field-hint warning" role="note">{t('uncli.engine.server_not_shared')}</span>
    {/if}
  </div>
  {#if engine === 'uncli' && shell}
    <UncliCliList {providers} {error} reach={local?.ready ? local : null} unavailable={t('uncli.cli.not_running')} onchanged={() => void read(shell)} />
    {#if providers?.length}
      <RunsOnSelect {providers} value={ui.uncli_runs_on} onchange={(r) => (ui.uncli_runs_on = r)} />
    {/if}
  {/if}
{:else}
  <p class="field-hint">{t('uncli.engine.no_cli_here')}</p>
{/if}

<style>
  .warning {
    color: var(--warning);
  }
</style>
