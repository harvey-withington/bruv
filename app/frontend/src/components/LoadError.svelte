<script lang="ts" module>
  /** Another way out of a failure: its button's label, and what it does. */
  export interface Way {
    label: string
    run: () => void
  }
</script>

<script lang="ts">
  import { t } from '../lib/i18n'

  // 1.0's load error: something couldn't be loaded, in red, and a small
  // button to try again. Where there are other ways out, they are offered
  // beside it in the same style.
  interface Props {
    message: string
    onretry: () => void
    /** Other ways out, each a button. */
    ways?: readonly Way[]
  }
  let { message, onretry, ways = [] }: Props = $props()
</script>

<div class="load-error" role="alert">
  <span class="load-error-text">{message}</span>
  <div class="ways">
    <button class="retry-btn" onclick={onretry}>{t('common.retry')}</button>
    {#each ways as way (way.label)}
      <button class="retry-btn" onclick={way.run}>{way.label}</button>
    {/each}
  </div>
</div>

<style>
  .load-error {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 0.5rem;
    height: 100%;
    padding: 2rem;
    color: var(--text-muted);
    text-align: center;
  }
  .load-error-text {
    max-width: 36rem;
    color: var(--danger);
    overflow-wrap: anywhere;
    user-select: text;
  }
  .ways {
    display: flex;
    flex-wrap: wrap;
    justify-content: center;
    gap: 0.5rem;
  }
  .retry-btn {
    padding: 0.3rem 0.75rem;
    background: var(--bg-surface);
    border: 1px solid var(--border-muted);
    border-radius: 5px;
    color: var(--text-body);
    font-size: 0.75rem;
    cursor: pointer;
    transition:
      border-color var(--duration-normal),
      color var(--duration-normal);
  }
  .retry-btn:hover {
    border-color: var(--accent);
    color: var(--accent);
  }
</style>
