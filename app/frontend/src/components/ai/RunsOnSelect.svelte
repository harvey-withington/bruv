<script lang="ts">
  import type { UncliProvider, UncliRunsOn } from '../../lib/api/contract.gen'
  import { parseRunsOn, runsOnGroups, runsOnValue } from '../../lib/chat/uncli'
  import { t } from '../../lib/i18n'

  // The CLI and model new UNCLI chats open on, a group per CLI (a CLI
  // that can't run now is listed, disabled, with why): this device's
  // choice, or the server's for the devices that chat through it.
  interface Props {
    providers: UncliProvider[]
    value: UncliRunsOn | null | undefined
    onchange: (runsOn: UncliRunsOn) => void
  }
  let { providers, value, onchange }: Props = $props()

  const id = $props.id()
  const groups = $derived(runsOnGroups(providers, t))
</script>

<div class="settings-field">
  <label class="field-label" for="{id}-runs-on">{t('uncli.runs_on.label')}</label>
  <select id="{id}-runs-on" value={runsOnValue(value)} onchange={(e) => onchange(parseRunsOn(e.currentTarget.value))}>
    <option value="">{t('uncli.runs_on.default')}</option>
    {#each groups as group (group.label)}
      <optgroup label={group.label}>
        {#each group.options as option (option.value)}
          <option value={option.value} disabled={option.disabled}>{option.label}</option>
        {/each}
      </optgroup>
    {/each}
  </select>
  <span class="field-hint">{t('uncli.runs_on.hint')}</span>
</div>
