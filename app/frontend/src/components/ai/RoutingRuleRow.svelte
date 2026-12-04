<script lang="ts">
  import { ChevronDown, ChevronRight, X } from 'lucide-svelte'
  import type { LLMProviderSummary, LLMRouting, RoutingRule, ToolsCondition } from '../../lib/api/contract.gen'
  import { t } from '../../lib/i18n'
  import { BANDS, ruleSummary, TASKS } from '../../lib/llm/refs'
  import ChipsField from '../ChipsField.svelte'
  import DraftField from '../DraftField.svelte'
  import ModelChoiceSelect from './ModelChoiceSelect.svelte'

  // One rule of a router. Closed, it reads as a sentence ("Low complexity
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
  }
  let { rule, position, routing, providers, expanded, ontoggle, onchange, onremove }: Props = $props()

  const id = $props.id()
  const patch = (change: Partial<RoutingRule>) => onchange({ ...rule, ...change })

  function toggled<T extends string>(list: readonly T[] | undefined, item: T): T[] {
    const current = list ?? []
    return current.includes(item) ? current.filter((other) => other !== item) : [...current, item]
  }

  /** A token count as typed: a whole number, nothing for none. */
  const tokens = (text: string): number => Math.max(0, Math.round(Number(text) || 0))
  const shown = (count: number | undefined): string => (count ? String(count) : '')
</script>

<div class="rule">
  <div class="head">
    <button class="toggle" aria-expanded={expanded} onclick={ontoggle}>
      {#if expanded}<ChevronDown size={14} />{:else}<ChevronRight size={14} />{/if}
      <span class="position">{t('llm.rule.position', { n: position })}</span>
      {#if rule.name}<strong>{rule.name}</strong>{/if}
      <span class="summary">{ruleSummary(rule, routing)}</span>
    </button>
    <!-- A row of the router being edited: removing it does not ask. -->
    <button class="icon-btn small" title={t('llm.rule.remove')} aria-label={t('llm.rule.remove_n', { n: position })} onclick={onremove}><X size={14} /></button>
  </div>

  {#if expanded}
    <div class="form body">
      <span class="form-label">{t('llm.rule.name')}</span>
      <DraftField value={rule.name ?? ''} label={t('llm.rule.name')} placeholder={t('llm.rule.name_placeholder')} oncommit={(name) => patch({ name })} />

      <span class="form-label">{t('llm.rule.bands')}</span>
      <div class="checks" role="group" aria-label={t('llm.rule.bands')}>
        {#each BANDS as band (band)}
          <label><input type="checkbox" checked={rule.bands?.includes(band) ?? false} onchange={() => patch({ bands: toggled(rule.bands, band) })} />{t(`llm.band.${band}`)}</label>
        {/each}
      </div>

      <span class="form-label">{t('llm.rule.tasks')}</span>
      <div class="checks" role="group" aria-label={t('llm.rule.tasks')}>
        {#each TASKS as task (task)}
          <label><input type="checkbox" checked={rule.tasks?.includes(task) ?? false} onchange={() => patch({ tasks: toggled(rule.tasks, task) })} />{t(`llm.task.${task}`)}</label>
        {/each}
      </div>

      <span class="form-label">{t('llm.rule.keywords')}</span>
      <ChipsField values={rule.keywords ?? []} label={t('llm.rule.keywords')} placeholder={t('llm.rule.keywords_placeholder')} onchange={(keywords) => patch({ keywords })} />

      <span class="form-label">{t('llm.rule.tokens')}</span>
      <div class="checks">
        <DraftField type="number" min={0} value={shown(rule.min_tokens)} label={t('llm.rule.min')} placeholder={t('llm.rule.min')} oncommit={(text) => patch({ min_tokens: tokens(text) })} />
        <DraftField type="number" min={0} value={shown(rule.max_tokens)} label={t('llm.rule.max')} placeholder={t('llm.rule.max')} oncommit={(text) => patch({ max_tokens: tokens(text) })} />
      </div>

      <label class="form-label" for="{id}-tools">{t('llm.rule.tools')}</label>
      <select id="{id}-tools" class="field" value={rule.tools ?? ''} onchange={(event) => patch({ tools: event.currentTarget.value as ToolsCondition })}>
        <option value="">{t('llm.rule.tools_any')}</option>
        <option value="yes">{t('llm.rule.tools_yes')}</option>
        <option value="no">{t('llm.rule.tools_no')}</option>
      </select>

      <span class="form-label">{t('llm.rule.target')}</span>
      <ModelChoiceSelect value={rule.target} {routing} {providers} label={t('llm.rule.target')} tiers routers={false} onchange={(target) => patch({ target })} />
    </div>
  {/if}
</div>

<style>
  .rule {
    flex: 1;
    min-width: 0;
  }
  .head {
    display: flex;
    align-items: center;
    gap: var(--space-1);
  }
  .toggle {
    display: flex;
    flex: 1;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-1) var(--space-2);
    min-width: 0;
    min-height: var(--hit);
    padding: var(--space-1) 0;
    background: none;
    border: none;
    color: var(--text-body);
    text-align: left;
    cursor: pointer;
  }
  .position {
    color: var(--text-muted);
    font-size: var(--text-sm);
  }
  .summary {
    min-width: 0;
    overflow-wrap: anywhere;
  }
  .body {
    padding: 0 var(--space-2) var(--space-3) 0;
  }
  .checks {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-1) var(--space-3);
  }
  .checks label {
    display: inline-flex;
    align-items: center;
    gap: var(--space-1);
    min-height: var(--hit);
    cursor: pointer;
  }
  .checks input[type='checkbox'] {
    margin: 0;
    accent-color: var(--accent);
  }
  .checks :global(input.field) {
    width: 7rem;
  }
</style>
