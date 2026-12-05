<script lang="ts">
  import { ChevronDown, ChevronRight, X } from 'lucide-svelte'
  import type { Snippet } from 'svelte'
  import type { LLMProviderSummary, LLMRouting, RoutingRule, ToolsCondition } from '../../lib/api/contract.gen'
  import { t } from '../../lib/i18n'
  import { BANDS, ruleSummary, TASKS } from '../../lib/llm/refs'
  import DraftField from '../DraftField.svelte'
  import ModelChoiceSelect from './ModelChoiceSelect.svelte'

  // One rule of a router, as 1.0's. Closed, it reads as a sentence ("Low complexity
  // → Fast tier"); open, it edits the conditions. Every condition that is
  // set must hold; one left empty matches anything.
  interface Props {
    rule: RoutingRule
    /** Its place in the router, from 1. */
    position: number
    routing: LLMRouting
    providers: readonly LLMProviderSummary[]
    expanded: boolean
    ontoggle: () => void
    onchange: (rule: RoutingRule) => void
    onremove: () => void
    /** The drag handle, at the head of the rule. */
    handle?: Snippet
  }
  let { rule, position, routing, providers, expanded, ontoggle, onchange, onremove, handle }: Props = $props()

  const id = $props.id()
  const patch = (change: Partial<RoutingRule>) => onchange({ ...rule, ...change })

  function toggled<T extends string>(list: readonly T[] | undefined, item: T): T[] {
    const current = list ?? []
    return current.includes(item) ? current.filter((other) => other !== item) : [...current, item]
  }

  /** A token count as typed: a whole number, nothing for none. */
  const tokens = (text: string): number => Math.max(0, Math.round(Number(text) || 0))
  const shown = (count: number | undefined): string => (count ? String(count) : '')
  /** A comma-separated list as typed. */
  const words = (text: string): string[] => text.split(',').map((word) => word.trim()).filter(Boolean)
</script>

