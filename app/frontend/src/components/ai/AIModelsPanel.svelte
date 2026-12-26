<script lang="ts">
  import type { Snippet } from 'svelte'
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
  // dialog. Each section folds to how it is set. The CLI providers, when given, follow the API
  // providers, as the other way to give chats a model.
  interface Props {
    llm: LLMSettings
    /** Which sections the dialog's search leaves on show. */
    visible?: FieldVisible
    /** The CLI providers' section, after the API providers'. */
    clis?: Snippet
  }
  let { llm, visible = allVisible, clis }: Props = $props()
</script>

{#if visible('accounts')}
  <SettingsFold id="providers" title={t('llm.provider.title')} summary={providersSummary(llm)}>
    {#if llm.status?.key_storage === 'file'}
      <p class="field-hint">{t('llm.provider.keys_in_file')}</p>
    {/if}
    <LLMProviders {llm} />
  </SettingsFold>
{/if}

{@render clis?.()}

{#if visible('use_for')}
  <SettingsFold id="use_for" title={t('llm.use.title')} summary={useForSummary(llm)}>
    <LLMTaskTable {llm} />
  </SettingsFold>
{/if}

{#if visible('routers')}
  <SettingsFold id="routers" title={t('llm.router.title')} summary={routersSummary(llm)}>
    <p class="field-hint">{t('llm.router.hint')}</p>
    <LLMRouters {llm} />
  </SettingsFold>
{/if}
