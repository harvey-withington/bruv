<script lang="ts">
  import { Eye, EyeOff } from 'lucide-svelte'
  import { t } from '../lib/i18n'

  // A field for a password or a token: hidden as it is typed, with a
  // button to look at it. Its label is the caller's, pointed at `id`.
  interface Props {
    id: string
    value: string | undefined
    placeholder?: string
  }
  let { id, value = $bindable(), placeholder = '' }: Props = $props()

  let shown = $state(false)
</script>

<div class="secret">
  <input {id} class="field" type={shown ? 'text' : 'password'} autocomplete="off" spellcheck="false" {placeholder} bind:value />
  <button class="icon-btn" type="button" aria-pressed={shown} title={t(shown ? 'secret.hide' : 'secret.show')} aria-label={t(shown ? 'secret.hide' : 'secret.show')} onclick={() => (shown = !shown)}>
    {#if shown}<EyeOff size={16} />{:else}<Eye size={16} />{/if}
  </button>
</div>

<style>
  .secret {
    display: flex;
    gap: var(--space-1);
  }
  .field {
    flex: 1;
    min-width: 0;
  }
</style>
