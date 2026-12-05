<script lang="ts" module>
  /** Another way out of a failure: its button's label, and what it does. */
  export interface Way {
    label: string
    run: () => void
  }
</script>

<script lang="ts">
  import { t } from '../lib/i18n'

  // Something couldn't be loaded: why, and a way to try again. Where
  // there are other ways out, they are offered beside it.
  interface Props {
    message: string
    onretry: () => void
    /** Other ways out, each a button. */
    ways?: readonly Way[]
  }
  let { message, onretry, ways = [] }: Props = $props()
</script>

<div class="load-error" role="alert">
  <p>{message}</p>
  <div class="ways">
    <button onclick={onretry}>{t('common.retry')}</button>
    {#each ways as way (way.label)}
      <button class="other" onclick={way.run}>{way.label}</button>
    {/each}
  </div>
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
  .ways {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-2);
    justify-content: center;
  }
  .other {
    background: var(--bg-elevated);
    border: 1px solid var(--border);
    color: var(--text-primary);
  }
  button {
    min-height: var(--hit);
    padding: 0 var(--space-4);
    background: var(--accent);
    border: none;
    border-radius: var(--radius);
    color: var(--on-color);
    cursor: pointer;
  }
</style>
