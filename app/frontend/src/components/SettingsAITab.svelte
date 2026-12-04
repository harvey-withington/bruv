<script lang="ts">
  import { t } from '../lib/i18n'
  import { BUDGET_MAX, BUDGET_MIN } from '../lib/llm/account'
  import type { SettingsForm } from '../lib/settingsForm.svelte'

  // Settings, AI behaviour: what the AI may do with what it proposes, how
  // sure a suggestion must be, how long a reply may run, how long a chat
  // stays cached, and what it should know about you. Saved with the
  // dialog; the providers and models are on the AI models tab.
  interface Props {
    form: SettingsForm
  }
  let { form }: Props = $props()

  const id = $props.id()
  const llm = $derived(form.llm.draft)
  const max = BUDGET_MAX.toLocaleString()
</script>

{#if llm}
  <div class="form">
    <label class="form-label" for="{id}-mode">{t('llm.behaviour.mode')}</label>
    <select id="{id}-mode" class="field" bind:value={llm.ai_mode}>
      <option value="edit">{t('llm.behaviour.mode_edit')}</option>
      <option value="suggest">{t('llm.behaviour.mode_suggest')}</option>
      <option value="chat">{t('llm.behaviour.mode_chat')}</option>
    </select>

    <label class="form-label" for="{id}-confidence">{t('llm.behaviour.confidence')}</label>
    <select id="{id}-confidence" class="field" bind:value={llm.min_confidence}>
      <option value="">{t('llm.behaviour.confidence_any')}</option>
      <option value="low">{t('llm.behaviour.confidence_low')}</option>
      <option value="medium">{t('llm.behaviour.confidence_medium')}</option>
      <option value="high">{t('llm.behaviour.confidence_high')}</option>
    </select>
    <p class="form-hint">{t('llm.behaviour.confidence_hint')}</p>

    <label class="form-label" for="{id}-budget">{t('llm.behaviour.budget')}</label>
    <select id="{id}-budget" class="field" bind:value={llm.chat_budget_mode}>
      <option value="warn">{t('llm.behaviour.budget_warn')}</option>
      <option value="hard">{t('llm.behaviour.budget_hard')}</option>
      <option value="off">{t('llm.behaviour.budget_off')}</option>
    </select>
    <p class="form-hint">{t(`llm.behaviour.budget_hint.${llm.chat_budget_mode}`, { max })}</p>

    <label class="form-label" for="{id}-tokens">{t('llm.behaviour.budget_tokens')}</label>
    <input id="{id}-tokens" class="field short" type="number" min={BUDGET_MIN} max={BUDGET_MAX} step="1000" disabled={llm.chat_budget_mode === 'off'} bind:value={llm.chat_budget_tokens} />
    <p class="form-hint">{t(llm.chat_budget_mode === 'off' ? 'llm.behaviour.budget_tokens_off' : 'llm.behaviour.budget_tokens_hint', { min: BUDGET_MIN.toLocaleString(), max })}</p>

    <label class="form-label" for="{id}-cache">{t('llm.behaviour.cache')}</label>
    <select id="{id}-cache" class="field" bind:value={llm.prompt_cache}>
      <option value="5m">{t('llm.behaviour.cache_short')}</option>
      <option value="1h">{t('llm.behaviour.cache_long')}</option>
    </select>
    <p class="form-hint">{t(llm.prompt_cache === '1h' ? 'llm.behaviour.cache_long_hint' : 'llm.behaviour.cache_short_hint')}</p>
    <p class="form-hint">{t('llm.behaviour.cache_scope')}</p>

    <label class="form-label" for="{id}-context">{t('llm.behaviour.context')}</label>
    <textarea id="{id}-context" class="field" rows="4" placeholder={t('llm.behaviour.context_placeholder')} bind:value={llm.context}></textarea>
  </div>
{/if}

<style>
  .short {
    max-width: 10rem;
  }
  textarea {
    resize: vertical;
  }
</style>