<div class="rule" class:expanded>
  <div class="rule-head">
    {@render handle?.()}
    <button class="rule-toggle" aria-expanded={expanded} onclick={ontoggle}>
      {#if expanded}<ChevronDown size={13} />{:else}<ChevronRight size={13} />{/if}
      <span class="rule-index">{t('llm.rule.position', { n: position })}</span>
      {#if rule.name}<span class="rule-name">{rule.name}</span>{/if}
      <span class="rule-summary">{ruleSummary(rule, routing)}</span>
    </button>
    <!-- A row of the router being edited: removing it does not ask. -->
    <button class="rule-remove" title={t('llm.rule.remove')} aria-label={t('llm.rule.remove_n', { n: position })} onclick={onremove}><X size={13} /></button>
  </div>

  {#if expanded}
    <div class="rule-body">
      <div class="rf">
        <span>{t('llm.rule.name')}</span>
        <DraftField value={rule.name ?? ''} label={t('llm.rule.name')} placeholder={t('llm.rule.name_placeholder')} oncommit={(name) => patch({ name })} />
      </div>
      <div class="rf">
        <span>{t('llm.rule.bands')}</span>
        <div class="checks" role="group" aria-label={t('llm.rule.bands')}>
          {#each BANDS as band (band)}
            <label><input type="checkbox" checked={rule.bands?.includes(band) ?? false} onchange={() => patch({ bands: toggled(rule.bands, band) })} /> {t(`llm.band.${band}`)}</label>
          {/each}
        </div>
      </div>
      <div class="rf">
        <span>{t('llm.rule.tasks')}</span>
        <div class="checks" role="group" aria-label={t('llm.rule.tasks')}>
          {#each TASKS as task (task)}
            <label><input type="checkbox" checked={rule.tasks?.includes(task) ?? false} onchange={() => patch({ tasks: toggled(rule.tasks, task) })} /> {t(`llm.task.${task}`)}</label>
          {/each}
        </div>
      </div>
      <div class="rf">
        <span>{t('llm.rule.keywords')}</span>
        <DraftField value={(rule.keywords ?? []).join(', ')} label={t('llm.rule.keywords')} placeholder={t('llm.rule.keywords_placeholder')} oncommit={(text) => patch({ keywords: words(text) })} />
      </div>
      <div class="rf">
        <span>{t('llm.rule.tokens')}</span>
        <div class="checks">
          <span class="num"><DraftField type="number" min={0} value={shown(rule.min_tokens)} label={t('llm.rule.min')} placeholder={t('llm.rule.min')} oncommit={(text) => patch({ min_tokens: tokens(text) })} /></span>
          <span class="num"><DraftField type="number" min={0} value={shown(rule.max_tokens)} label={t('llm.rule.max')} placeholder={t('llm.rule.max')} oncommit={(text) => patch({ max_tokens: tokens(text) })} /></span>
        </div>
      </div>
      <label class="rf">
        <span>{t('llm.rule.tools')}</span>
        <select id="{id}-tools" value={rule.tools ?? ''} onchange={(event) => patch({ tools: event.currentTarget.value as ToolsCondition })}>
          <option value="">{t('llm.rule.tools_any')}</option>
          <option value="yes">{t('llm.rule.tools_yes')}</option>
          <option value="no">{t('llm.rule.tools_no')}</option>
        </select>
      </label>
      <div class="rf">
        <span>{t('llm.rule.target')}</span>
        <ModelChoiceSelect value={rule.target} {routing} {providers} label={t('llm.rule.target')} tiers routers={false} onchange={(target) => patch({ target })} />
      </div>
    </div>
  {/if}
</div>

<style>
  .rule {
    background: var(--bg-surface);
    border: 1px solid var(--border-muted);
    border-radius: 6px;
  }
  .rule.expanded {
    border-color: color-mix(in srgb, var(--accent) 35%, var(--border));
  }
  .rule-head {
    display: flex;
    align-items: center;
  }
  .rule-toggle {
    display: flex;
    flex: 1;
    align-items: center;
    gap: 0.35rem;
    min-width: 0;
    padding: 0.35rem 0.4rem;
    background: none;
    border: none;
    color: var(--text-body);
    font-size: 0.78rem;
    text-align: left;
    cursor: pointer;
  }
  .rule-toggle:hover {
    background: var(--bg-subtle-hover);
  }
  .rule-index {
    color: var(--text-muted);
    font-variant-numeric: tabular-nums;
  }
  .rule-name {
    font-weight: 600;
  }
  .rule-summary {
    overflow: hidden;
    color: var(--text-secondary);
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .rule-remove {
    display: flex;
    padding: 0.3rem 0.45rem;
    background: none;
    border: none;
    color: var(--text-muted);
    cursor: pointer;
  }
  .rule-remove:hover {
    color: var(--danger);
  }
  .rule-body {
    display: flex;
    flex-direction: column;
    gap: 0.45rem;
    padding: 0.5rem 0.6rem 0.6rem 1.6rem;
    border-top: 1px solid var(--border-muted);
  }
  .rf {
    display: flex;
    flex-direction: column;
    gap: 0.2rem;
  }
  .rf > span {
    color: var(--text-secondary);
    font-size: 0.72rem;
    font-weight: 500;
  }
  .checks {
    display: flex;
    flex-wrap: wrap;
    gap: 0.3rem 0.8rem;
    color: var(--text-body);
    font-size: 0.78rem;
  }
  .checks label {
    display: flex;
    align-items: center;
    gap: 0.25rem;
    cursor: pointer;
  }
  .checks input[type='checkbox'] {
    margin: 0;
  }
  .num :global(input.field) {
    width: 7rem;
  }
  .rule-body :global(input.field),
  select {
    min-height: 0;
    padding: 0.3rem 0.45rem;
    background: var(--bg-base);
    border: 1px solid var(--border);
    border-radius: 5px;
    color: var(--text-primary);
    font-size: 0.8rem;
    outline: none;
  }
  select:focus {
    border-color: var(--accent);
  }
</style>
