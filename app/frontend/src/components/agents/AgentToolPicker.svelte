<script lang="ts">
  import type { AgentTool } from '../../lib/api/contract.gen'
  import { toolGroups, withGroup, type ToolGroup } from '../../lib/agents/tools'
  import { toggled } from '../../lib/agents/config'
  import { t } from '../../lib/i18n'

  // 1.0's permission list: a tick against every tool the agent holds, in
  // groups whose header ticks the lot. An agent uses only these, so none
  // ticked means it can only reply in text.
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
  const titleOf = (group: ToolGroup): string => group.server || t(`agent.tool_group.${group.id}`)
</script>

{#if failure}
  <p class="form-failure" role="alert">{t('agent.error.options', { error: failure })}</p>
{:else if options === null}
  <p class="empty-note">{t('common.loading')}</p>
{/if}
<div class="tools-list">
  {#if allowed.length === 0}
    <p class="no-tools" role="note">{t('agent.tools_none')}</p>
  {/if}
  {#each groups as group (group.id)}
    {@const title = titleOf(group)}
    <section class="tool-group" class:apart={group.server !== '' || group.id === 'unavailable'} aria-label={title}>
      <label class="tool-group-header">
        <input
          type="checkbox"
          checked={group.granted === group.rows.length}
          indeterminate={group.granted > 0 && group.granted < group.rows.length}
          onchange={() => onchange(withGroup(allowed, group, group.granted !== group.rows.length))}
        />
        <span class="tool-group-title">{title}</span>
      </label>
      {#each group.rows as row (row.id)}
        <label class="tool-item" class:unavailable={group.id === 'unavailable'}>
          <input type="checkbox" checked={row.granted} onchange={(event) => onchange(toggled(allowed, row.id, event.currentTarget.checked))} />
          <span class="tool-info">
            <span class="tool-name">{row.name}</span>
            {#if row.hint}<span class="tool-desc">{row.hint}</span>{/if}
            {#if group.id === 'unavailable'}<span class="tool-desc warn">{t('agent.tool_unavailable')}</span>{/if}
          </span>
        </label>
      {/each}
    </section>
  {/each}
</div>

<style>
  .tools-list {
    display: flex;
    flex-direction: column;
    gap: 0.25rem;
  }
  .no-tools {
    margin: 0 0 0.4rem;
    font-size: 0.72rem;
    color: var(--warning);
  }
  .tool-group {
    margin-bottom: 0.4rem;
  }
  .tool-group-header {
    display: flex;
    align-items: center;
    gap: 0.4rem;
    padding: 0.2rem 0.4rem;
    cursor: pointer;
  }
  .tool-group-title {
    font-size: 0.68rem;
    font-weight: 600;
    text-transform: uppercase;
    letter-spacing: 0.04em;
    color: var(--text-faint);
  }
  .apart {
    border-top: 1px solid var(--border-muted);
    padding-top: 0.5rem;
    margin-top: 0.3rem;
  }
  .tool-item {
    display: flex;
    align-items: flex-start;
    gap: 0.5rem;
    margin-left: 0.6rem;
    padding: 0.3rem 0.5rem;
    border-radius: 4px;
    cursor: pointer;
    transition: background var(--duration-fast);
    flex-shrink: 0;
  }
  .tool-item:hover {
    background: var(--bg-hover);
  }
  .tool-item.unavailable {
    opacity: 0.75;
  }
  .tool-item input {
    margin-top: 0.15rem;
  }
  .tool-info {
    display: flex;
    flex-direction: column;
  }
  .tool-name {
    font-size: 0.8rem;
    font-weight: 500;
    color: var(--text-body);
  }
  .tool-desc {
    font-size: 0.7rem;
    color: var(--text-muted);
  }
  .tool-desc.warn {
    color: var(--warning);
  }
</style>
