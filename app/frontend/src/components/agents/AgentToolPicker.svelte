<script lang="ts">
  import type { AgentTool } from '../../lib/api/contract.gen'
  import { toolGroups, withGroup } from '../../lib/agents/tools'
  import { toggled } from '../../lib/agents/config'
  import { t } from '../../lib/i18n'

  // What the agent may do: a tick against every tool it holds. An agent
  // uses only these, so none ticked means it can only answer in words.
  interface Props {
    /** The tools on offer; null until they are read. */
    options: readonly AgentTool[] | null
    /** Why the tools on offer could not be read; '' when they were. */
    failure?: string
    allowed: readonly string[]
    onchange: (allowed: string[]) => void
  }
  let { options, failure = '', allowed, onchange }: Props = $props()

  const groups = $derived(toolGroups(options ?? [], allowed))
</script>

{#if failure}
  <p class="form-failure" role="alert">{t('agent.error.options', { error: failure })}</p>
{:else if options === null}
  <p class="empty-note">{t('common.loading')}</p>
{/if}
<p class="form-hint">{t('agent.tools_hint')}</p>
{#if allowed.length === 0}
  <p class="form-warning" role="note">{t('agent.tools_none')}</p>
{/if}
{#each groups as group (group.id)}
  {@const title = group.server ? t('agent.tool_group.server', { server: group.server }) : t(`agent.tool_group.${group.id}`)}
  <section aria-label={title}>
    <header>
      <h4>{title}</h4>
      <span class="count">{t('agent.tools_count', { granted: group.granted, total: group.rows.length })}</span>
      {#if group.id !== 'unavailable'}
        <button class="btn" disabled={group.granted === group.rows.length} aria-label={t('agent.tools_all_of', { group: title })} onclick={() => onchange(withGroup(allowed, group, true))}>{t('agent.tools_all')}</button>
      {/if}
      <button class="btn" disabled={group.granted === 0} aria-label={t('agent.tools_none_of', { group: title })} onclick={() => onchange(withGroup(allowed, group, false))}>{t('agent.tools_clear')}</button>
    </header>
    {#if group.id === 'unavailable'}
      <p class="form-hint">{t('agent.tools_unavailable')}</p>
    {/if}
    <ul>
      {#each group.rows as row (row.id)}
        <li>
          <label>
            <input type="checkbox" checked={row.granted} onchange={(event) => onchange(toggled(allowed, row.id, event.currentTarget.checked))} />
            <span class="name">{row.name}</span>
            {#if row.hint}<span class="hint" title={row.hint}>{row.hint}</span>{/if}
          </label>
        </li>
      {/each}
    </ul>
  </section>
{/each}

<style>
  section {
    margin-top: var(--space-3);
  }
  header {
    display: flex;
    align-items: center;
    gap: var(--space-2);
  }
  h4 {
    margin: 0;
    font-size: var(--text-md);
  }
  .count {
    flex: 1;
    color: var(--text-muted);
    font-size: var(--text-sm);
  }
  ul {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(16rem, 1fr));
    gap: 0 var(--space-3);
    margin: var(--space-1) 0 0;
    padding: 0;
    list-style: none;
  }
  label {
    display: grid;
    grid-template-columns: auto 1fr;
    align-items: baseline;
    gap: 0 var(--space-2);
    padding: var(--space-1) 0;
  }
  .hint {
    display: -webkit-box;
    grid-column: 2;
    overflow: hidden;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 2;
    line-clamp: 2;
    color: var(--text-muted);
    font-size: var(--text-sm);
  }
</style>
