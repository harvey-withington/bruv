<script lang="ts">
  import type { LLMProviderSummary, LLMRouting, ModelRef } from '../../lib/api/contract.gen'
  import { t } from '../../lib/i18n'
  import { choiceGroups, isMissing, modelLabel, refTo, TIERS } from '../../lib/llm/refs'

  // The one picker for "which model serves this": a task, the default, a
  // rule's target, a router's fallback. Models sit under their providers;
  // routers and tiers are offered where the setting takes them.
  interface Props {
    value: ModelRef
    routing: LLMRouting
    providers: readonly LLMProviderSummary[]
    /** What is being chosen, for assistive tech. */
    label: string
    onchange: (ref: ModelRef) => void
    /** What the empty choice says ("Default (…)"); without it a choice has to be made. */
    inheritLabel?: string
    routers?: boolean
    tiers?: boolean
    disabled?: boolean
  }
  let { value, routing, providers, label, onchange, inheritLabel, routers = true, tiers = false, disabled = false }: Props = $props()

  const groups = $derived(choiceGroups(routing, providers, value))
  const missing = $derived(isMissing(value, routing))
</script>

<select class="field" aria-label={label} {value} {disabled} onchange={(event) => onchange(event.currentTarget.value)}>
  {#if inheritLabel !== undefined}
    <option value="">{inheritLabel}</option>
  {:else if !value}
    <option value="" disabled>{t('llm.choice.choose')}</option>
  {/if}
  {#if missing}
    <option {value}>{t('llm.choice.missing')}</option>
  {/if}
  {#each groups as group (group.id)}
    <optgroup label={group.label}>
      {#each group.models as model (model.id)}
        <option value={refTo('model', model.id)}>{model.enabled ? modelLabel(model) : t('llm.choice.off', { name: modelLabel(model) })}</option>
      {/each}
    </optgroup>
  {/each}
  {#if tiers}
    <optgroup label={t('llm.choice.tiers')}>
      {#each TIERS as tier (tier)}
        <option value={refTo('tier', tier)}>{t(`llm.tier.${tier}`)}</option>
      {/each}
    </optgroup>
  {/if}
  {#if routers && routing.routers.length > 0}
    <optgroup label={t('llm.choice.routers')}>
      {#each routing.routers as router (router.id)}
        <option value={refTo('router', router.id)}>{t('llm.choice.router', { name: router.name })}</option>
      {/each}
    </optgroup>
  {/if}
</select>

<style>
  select {
    min-width: 0;
    max-width: 100%;
  }
</style>
