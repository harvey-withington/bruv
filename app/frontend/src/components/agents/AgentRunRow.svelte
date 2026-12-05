<script lang="ts">
  import { ChevronDown, ChevronRight } from 'lucide-svelte'
  import type { AgentRun } from '../../lib/api/contract.gen'
  import { costText, runDuration, runStatusLabel, tokensText } from '../../lib/agents/runs'
  import { toolLabel } from '../../lib/chat/labels'
  import { t } from '../../lib/i18n'
  import { fullTime, relativeTime } from '../../lib/relativeTime'
  import Markdown from '../Markdown.svelte'

  // One run: when, how it went and what it said, folded to a line. Opened,
  // it shows the whole summary, the error, each tool it used and what the
  // run cost.
  interface Props {
    run: AgentRun
    /** The card whose agent ran, where runs of several are listed together. */
    cardTitle?: string
    onopencard?: () => void
  }
  let { run, cardTitle = '', onopencard }: Props = $props()

  let open = $state(false)
  const duration = $derived(runDuration(run))
  const tools = $derived(run.tool_calls ?? [])
  const line = $derived(run.error || run.summary || t('agent.run.no_summary'))
</script>

<li class="run {run.status}">
  <button class="head" aria-expanded={open} onclick={() => (open = !open)}>
    {#if open}<ChevronDown size={14} />{:else}<ChevronRight size={14} />{/if}
    <span class="status">{runStatusLabel(run.status)}</span>
    {#if cardTitle}<span class="card">{cardTitle}</span>{/if}
    <span class="line">{line}</span>
    <span class="when" title={fullTime(run.started_at)}>{relativeTime(run.started_at)}</span>
  </button>
  {#if open}
    <div class="body">
      {#if run.summary}<div class="summary"><Markdown text={run.summary} /></div>{/if}
      {#if run.error}<p class="form-failure" role="alert">{run.error}</p>{/if}
      <dl>
        <dt>{t('agent.run.started')}</dt>
        <dd>{fullTime(run.started_at)}</dd>
        {#if duration}
          <dt>{t('agent.run.duration')}</dt>
          <dd>{duration}</dd>
        {/if}
        {#if run.model_used}
          <dt>{t('agent.run.model')}</dt>
          <dd>{run.model_used}</dd>
        {/if}
        {#if run.tokens_used}
          <dt>{t('agent.run.used')}</dt>
          <dd>{tokensText(run.tokens_used)}{run.cost_usd ? ` · ${costText(run.cost_usd)}` : ''}</dd>
        {/if}
      </dl>
      {#if tools.length > 0}
        <h5>{t('agent.run.tools', { count: tools.length })}</h5>
        <ol>
          {#each tools as action, index (index)}
            <li>{toolLabel(action)}</li>
          {/each}
        </ol>
      {/if}
      {#if onopencard}
        <button class="btn" onclick={onopencard}>{t('agent.open_card')}</button>
      {/if}
    </div>
  {/if}
</li>

<style>
  .run {
    border-bottom: 1px solid var(--border-muted);
  }
  .head {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    width: 100%;
    min-height: var(--hit);
    padding: var(--space-1) 0;
    background: none;
    border: none;
    color: var(--text-body);
    text-align: left;
    cursor: pointer;
  }
  .status {
    flex: none;
    padding: 0 var(--space-2);
    background: var(--bg-subtle);
    border: 1px solid var(--border);
    border-radius: var(--radius-sm);
    font-size: var(--text-sm);
    font-weight: 600;
  }
  .success .status {
    background: var(--success-bg);
    border-color: var(--success-border);
    color: var(--success-text);
  }
  .failure .status {
    background: var(--danger-bg);
    border-color: var(--danger-border);
    color: var(--danger-text);
  }
  .card {
    flex: none;
    max-width: 12rem;
    overflow: hidden;
    font-weight: 600;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .line {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    color: var(--text-muted);
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .when {
    flex: none;
    color: var(--text-faint);
    font-size: var(--text-sm);
  }
  .body {
    display: grid;
    gap: var(--space-2);
    justify-items: start;
    padding: 0 0 var(--space-3) var(--space-5);
  }
  .summary {
    justify-self: stretch;
  }
  dl {
    display: grid;
    grid-template-columns: auto 1fr;
    gap: var(--space-1) var(--space-3);
    margin: 0;
    font-size: var(--text-sm);
  }
  dt {
    color: var(--text-muted);
  }
  dd {
    margin: 0;
  }
  h5 {
    margin: 0;
    color: var(--text-muted);
    font-size: var(--text-sm);
  }
  ol {
    margin: 0;
    padding-left: var(--space-5);
    font-size: var(--text-sm);
  }
</style>
