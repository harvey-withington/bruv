<script lang="ts">
  import { t } from '../lib/i18n'
  import Spinner from './Spinner.svelte'

  // Waiting for someone at a paired device to choose Allow.
  interface Props {
    /** What to choose Allow for, and where. */
    hint: string
  }
  let { hint }: Props = $props()
</script>

<div class="waiting" role="status">
  <p class="headline"><Spinner size={16} />{t('connect.waiting')}</p>
  <p class="form-hint">{hint}</p>
</div>

<style>
  p {
    margin: 0;
  }
  .waiting {
    display: grid;
    gap: var(--space-2);
  }
  .headline {
    display: flex;
    gap: var(--space-2);
    align-items: center;
    color: var(--text-primary);
    font-weight: 500;
  }
</style>
