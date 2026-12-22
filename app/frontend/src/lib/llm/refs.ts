// Model choices (ModelRef strings: "model:<id>", "router:<id>",
// "tier:<tier>", or "" to inherit): reading them, naming them for a
// picker, and taking something out of the routing without leaving a
// choice pointing at it.
//
// The server is the authority when a request is routed; what is here only
// names and tidies choices for the settings.
import type { ComplexityBand, LLMModel, LLMProviderSummary, LLMRouter, LLMRouting, ModelRef, ModelTier, RoutingRule, Task } from '../api/contract.gen'
import { t } from '../i18n'
import { randomHex } from '../ids'

export type RefKind = 'model' | 'router' | 'tier'

/** The tasks, in the order the settings show them. */
export const TASKS: readonly Task[] = ['card_chat', 'project_chat', 'card_populate', 'agent_run']
export const TIERS: readonly ModelTier[] = ['fast', 'balanced', 'powerful']
export const BANDS: readonly ComplexityBand[] = ['low', 'medium', 'high']
/** What a router falls back to, and a new rule aims at. */
export const BALANCED: ModelRef = 'tier:balanced'

/** A short id for a model, router or rule made here and referred to in the same save. */
export function shortId(): string {
  return randomHex(4)
}

export function parseRef(ref: ModelRef | undefined): { kind: RefKind; id: string } | null {
  const at = ref?.indexOf(':') ?? -1
  if (!ref || at < 0) return null
  const kind = ref.slice(0, at)
  const id = ref.slice(at + 1)
  if (!id || (kind !== 'model' && kind !== 'router' && kind !== 'tier')) return null
  return { kind, id }
}

export const refTo = (kind: RefKind, id: string): ModelRef => `${kind}:${id}`

/** Choices a setting takes beyond the routing's, as one group of the picker: an agent's CLIs. */
export interface MoreChoices {
  label: string
  options: readonly { value: ModelRef; label: string }[]
}

/** True for a choice of a CLI ("cli:<provider>[/<model>]"), which only an agent takes. */
export const isCLIRef = (ref: ModelRef | undefined): boolean => !!ref?.startsWith('cli:')

/** A model as a person reads it: its label, else the name its provider knows it by. */
export const modelLabel = (model: Pick<LLMModel, 'label' | 'name'>): string => model.label || model.name

/** True when a choice names a model or router that is not there. */
export function isMissing(ref: ModelRef | undefined, routing: LLMRouting): boolean {
  const parsed = parseRef(ref)
  if (parsed?.kind === 'model') return !routing.models.some((model) => model.id === parsed.id)
  if (parsed?.kind === 'router') return !routing.routers.some((router) => router.id === parsed.id)
  return false
}

/** A choice in words: a model's label, "Auto · <router>", a tier, or `empty` for no choice. */
export function refLabel(ref: ModelRef | undefined, routing: LLMRouting, empty = ''): string {
  const parsed = parseRef(ref)
  if (!parsed) return empty
  if (parsed.kind === 'tier') return t(`llm.tier.${parsed.id}`)
  if (parsed.kind === 'model') {
    const model = routing.models.find((candidate) => candidate.id === parsed.id)
    return model ? modelLabel(model) : t('llm.choice.missing')
  }
  const router = routing.routers.find((candidate) => candidate.id === parsed.id)
  return router ? t('llm.choice.router', { name: router.name }) : t('llm.choice.missing')
}

export interface ChoiceGroup {
  id: string
  label: string
  models: LLMModel[]
}

/**
 * The models a picker offers, under their providers and in the providers'
 * order. A model that is off is left out unless it is the current choice,
 * so opening a picker never changes what is stored.
 */
export function choiceGroups(routing: LLMRouting, providers: readonly LLMProviderSummary[], current?: ModelRef): ChoiceGroup[] {
  const parsed = parseRef(current)
  const currentId = parsed?.kind === 'model' ? parsed.id : ''
  return providers
    .map((provider) => ({
      id: provider.id,
      label: provider.label || provider.provider,
      models: routing.models.filter((model) => model.account_id === provider.id && (model.enabled || model.id === currentId)),
    }))
    .filter((group) => group.models.length > 0)
}

