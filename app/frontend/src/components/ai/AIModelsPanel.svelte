<script lang="ts">
  import { onDestroy } from 'svelte'
  import { t } from '../../lib/i18n'
  import { LLMSettings } from '../../lib/llm/settings.svelte'
  import { session } from '../../lib/session.svelte'
  import LoadError from '../LoadError.svelte'
  import LLMProviders from './LLMProviders.svelte'
  import LLMRouters from './LLMRouters.svelte'
  import LLMTaskTable from './LLMTaskTable.svelte'

  // Settings, AI models: the providers and their models, which model
  // serves each kind of work, and the routers. Self-contained: everything
  // here takes effect at once (see lib/llm/settings.svelte), so there is
  // nothing for the dialog's Save to do.
  const id = $props.id()
  const llm = session.server ? new LLMSettings(session.server) : null
  void llm?.load()
  onDestroy(session.onSettingsChanged((kind) => llm?.changedElsewhere(kind)))
</script>

{#if !llm || llm.phase === 'loading'}
  <p class="form-hint">{t('common.loading')}</p>
{:else if llm.phase === 'error'}
  <LoadError message={t('llm.error.load', { error: llm.error })} onretry={() => void llm.load()} />
{:else}
  <p class="form-hint">{t('llm.intro')}</p>
  {#if llm.status && !llm.status.configured}
    <p class="form-warning" role="status">{t('llm.not_configured')}</p>
  {/if}

  <section aria-labelledby="{id}-providers">
    <h3 id="{id}-providers">{t('llm.provider.title')}</h3>
    <p class="form-hint">{t('llm.provider.hint')}</p>
    {#if llm.status?.key_storage === 'file'}
      <p class="form-hint">{t('llm.provider.keys_in_file')}</p>
    {/if}
    <LLMProviders {llm} />
  </section>

  <section aria-labelledby="{id}-use">
    <h3 id="{id}-use">{t('llm.use.title')}</h3>
    <LLMTaskTable {llm} />
  </section>

  <section aria-labelledby="{id}-routers">
    <h3 id="{id}-routers">{t('llm.router.title')}</h3>
    <LLMRouters {llm} />
  </section>
{/if}

<style>
  section {
    margin-top: var(--space-5);
    padding-top: var(--space-4);
    border-top: 1px solid var(--border-muted);
  }
  h3 {
    margin: 0 0 var(--space-1);
    color: var(--text-primary);
    font-size: var(--text-md);
    font-weight: 600;
  }
  .form-warning {
    margin-top: var(--space-2);
  }
  section > .form-hint {
    margin-bottom: var(--space-2);
  }
</style>
