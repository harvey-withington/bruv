<script lang="ts">
  import { t } from '../../lib/i18n'
  import { providerTermsKeys } from '../../lib/llm/terms'

  // Settings, AI: what agents run on (decision 0011). They run on the AI
  // accounts' API keys. Running them through a CLI instead, on its
  // subscription, is shown but can't be chosen yet: UNCLI can't run a
  // turn with no chat open. It stays in sight, with the warning it will
  // carry, so the choice is known before it can be made.
  const id = $props.id()
  const terms = providerTermsKeys()
</script>

<div class="settings-field">
  <label class="field-label" for="{id}-agents">{t('agents.engine.label')}</label>
  <select id="{id}-agents" value="api" disabled>
    <option value="api">{t('agents.engine.api')}</option>
    <option value="uncli" disabled>{t('agents.engine.uncli')}</option>
  </select>
  <span class="field-hint">{t('agents.engine.unavailable')}</span>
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
