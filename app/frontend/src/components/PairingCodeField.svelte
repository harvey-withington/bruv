<script lang="ts">
  import { t } from '../lib/i18n'

  // The pairing code a paired device shows, typed in: connecting a
  // browser, or asking a paired device to approve an assistant's sign-in.
  interface Props {
    value: string
    disabled?: boolean
    /** What the code is for and where to get one. */
    hint: string
  }
  let { value = $bindable(), disabled = false, hint }: Props = $props()

  const id = $props.id()
</script>

<label class="form-label" for={id}>{t('connect.code')}</label>
<input {id} class="field code" type="text" autocomplete="off" autocapitalize="characters" spellcheck="false" {disabled} bind:value />
<p class="form-hint">{hint}</p>

<style>
  .code {
    font-family: var(--font-mono);
    letter-spacing: 0.15em;
    text-transform: uppercase;
  }
  p {
    margin: 0;
  }
</style>
