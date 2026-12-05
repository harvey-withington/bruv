<script lang="ts">
  import { onDestroy } from 'svelte'
  import { t } from '../../lib/i18n'
  import { LLMSettings } from '../../lib/llm/settings.svelte'
  import { session } from '../../lib/session.svelte'
  import { allVisible, type FieldVisible } from '../../lib/settingsSearch'
  import LoadError from '../LoadError.svelte'
  import LLMProviders from './LLMProviders.svelte'
  import LLMRouters from './LLMRouters.svelte'
  import LLMTaskTable from './LLMTaskTable.svelte'

  // Settings, AI: the providers and their models, which model serves each
  // kind of work, and the routers, as 1.0's AI tab opens. Everything here
  // takes effect at once (see lib/llm/settings.svelte), so the dialog's
  // Save has nothing of it to do. Each section is a heading and what it
  // heads, laid out by the dialog as 1.0's were.
  interface Props {
    /** Which sections the dialog's search leaves on show. */
    visible?: FieldVisible
  }
  let { visible = allVisible }: Props = $props()

  const id = $props.id()
  const llm = session.server ? new LLMSettings(session.server) : null
  void llm?.load()
  onDestroy(session.onSettingsChanged((kind) => llm?.changedElsewhere(kind)))
</script>

{#if visible('accounts') || visible('use_for') || visible('routers')}
  {#if !llm || llm.phase === 'loading'}
    <p class="field-hint">{t('common.loading')}</p>
  {:else if llm.phase === 'error'}
    <LoadError message={t('llm.error.load', { error: llm.error })} onretry={() => void llm.load()} />
  {:else}
    {#if visible('accounts')}
      <section aria-labelledby="{id}-providers">
        <div class="field-section-label" id="{id}-providers">{t('llm.provider.title')}</div>
        {#if llm.status?.key_storage === 'file'}
          <p class="field-hint">{t('llm.provider.keys_in_file')}</p>
        {/if}
        <LLMProviders {llm} />
      </section>
    {/if}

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
  {/if}
{/if}

<style>
  /* A section is only a name for assistive tech: its heading and contents are spaced by the dialog, as 1.0's were. */
  section {
    display: contents;
  }
</style>
