<script lang="ts">
  import type { LLMProviderSummary, LLMRouting, ModelRef } from '../../lib/api/contract.gen'
  import { t } from '../../lib/i18n'
  import { choiceGroups, isMissing, modelLabel, parseRef, refTo, TIERS, type MoreChoices } from '../../lib/llm/refs'

  // The one picker for "which model serves this": a task, the default, a
  // rule's target, a router's fallback. Models sit under their providers;
  // routers and tiers are offered where the setting takes them, and more
  // choices of the setting's own (an agent's CLIs) after them.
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
    /** field: a form's select, as 1.0's; chip: the small rounded one in a chat's header. */
    variant?: 'field' | 'chip'
    more?: MoreChoices
  }
  let { value, routing, providers, label, onchange, inheritLabel, routers = true, tiers = false, disabled = false, variant = 'field', more }: Props = $props()

  const groups = $derived(choiceGroups(routing, providers, value))
  // A choice that is none of the routing's and none of the more is gone too.
  const missing = $derived(isMissing(value, routing) || (!!value && !parseRef(value) && !more?.options.some((option) => option.value === value)))
</script>

<select class="model-choice {variant}" aria-label={label} title={variant === 'chip' ? label : undefined} {value} {disabled} onchange={(event) => onchange(event.currentTarget.value)}>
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
  {#if more && more.options.length > 0}
    <optgroup label={more.label}>
      {#each more.options as option (option.value)}
        <option value={option.value}>{option.label}</option>
      {/each}
    </optgroup>
  {/if}
</select>

<style>
  .model-choice {
    min-width: 0;
    max-width: 100%;
    color: var(--text-body);
    font-family: inherit;
    cursor: pointer;
  }
  .model-choice:focus {
    border-color: var(--accent);
    outline: none;
  }
  .model-choice:disabled {
    opacity: 0.5;
    cursor: default;
  }
  /* The popup list: the theme's own colours, never the chip's see-through background or muted text. */
  .model-choice :global(option),
  .model-choice :global(optgroup) {
    background-color: var(--bg-elevated);
    color: var(--text-primary);
  }
  .model-choice :global(optgroup) {
    color: var(--text-secondary);
  }
  .field {
    padding: 0.35rem 0.5rem;
    background: var(--bg-surface);
    border: 1px solid var(--border);
    border-radius: 5px;
    font-size: 0.82rem;
  }
  .chip {
    max-width: 11rem;
    padding: 0.1rem 0.35rem;
    background: transparent;
    border: 1px solid var(--border-muted);
    border-radius: 999px;
    color: var(--text-muted);
    font-size: 0.7rem;
    text-overflow: ellipsis;
  }
  .chip:hover {
    border-color: var(--border);
    color: var(--text-primary);
  }
</style>
