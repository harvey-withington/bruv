<script lang="ts">
  import type { Snippet } from 'svelte'
  import { t } from '../../lib/i18n'
  import type { LLMSettings } from '../../lib/llm/settings.svelte'
  import { allVisible, type FieldVisible } from '../../lib/settingsSearch'
  import LLMProviders from './LLMProviders.svelte'
  import LLMRouters from './LLMRouters.svelte'
  import LLMTaskTable from './LLMTaskTable.svelte'

  // Settings, AI: the providers and their models, which model serves each
  // kind of work, and the routers, as 1.0's AI tab opens. They are the
  // settings' working copy (lib/llm/settings.svelte), saved with the
  // dialog. Each section is a heading and what it heads, laid out by the
  // dialog as 1.0's were. The CLI providers, when given, follow the API
  // providers, as the other way to give chats a model.
  interface Props {
    llm: LLMSettings
    /** Which sections the dialog's search leaves on show. */
    visible?: FieldVisible
    /** The CLI providers' section, after the API providers'. */
    clis?: Snippet
  }
  let { llm, visible = allVisible, clis }: Props = $props()

  const id = $props.id()
</script>

{#if visible('accounts')}
  <section aria-labelledby="{id}-providers">
    <div class="field-section-label" id="{id}-providers">{t('llm.provider.title')}</div>
    {#if llm.status?.key_storage === 'file'}
      <p class="field-hint">{t('llm.provider.keys_in_file')}</p>
    {/if}
    <LLMProviders {llm} />
  </section>
{/if}

{@render clis?.()}

{#if visible('use_for')}
  <section aria-labelledby="{id}-use">
    <div class="field-section-label" id="{id}-use">{t('llm.use.title')}</div>
    <LLMTaskTable {llm} />
  </section>
{/if}

{#if visible('routers')}
  <section aria-labelledby="{id}-routers">
    <div class="field-section-label" id="{id}-routers">{t('llm.router.title')}</div>
    <p class="field-hint">{t('llm.router.hint')}</p>
    <LLMRouters {llm} />
  </section>
{/if}

<style>
  /* A section is only a name for assistive tech: its heading and contents are spaced by the dialog, as 1.0's were. */
  section {
    display: contents;
  }
</style>
