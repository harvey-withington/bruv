<script lang="ts">
  import { t } from '../lib/i18n'
  import { BUDGET_MAX, BUDGET_MIN } from '../lib/llm/account'
  import type { SettingsForm } from '../lib/settingsForm.svelte'
  import { session } from '../lib/session.svelte'
  import { allVisible, type FieldVisible } from '../lib/settingsSearch'
  import { agentsSummary, anyOnCli, behaviourSummary, clisSummary } from '../lib/settingsSummary'
  import SettingsFold from './SettingsFold.svelte'
  import AgentEngineSettings from './ai/AgentEngineSettings.svelte'
  import AIModelsPanel from './ai/AIModelsPanel.svelte'
  import ServerUncliSettings from './ai/ServerUncliSettings.svelte'
  import UncliChatSettings from './ai/UncliChatSettings.svelte'

  // Settings, AI: what API keys give (1.0's providers and their models,
  // which model serves each task, the routers), and the CLI providers (in
  // the desktop app, what its own chats run on; then what phones and
  // browsers chat on through the server), which come first once chats run
  // on one; then what agents run on, and how the AI behaves. All of it is
  // saved with the dialog.
  interface Props {
    form: SettingsForm
    /** Which fields the dialog's search leaves on show. */
    visible?: FieldVisible
  }
  let { form, visible = allVisible }: Props = $props()

  const id = $props.id()
  const llm = $derived(form.llm.draft)
  const max = BUDGET_MAX.toLocaleString()
  const chats = $derived(clisSummary(form.ui.draft, llm, session.localPlace, session.serverPlace))
  const cliChats = $derived(anyOnCli(form.ui.draft, llm) ? chats : '')
  // As saved, so the section being changed stays where it is.
  const clisFirst = $derived(anyOnCli(form.ui.loaded, form.llm.loaded))
  const BEHAVIOUR = ['ai_mode', 'min_confidence', 'chat_budget', 'prompt_cache', 'context']
</script>

{#snippet clis()}
  {#if visible('chat_engine')}
    <SettingsFold id="clis" title={t('uncli.section')} summary={chats}>
      <p class="field-hint">{t('uncli.section_hint')}</p>
      {#if form.shell && form.ui.draft}
        <UncliChatSettings bind:ui={form.ui.draft} shell={form.shell} serverShares={llm ? llm.chat_engine === 'uncli' : null} />
      {/if}
      {#if form.llm.draft}
        <div class="field-subsection-label">{t('uncli.server.section')}</div>
        <ServerUncliSettings bind:llm={form.llm.draft} saved={form.llm.loaded} server={form.server} reach={{ url: `${session.serverUrl}/uncli`, token: session.token }} />
      {/if}
    </SettingsFold>
  {/if}
{/snippet}

{#if clisFirst}{@render clis()}{/if}
<AIModelsPanel llm={form.ai} {visible} {cliChats} />
{#if !clisFirst}{@render clis()}{/if}

{#if llm && visible('agent_engine')}
  <SettingsFold id="agents" title={t('agents.engine.section')} summary={agentsSummary(llm)}>
    <AgentEngineSettings {llm} />
  </SettingsFold>
{/if}

{#if llm && BEHAVIOUR.some(visible)}
  <SettingsFold id="behaviour" title={t('llm.behaviour.title')} summary={behaviourSummary(llm)}>
    {#if visible('ai_mode')}
      <div class="settings-field">
        <label class="field-label" for="{id}-mode">{t('llm.behaviour.mode')}</label>
        <select id="{id}-mode" bind:value={llm.ai_mode}>
          <option value="edit">{t('llm.behaviour.mode_edit')}</option>
          <option value="suggest">{t('llm.behaviour.mode_suggest')}</option>
          <option value="chat">{t('llm.behaviour.mode_chat')}</option>
        </select>
      </div>
    {/if}

    {#if visible('min_confidence')}
      <div class="settings-field">
        <label class="field-label" for="{id}-confidence">{t('llm.behaviour.confidence')}</label>
        <select id="{id}-confidence" bind:value={llm.min_confidence}>
          <option value="">{t('llm.behaviour.confidence_any')}</option>
          <option value="low">{t('llm.behaviour.confidence_low')}</option>
          <option value="medium">{t('llm.behaviour.confidence_medium')}</option>
          <option value="high">{t('llm.behaviour.confidence_high')}</option>
        </select>
        <span class="field-hint">{t('llm.behaviour.confidence_hint')}</span>
      </div>
    {/if}

    {#if visible('chat_budget')}
      <div class="settings-field">
        <label class="field-label" for="{id}-budget">{t('llm.behaviour.budget')}</label>
        <select id="{id}-budget" bind:value={llm.chat_budget_mode}>
          <option value="warn">{t('llm.behaviour.budget_warn')}</option>
          <option value="hard">{t('llm.behaviour.budget_hard')}</option>
          <option value="off">{t('llm.behaviour.budget_off')}</option>
        </select>
      </div>
      <!-- Shown while there is no budget, so it is plain what choosing one sets. -->
      <div class="settings-field">
        <label class="field-label" for="{id}-tokens">{t('llm.behaviour.budget_tokens')}</label>
        <input id="{id}-tokens" type="number" min={BUDGET_MIN} max={BUDGET_MAX} step="1000" disabled={llm.chat_budget_mode === 'off'} bind:value={llm.chat_budget_tokens} />
        {#if llm.chat_budget_mode === 'off'}<span class="field-hint">{t('llm.behaviour.budget_tokens_off')}</span>{/if}
      </div>
      <span class="field-hint">{t(`llm.behaviour.budget_hint.${llm.chat_budget_mode}`, { max })}</span>
      {#if cliChats}<span class="field-hint">{t('llm.behaviour.not_cli')}</span>{/if}
    {/if}

    {#if visible('prompt_cache')}
      <div class="settings-field">
        <label class="field-label" for="{id}-cache">{t('llm.behaviour.cache')}</label>
        <select id="{id}-cache" bind:value={llm.prompt_cache}>
          <option value="5m">{t('llm.behaviour.cache_short')}</option>
          <option value="1h">{t('llm.behaviour.cache_long')}</option>
        </select>
        <span class="field-hint">{t(llm.prompt_cache === '1h' ? 'llm.behaviour.cache_long_hint' : 'llm.behaviour.cache_short_hint')}</span>
        <span class="field-hint">{t('llm.behaviour.cache_scope')}</span>
        {#if cliChats}<span class="field-hint">{t('llm.behaviour.not_cli')}</span>{/if}
      </div>
    {/if}

    {#if visible('context')}
      <div class="settings-field">
        <label class="field-label" for="{id}-context">{t('llm.behaviour.context')}</label>
        <textarea id="{id}-context" rows="4" placeholder={t('llm.behaviour.context_placeholder')} bind:value={llm.context}></textarea>
      </div>
    {/if}
  </SettingsFold>
{/if}
