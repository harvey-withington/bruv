<script lang="ts">
  import { t } from '../../lib/i18n'
  import type { LLMSettings } from '../../lib/llm/settings.svelte'
  import { allVisible, type FieldVisible } from '../../lib/settingsSearch'
  import { providersSummary, routersSummary, useForSummary } from '../../lib/settingsSummary'
  import SettingsFold from '../SettingsFold.svelte'
  import LLMProviders from './LLMProviders.svelte'
  import LLMRouters from './LLMRouters.svelte'
  import LLMTaskTable from './LLMTaskTable.svelte'

  // Settings, AI: the providers and their models, which model serves each
  // kind of work, and the routers, as 1.0's AI tab opens. They are the
  // settings' working copy (lib/llm/settings.svelte), saved with the
  // dialog. Each section folds to how it is set. All three are for API
  // keys: chats on a CLI have their own settings (cliChats).
  interface Props {
    llm: LLMSettings
    /** Which sections the dialog's search leaves on show. */
    visible?: FieldVisible
    /** What chats run on, in words, when any run on a CLI. */
    cliChats?: string
  }
  let { llm, visible = allVisible, cliChats = '' }: Props = $props()
</script>

{#if visible('accounts')}
  <SettingsFold id="providers" title={t('llm.provider.title')} summary={providersSummary(llm)}>
    {#if llm.status?.key_storage === 'file'}
      <p class="field-hint">{t('llm.provider.keys_in_file')}</p>
    {/if}
    <LLMProviders {llm} />
  </SettingsFold>
{/if}

{#if visible('use_for')}
  <SettingsFold id="use_for" title={t('llm.use.title')} summary={useForSummary(llm, cliChats !== '')}>
    <LLMTaskTable {llm} {cliChats} />
  </SettingsFold>
{/if}

{#if visible('routers')}
  <SettingsFold id="routers" title={t('llm.router.title')} summary={routersSummary(llm)}>
    <p class="field-hint">{t('llm.router.hint')}</p>
    <LLMRouters {llm} {cliChats} />
  </SettingsFold>
{/if}
