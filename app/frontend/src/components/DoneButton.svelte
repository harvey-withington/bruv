<script lang="ts">
  import { Check } from 'lucide-svelte'
  import { t } from '../lib/i18n'

  // The tick that ends an edit in place on a phone, where Enter is a
  // newline. It commits on its click, while it is still there to take it:
  // ending the edit on the press took the button away, and the rest of the
  // tap landed on the text it was editing, opening the edit again. Pressing
  // it leaves focus in the field, so the field's blur doesn't end the edit
  // first; `onpress` says when a press is under way, for a browser that
  // moves focus anyway.
  interface Props {
    ondone: () => void
    onpress?: (pressing: boolean) => void
  }
  let { ondone, onpress }: Props = $props()
</script>

<button
  class="icon-btn"
  title={t('common.done')}
  aria-label={t('common.done')}
  onpointerdown={() => onpress?.(true)}
  onpointercancel={() => onpress?.(false)}
  onmousedown={(event) => event.preventDefault()}
  onclick={ondone}><Check size={16} /></button
>
