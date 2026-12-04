<script lang="ts">
  import { t } from '../lib/i18n'

  interface Props {
    message: string
    onretry: () => void
  }
  let { message, onretry }: Props = $props()
</script>

<div class="load-error" role="alert">
  <p>{message}</p>
  <button onclick={onretry}>{t('common.retry')}</button>
</div>

<style>
  .load-error {
    display: grid;
    place-content: center;
    justify-items: center;
    gap: var(--space-4);
    height: 100%;
    padding: var(--space-6);
    text-align: center;
  }
  p {
    max-width: 420px;
    margin: 0;
  }
  button {
    min-height: var(--hit);
    padding: 0 var(--space-4);
    background: var(--accent);
    border: none;
    border-radius: var(--radius);
    color: var(--accent-text);
    cursor: pointer;
  }
</style>
