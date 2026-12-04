<script lang="ts">
  import { Check, LoaderCircle } from 'lucide-svelte'
  import { t } from '../lib/i18n'

  // Says that a change is on its way to the vault, then that it got
  // there. Nothing in a card has a Save button; this is the reassurance.
  interface Props {
    saving: boolean
    /** How long "Saved" stays. */
    lingerMs?: number
  }
  let { saving, lingerMs = 2500 }: Props = $props()

  let saved = $state(false)
  let wasSaving = false

  $effect(() => {
    if (saving) {
      wasSaving = true
      saved = false
      return
    }
    if (!wasSaving) return
    wasSaving = false
    saved = true
    const timer = setTimeout(() => (saved = false), lingerMs)
    return () => clearTimeout(timer)
  })
</script>

<span class="save" role="status">
  {#if saving}
    <span class="spin"><LoaderCircle size={12} /></span>{t('save.saving')}
  {:else if saved}
    <Check size={12} />{t('save.saved')}
  {/if}
</span>

<style>
  .save {
    display: inline-flex;
    align-items: center;
    gap: var(--space-1);
    color: var(--text-muted);
    font-size: var(--text-sm);
  }
  .spin {
    display: grid;
    animation: spin 1s linear infinite;
  }
  @keyframes spin {
    to {
      transform: rotate(360deg);
    }
  }
</style>
