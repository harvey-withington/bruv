<script lang="ts">
  import type { LLMConfig } from '../../lib/api/contract.gen'
  import { t } from '../../lib/i18n'
  import { providerTermsKeys } from '../../lib/llm/terms'

  // Settings, AI: whether agents may run on a CLI (decision 0011). Each
  // agent chooses its model on its card; allowed here, the server's CLIs
  // are among the choices, each run one unattended turn on the CLI's
  // subscription, which is why the warning and the providers' terms stay
  // beside the choice. The server's setting (LLMConfig.agents_on_cli).
  interface Props {
    llm: LLMConfig
  }
  let { llm }: Props = $props()

  const id = $props.id()
  const terms = providerTermsKeys()
</script>

<div class="settings-field">
  <label class="field-label" for="{id}-agents">{t('agents.engine.label')}</label>
  <select id="{id}-agents" value={llm.agents_on_cli ? 'cli' : 'api'} onchange={(event) => (llm.agents_on_cli = event.currentTarget.value === 'cli')}>
    <option value="api">{t('agents.engine.api')}</option>
    <option value="cli">{t('agents.engine.uncli')}</option>
  </select>
  <span class="field-hint">{t(llm.agents_on_cli ? 'agents.engine.hint_cli' : 'agents.engine.hint_api')}</span>
  <span class="field-hint warning" role="note">{t('agents.engine.warning')}</span>
  {#each terms as key (key)}
    <span class="field-hint">{t(key)}</span>
  {/each}
</div>

<style>
  .warning {
    color: var(--warning);
  }
</style>
