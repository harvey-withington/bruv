<script lang="ts">
  import { GripVertical, Plus } from 'lucide-svelte'
  import type { LLMProviderSummary, LLMRouter, LLMRouting, RoutePreview, RoutingRule, Task } from '../../lib/api/contract.gen'
  import { draggable, dropZone, type DragItem } from '../../lib/dnd.svelte'
  import { t } from '../../lib/i18n'
  import { BALANCED, shortId } from '../../lib/llm/refs'
  import { DROP_END, reorder } from '../../lib/reorder'
  import DraftField from '../DraftField.svelte'
  import DropLine from '../DropLine.svelte'
  import ModelChoiceSelect from './ModelChoiceSelect.svelte'
  import RouteTryIt from './RouteTryIt.svelte'
  import RoutingRuleRow from './RoutingRuleRow.svelte'

  // One router, as 1.0's: its name, its rules in the order they are
  // checked (drag to change it), what serves a request no rule matched,
  // how complexity is scored, and a box to try a message in.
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
  /** A comma-separated list as typed; nothing for the built-in one. */
  function words(text: string): string[] | undefined {
    const list = text.split(',').map((word) => word.trim()).filter(Boolean)
    return list.length > 0 ? list : undefined
  }
</script>

<div class="router-editor">
  <div class="rf">
    <span>{t('llm.router.name')}</span>
    <!-- A router with no name can't be saved: an emptied name goes back to what it was. -->
    <DraftField value={router.name} label={t('llm.router.name')} oncommit={(name) => name && patch({ name })} />
  </div>

  <div class="rf">
    <span>{t('llm.rule.title')}</span>
    <span class="hint">{t('llm.rule.hint')}</span>
    <ul class="rules" use:dropZone={{ id: zone, accepts, ondrop: (item, before) => patch({ rules: [...reorder(rules, item.id, before)] }) }}>
      {#each rules as rule, index (rule.id)}
        <DropLine {zone} before={rule.id} />
        <li use:draggable={{ kind: 'llm-rule', id: rule.id, zone, handle: '.drag-handle' }}>
          <RoutingRuleRow
            {rule}
            position={index + 1}
            {routing}
            {providers}
            expanded={open === rule.id}
            ontoggle={() => (open = open === rule.id ? null : rule.id)}
            onchange={(next) => patch({ rules: rules.map((existing) => (existing.id === next.id ? next : existing)) })}
            onremove={() => patch({ rules: rules.filter((existing) => existing.id !== rule.id) })}
          >
            {#snippet handle()}<span class="grip drag-handle" title={t('common.drag')}><GripVertical size={13} /></span>{/snippet}
          </RoutingRuleRow>
        </li>
      {/each}
      <DropLine {zone} before={DROP_END} />
    </ul>
    <button class="btn subtle add-rule" onclick={addRule}><Plus size={12} /> {t('llm.rule.add')}</button>
  </div>

  <div class="rf">
    <span>{t('llm.router.fallback')}</span>
    <ModelChoiceSelect value={router.fallback || BALANCED} {routing} {providers} label={t('llm.router.fallback')} tiers routers={false} onchange={(fallback) => patch({ fallback })} />
    <span class="hint">{t('llm.router.fallback_hint')}</span>
  </div>

  <details class="advanced">
    <summary>{t('llm.router.scoring')}</summary>
    <div class="thresholds">
      <div class="rf">
        <span>{t('llm.router.threshold_medium')}</span>
        <DraftField type="number" min={1} max={100} value={router.thresholds.medium ? String(router.thresholds.medium) : ''} label={t('llm.router.threshold_medium')} placeholder="30" oncommit={(text) => patch({ thresholds: { ...router.thresholds, medium: threshold(text) } })} />
      </div>
      <div class="rf">
        <span>{t('llm.router.threshold_high')}</span>
        <DraftField type="number" min={1} max={100} value={router.thresholds.high ? String(router.thresholds.high) : ''} label={t('llm.router.threshold_high')} placeholder="60" oncommit={(text) => patch({ thresholds: { ...router.thresholds, high: threshold(text) } })} />
      </div>
    </div>
    <div class="rf">
      <span>{t('llm.router.raise_words')}</span>
      <DraftField value={(router.reasoning_keywords ?? []).join(', ')} label={t('llm.router.raise_words')} placeholder={t('llm.router.words_builtin')} oncommit={(text) => patch({ reasoning_keywords: words(text) })} />
    </div>
    <div class="rf">
      <span>{t('llm.router.lower_words')}</span>
      <DraftField value={(router.light_keywords ?? []).join(', ')} label={t('llm.router.lower_words')} placeholder={t('llm.router.words_builtin')} oncommit={(text) => patch({ light_keywords: words(text) })} />
    </div>
  </details>

  <div class="rf">
    <span>{t('llm.try.title')}</span>
    <RouteTryIt {routing} {preview} />
  </div>
</div>

<style>
  .router-editor {
    display: flex;
    flex-direction: column;
    gap: 0.6rem;
  }
  .rf {
    display: flex;
    flex-direction: column;
    gap: 0.25rem;
  }
  .rf > span:first-child {
    color: var(--text-secondary);
    font-size: 0.75rem;
    font-weight: 500;
  }
  .hint {
    color: var(--text-muted);
    font-size: 0.7rem;
  }
  .rules {
    display: flex;
    flex-direction: column;
    gap: 0.3rem;
    margin: 0;
    padding: 0;
    list-style: none;
  }
  .rules:empty {
    display: none;
  }
  /* The grip shows on the rule's hover, as 1.0's: pressing the rule opens it. */
  .drag-handle {
    align-self: stretch;
    width: 20px;
    min-height: 0;
    opacity: 0;
    transition: opacity var(--duration-fast) var(--ease-out);
  }
  li:hover .drag-handle,
  .drag-handle:focus-visible {
    opacity: 1;
  }
  .btn.subtle {
    min-height: 0;
    padding: 0.35rem 0.75rem;
    background: none;
    border-color: transparent;
    border-radius: 6px;
    color: var(--text-muted);
    font-size: 0.78rem;
  }
  .add-rule {
    align-self: flex-start;
  }
  .advanced summary {
    color: var(--text-secondary);
    font-size: 0.75rem;
    font-weight: 500;
    cursor: pointer;
  }
  .advanced[open] {
    display: flex;
    flex-direction: column;
    gap: 0.45rem;
  }
  .thresholds {
    display: flex;
    gap: 0.75rem;
    margin-top: 0.35rem;
  }
  .thresholds :global(input.field) {
    width: 6rem;
  }
  .router-editor :global(input.field) {
    min-height: 0;
    padding: 0.3rem 0.45rem;
    background: var(--bg-base);
    border: 1px solid var(--border);
    border-radius: 5px;
    color: var(--text-primary);
    font-size: 0.8rem;
  }
</style>
