<script lang="ts">
  // An on/off switch. `label` names it for assistive tech; `text` is what
  // is shown beside it, when anything is.
  interface Props {
    checked: boolean
    label: string
    text?: string
    disabled?: boolean
    onchange: (checked: boolean) => void
  }
  let { checked, label, text = '', disabled = false, onchange }: Props = $props()
</script>

<button class="toggle" role="switch" aria-checked={checked} aria-label={label} {disabled} onclick={() => onchange(!checked)}>
  <span class="track" class:on={checked}><span class="thumb"></span></span>
  {#if text}<span>{text}</span>{/if}
</button>

<style>
  .toggle {
    display: inline-flex;
    align-items: center;
    gap: var(--space-2);
    min-height: var(--hit);
    padding: 0;
    background: none;
    border: none;
    color: var(--text-body);
    cursor: pointer;
  }
  .toggle:disabled {
    opacity: 0.5;
    cursor: default;
  }
  .track {
    display: flex;
    width: 34px;
    height: 20px;
    padding: 2px;
    background: var(--border);
    border-radius: 10px;
    transition: background var(--duration-fast);
  }
  .track.on {
    background: var(--accent);
  }
  .thumb {
    width: 16px;
    height: 16px;
    background: var(--on-color);
    border-radius: 50%;
    transition: transform var(--duration-fast);
  }
  .on .thumb {
    transform: translateX(14px);
  }
</style>
