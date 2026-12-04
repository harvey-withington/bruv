<script lang="ts">
  import { GripVertical, Plus } from 'lucide-svelte'
  import type { LLMProviderSummary, LLMRouter, LLMRouting, RoutePreview, RoutingRule, Task } from '../../lib/api/contract.gen'
  import { draggable, dropZone, type DragItem } from '../../lib/dnd.svelte'
  import { t } from '../../lib/i18n'
  import { BALANCED, shortId } from '../../lib/llm/refs'
  import { DROP_END, reorder } from '../../lib/reorder'
  import ChipsField from '../ChipsField.svelte'
  import DraftField from '../DraftField.svelte'
  import DropLine from '../DropLine.svelte'
  import ModelChoiceSelect from './ModelChoiceSelect.svelte'
  import RouteTryIt from './RouteTryIt.svelte'
  import RoutingRuleRow from './RoutingRuleRow.svelte'

  // One router: its name, its rules in the order they are checked (drag to
  // change it), what serves a request no rule matched, how complexity is
  // scored, and a box to try a message in.
  interface Props {
    router: LLMRouter
    routing: LLMRouting
    providers: readonly LLMProviderSummary[]
    onchange: (router: LLMRouter) => void
    /** How this router would treat a message; see RouteTryIt. */
    preview: (task: Task, message: string, toolsOffered: boolean) => Promise<RoutePreview>
  }
  let { router, routing, providers, onchange, preview }: Props = $props()

  const zone = $derived(`llm-rules-${router.id}`)
  const rules = $derived(router.rules ?? [])
  let open = $state<string | null>(null)

  const patch = (change: Partial<LLMRouter>) => onchange({ ...router, ...change })
  const accepts = (item: DragItem) => item.kind === 'llm-rule' && item.zone === zone

  function addRule(): void {
    const rule: RoutingRule = { id: shortId(), target: BALANCED }
    patch({ rules: [...rules, rule] })
    open = rule.id
  }

  /** A threshold as typed: 1 to 100, or nothing for the built-in one. */
  function threshold(text: string): number | undefined {
    const score = Math.round(Number(text))
    return score >= 1 && score <= 100 ? score : undefined
  }
  const words = (list: string[]): string[] | undefined => (list.length > 0 ? list : undefined)
</script>

<div class="form">
  <span class="form-label">{t('llm.router.name')}</span>
  <!-- A router with no name can't be saved: an emptied name goes back to what it was. -->
  <DraftField value={router.name} label={t('llm.router.name')} oncommit={(name) => name && patch({ name })} />

  <span class="form-label">{t('llm.rule.title')}</span>
  <p class="form-hint">{t('llm.rule.hint')}</p>
  {#if rules.length === 0}<p class="empty-note">{t('llm.rule.empty')}</p>{/if}
  <ul use:dropZone={{ id: zone, accepts, ondrop: (item, before) => patch({ rules: [...reorder(rules, item.id, before)] }) }}>
    {#each rules as rule, index (rule.id)}
      <DropLine {zone} before={rule.id} />
      <li use:draggable={{ kind: 'llm-rule', id: rule.id, zone, handle: '.grip' }}>
        <span class="grip" title={t('common.drag')}><GripVertical size={14} /></span>
        <RoutingRuleRow
          {rule}
          position={index + 1}
          {routing}
          {providers}
          expanded={open === rule.id}
          ontoggle={() => (open = open === rule.id ? null : rule.id)}
          onchange={(next) => patch({ rules: rules.map((existing) => (existing.id === next.id ? next : existing)) })}
          onremove={() => patch({ rules: rules.filter((existing) => existing.id !== rule.id) })}
        />
      </li>
    {/each}
    <DropLine {zone} before={DROP_END} />
  </ul>
  <div><button class="btn" onclick={addRule}><Plus size={14} />{t('llm.rule.add')}</button></div>

  <span class="form-label">{t('llm.router.fallback')}</span>
  <ModelChoiceSelect value={router.fallback || BALANCED} {routing} {providers} label={t('llm.router.fallback')} tiers routers={false} onchange={(fallback) => patch({ fallback })} />
  <p class="form-hint">{t('llm.router.fallback_hint')}</p>

  <details>
    <summary>{t('llm.router.scoring')}</summary>
    <div class="form">
      <p class="form-hint">{t('llm.router.scoring_hint')}</p>
      <div class="thresholds">
        <span>{t('llm.router.threshold_medium')}</span>
        <DraftField type="number" min={1} max={100} value={router.thresholds.medium ? String(router.thresholds.medium) : ''} label={t('llm.router.threshold_medium')} placeholder="30" oncommit={(text) => patch({ thresholds: { ...router.thresholds, medium: threshold(text) } })} />
        <span>{t('llm.router.threshold_high')}</span>
        <DraftField type="number" min={1} max={100} value={router.thresholds.high ? String(router.thresholds.high) : ''} label={t('llm.router.threshold_high')} placeholder="60" oncommit={(text) => patch({ thresholds: { ...router.thresholds, high: threshold(text) } })} />
      </div>
      <span class="form-label">{t('llm.router.raise_words')}</span>
      <ChipsField values={router.reasoning_keywords ?? []} label={t('llm.router.raise_words')} placeholder={t('llm.router.words_builtin')} onchange={(list) => patch({ reasoning_keywords: words(list) })} />
      <span class="form-label">{t('llm.router.lower_words')}</span>
      <ChipsField values={router.light_keywords ?? []} label={t('llm.router.lower_words')} placeholder={t('llm.router.words_builtin')} onchange={(list) => patch({ light_keywords: words(list) })} />
    </div>
  </details>

  <span class="form-label">{t('llm.try.title')}</span>
  <RouteTryIt {routing} {preview} />
</div>

<style>
  ul {
    display: flex;
    flex-direction: column;
    margin: 0;
    padding: 0;
    list-style: none;
  }
  li {
    display: flex;
    align-items: flex-start;
    gap: var(--space-1);
    border-bottom: 1px solid var(--border-muted);
  }
  li .grip {
    min-height: var(--hit);
  }
  details {
    margin-top: var(--space-3);
  }
  summary {
    min-height: var(--hit);
    color: var(--text-body);
    font-weight: 500;
    line-height: var(--hit);
    cursor: pointer;
  }
  .thresholds {
    display: grid;
    grid-template-columns: auto 6rem;
    align-items: center;
    justify-content: start;
    gap: var(--space-2) var(--space-3);
  }
</style>
