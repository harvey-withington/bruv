<script lang="ts">
  import type { UncliProvider } from '../../lib/api/contract.gen'
  import { parseRunsOn, runsOnGroups, runsOnValue, type UncliChatChoice } from '../../lib/chat/uncli'
  import { t } from '../../lib/i18n'

  // The CLI and model new UNCLI chats open on, for card chats and for
  // project chats (which are the same as card chats unless chosen), a
  // group per CLI (a CLI that can't run now is listed, disabled, with
  // why): this device's choice, or the server's for the devices that chat
  // through it. Then whether chats that a restart cut off carry on by
  // themselves, which costs a turn each. `choice` is the settings' working copy, changed in place.
  interface Props {
    providers: UncliProvider[]
    choice: UncliChatChoice
  }
  let { providers, choice = $bindable() }: Props = $props()

  const id = $props.id()
  const groups = $derived(runsOnGroups(providers, t))
</script>

{#snippet clis()}
  {#each groups as group (group.label)}
    <optgroup label={group.label}>
      {#each group.options as option (option.value)}
        <option value={option.value} disabled={option.disabled}>{option.label}</option>
      {/each}
    </optgroup>
  {/each}
{/snippet}

<div class="settings-field">
  <label class="field-label" for="{id}-card">{t('uncli.runs_on.card')}</label>
  <select id="{id}-card" value={runsOnValue(choice.uncli_runs_on)} onchange={(e) => (choice.uncli_runs_on = parseRunsOn(e.currentTarget.value))}>
    <option value="">{t('uncli.runs_on.default')}</option>
    {@render clis()}
  </select>
</div>
<div class="settings-field">
  <label class="field-label" for="{id}-project">{t('uncli.runs_on.project')}</label>
  <select id="{id}-project" value={runsOnValue(choice.uncli_project_runs_on)} onchange={(e) => (choice.uncli_project_runs_on = parseRunsOn(e.currentTarget.value))}>
    <option value="">{t('uncli.runs_on.same')}</option>
    {@render clis()}
  </select>
  <span class="field-hint">{t('uncli.runs_on.hint')}</span>
  <span class="field-hint">{t('uncli.runs_on.project_hint')}</span>
</div>
<label class="settings-field toggle-field">
  <span class="field-label">{t('uncli.carry_on')}</span>
  <input type="checkbox" aria-describedby="{id}-carry-on" bind:checked={choice.uncli_carry_on} />
</label>
<span class="field-hint" id="{id}-carry-on">{t('uncli.carry_on_hint')}</span>
