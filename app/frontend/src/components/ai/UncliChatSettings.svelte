<script lang="ts">
  import type { ShellApi, UIPreferences, UncliProvider } from '../../lib/api/contract.gen'
  import { parseRunsOn, runsOnGroups, runsOnValue } from '../../lib/chat/uncli'
  import { t } from '../../lib/i18n'
  import { errorMessage } from '../../lib/toast.svelte'

  // Settings, AI: what this device's card and project chats run on
  // (decision 0011). BRUV's own engine, on the accounts above, or a CLI
  // on this computer through UNCLI, and then which CLI and model new
  // chats open on. The device's own, so saved with its other settings;
  // a browser has none, and says so.
  interface Props {
    /** The device's settings as the dialog has them; null in a browser. */
    ui: UIPreferences | null
    shell: ShellApi | null
  }
  let { ui, shell }: Props = $props()

  const id = $props.id()
  let providers = $state<UncliProvider[] | null>(null)
  let error = $state('')
  const uncli = $derived(ui?.chat_engine === 'uncli')
  const groups = $derived(runsOnGroups(providers ?? [], t))

  // The CLIs are read once UNCLI is chosen: checking their sign-in takes a moment.
  $effect(() => {
    if (!uncli || !shell || providers) return
    shell.listLocalUncliProviders().then(
      (list) => (providers = list),
      (e: unknown) => (error = t('uncli.error.providers', { error: errorMessage(e) })),
    )
  })

  function chooseRunsOn(value: string): void {
    if (ui) ui.uncli_runs_on = parseRunsOn(value)
  }
</script>

<div class="settings-field">
  <label class="field-label" for="{id}-engine">{t('uncli.engine.label')}</label>
  {#if ui}
    <select id="{id}-engine" bind:value={ui.chat_engine}>
      <option value="builtin">{t('uncli.engine.builtin')}</option>
      <option value="uncli">{t('uncli.engine.uncli')}</option>
    </select>
  {:else}
    <select id="{id}-engine" disabled><option>{t('uncli.engine.builtin')}</option></select>
    <span class="field-hint">{t('settings.desktop_only')}</span>
  {/if}
  <span class="field-hint">{t(uncli ? 'uncli.engine.uncli_hint' : 'uncli.engine.builtin_hint')}</span>
</div>

{#if ui && uncli}
  <div class="settings-field">
    <label class="field-label" for="{id}-runs-on">{t('uncli.runs_on.label')}</label>
    {#if error}
      <span class="field-hint error" role="alert">{error}</span>
    {:else if !providers}
      <span class="field-hint">{t('common.loading')}</span>
    {:else if providers.length === 0}
      <span class="field-hint">{t('uncli.runs_on.none')}</span>
    {:else}
      <select id="{id}-runs-on" value={runsOnValue(ui.uncli_runs_on)} onchange={(e) => chooseRunsOn(e.currentTarget.value)}>
        <option value="">{t('uncli.runs_on.default')}</option>
        {#each groups as group (group.label)}
          <optgroup label={group.label}>
            {#each group.options as option (option.value)}
              <option value={option.value} disabled={option.disabled}>{option.label}</option>
            {/each}
          </optgroup>
        {/each}
      </select>
    {/if}
    <span class="field-hint">{t('uncli.runs_on.hint')}</span>
  </div>
{/if}

<style>
  .error {
    color: var(--danger);
  }
</style>