/** The routing with every choice that `gone` picks out cleared: a task or the default inherits, a router's target becomes the balanced tier. */
function clearRefs(routing: LLMRouting, gone: (ref: ModelRef) => boolean): LLMRouting {
  const tasks: Record<string, ModelRef> = {}
  for (const [task, ref] of Object.entries(routing.tasks)) {
    if (!gone(ref)) tasks[task] = ref
  }
  return {
    ...routing,
    tasks,
    default: routing.default && gone(routing.default) ? '' : routing.default,
    routers: routing.routers.map(
      (router): LLMRouter => ({
        ...router,
        fallback: router.fallback && gone(router.fallback) ? BALANCED : router.fallback,
        rules: router.rules?.map((rule) => (gone(rule.target) ? { ...rule, target: BALANCED } : rule)),
      }),
    ),
  }
}

/** The routing without a model, and with nothing left choosing it. */
export function withoutModel(routing: LLMRouting, modelId: string): LLMRouting {
  const ref = refTo('model', modelId)
  return clearRefs({ ...routing, models: routing.models.filter((model) => model.id !== modelId) }, (candidate) => candidate === ref)
}

/** The routing without a router, and with nothing left choosing it. */
export function withoutRouter(routing: LLMRouting, routerId: string): LLMRouting {
  const ref = refTo('router', routerId)
  return clearRefs({ ...routing, routers: routing.routers.filter((router) => router.id !== routerId) }, (candidate) => candidate === ref)
}

/** True when some choice names a model that is not in the routing. */
export function hasMissingModelRefs(routing: LLMRouting): boolean {
  const missing = (ref: ModelRef | undefined) => parseRef(ref)?.kind === 'model' && isMissing(ref, routing)
  return (
    missing(routing.default) ||
    Object.values(routing.tasks).some(missing) ||
    routing.routers.some((router) => missing(router.fallback) || (router.rules ?? []).some((rule) => missing(rule.target)))
  )
}

/** The routing with every choice of a model that is no longer there cleared (its provider was deleted). */
export function withoutMissingModelRefs(routing: LLMRouting): LLMRouting {
  return clearRefs(routing, (ref) => parseRef(ref)?.kind === 'model' && isMissing(ref, routing))
}

/** A rule as a sentence: "Low complexity · with tools → Fast tier". */
export function ruleSummary(rule: RoutingRule, routing: LLMRouting): string {
  const parts: string[] = []
  if (rule.bands?.length) parts.push(t('llm.rule.sum.bands', { bands: rule.bands.map((band) => t(`llm.band.${band}`)).join(', ') }))
  if (rule.tasks?.length) parts.push(rule.tasks.map((task) => t(`llm.task.${task}`)).join(', '))
  if (rule.keywords?.length) parts.push(t('llm.rule.sum.keywords', { keywords: rule.keywords.join(', ') }))
  if (rule.min_tokens) parts.push(t('llm.rule.sum.min', { count: rule.min_tokens }))
  if (rule.max_tokens) parts.push(t('llm.rule.sum.max', { count: rule.max_tokens }))
  if (rule.tools === 'yes') parts.push(t('llm.rule.sum.tools_yes'))
  if (rule.tools === 'no') parts.push(t('llm.rule.sum.tools_no'))
  const when = parts.length > 0 ? parts.join(' · ') : t('llm.rule.sum.always')
  return t('llm.rule.sum.sentence', { when, target: refLabel(rule.target, routing, t('llm.choice.choose')) })
}

/** The first "Router n" no router is called yet. */
export function nextRouterName(routers: readonly LLMRouter[]): string {
  for (let n = routers.length + 1; ; n++) {
    const name = t('llm.router.default_name', { n })
    if (!routers.some((router) => router.name === name)) return name
  }
}
