<script lang="ts">
  import { takesType, toggleType } from '../lib/acceptedTypes'
  import type { CardTypeInfo } from '../lib/api/contract.gen'
  import { t } from '../lib/i18n'

  // 1.0's Accepted Card Types in project settings: a box per card type,
  // each with its colour, all ticked while the category takes any.
  interface Props {
    cardTypes: readonly CardTypeInfo[]
    /** The type ids taken; empty for any. */
    accepted: readonly string[]
    onchange: (accepted: string[]) => void
  }
  let { cardTypes, accepted, onchange }: Props = $props()

  const ids = $derived(cardTypes.map((type) => type.id))
</script>

<div class="types-field" role="group" aria-label={t('project_settings.accepted_types')}>
  <span class="field-label">{t('project_settings.accepted_types')}</span>
  <span class="field-hint">{t('project_settings.accepted_types_hint')}</span>
  <div class="type-checks">
    {#each cardTypes as type (type.id)}
      <label class="type-check">
        <input type="checkbox" checked={takesType(accepted, type.id)} onchange={() => onchange(toggleType(ids, accepted, type.id))} />
        <span class="type-dot" style:background={type.color}></span>
        {type.label}
      </label>
    {/each}
  </div>
</div>

<style>
  /* 1.0's ProjectSettingsDialog type checks. */
  .types-field {
    display: flex;
    flex-direction: column;
    gap: 0.2rem;
  }
  .field-label {
    color: var(--text-secondary);
    font-size: 0.75rem;
    font-weight: 500;
  }
  .field-hint {
    color: var(--text-muted);
    font-size: 0.7rem;
  }
  .type-checks {
    display: flex;
    flex-wrap: wrap;
    gap: 0.4rem;
    margin-top: 0.2rem;
  }
  .type-check {
    display: flex;
    align-items: center;
    gap: 0.25rem;
    color: var(--text-body);
    font-size: 0.78rem;
    cursor: pointer;
  }
  .type-check input {
    accent-color: var(--accent);
  }
  .type-dot {
    flex-shrink: 0;
    width: 8px;
    height: 8px;
    border-radius: 50%;
  }
</style>
