<script lang="ts" module>
  export interface RadioRow {
    value: string
    label: string
    /** A line under the label saying what picking it means. */
    hint?: string
  }
</script>

<script lang="ts">
  // One choice out of a few, each on its own row with room to say what
  // it means. For a choice among bare words a select does.
  interface Props {
    /** What is being chosen, as the group's name. */
    legend: string
    rows: readonly RadioRow[]
    value: string
    onchange: (value: string) => void
    disabled?: boolean
  }
  let { legend, rows, value, onchange, disabled = false }: Props = $props()

  const name = $props.id()
  let group = $state<HTMLFieldSetElement | null>(null)

  // The mark follows `value`, not the click: a choice the owner turns
  // down (a save that failed) leaves the mark where it was.
  function pick(picked: string): void {
    onchange(picked)
    for (const input of group?.querySelectorAll('input') ?? []) input.checked = input.value === value
  }
</script>

<fieldset class="rows" {disabled} bind:this={group}>
  <legend>{legend}</legend>
  {#each rows as row (row.value)}
    <label class="row">
      <input type="radio" {name} value={row.value} checked={row.value === value} onchange={() => pick(row.value)} />
      <span class="text">
        <span>{row.label}</span>
        {#if row.hint}<span class="hint">{row.hint}</span>{/if}
      </span>
    </label>
  {/each}
</fieldset>

<style>
  .rows {
    display: grid;
    gap: var(--space-1);
    min-width: 0;
    margin: 0;
    padding: 0;
    border: 0;
  }
  legend {
    margin-bottom: var(--space-1);
    padding: 0;
    color: var(--text-body);
    font-weight: 500;
  }
  .row {
    display: flex;
    align-items: flex-start;
    gap: var(--space-2);
    min-height: var(--hit);
    padding: var(--space-1) var(--space-2);
    border: 1px solid var(--border);
    border-radius: var(--radius-sm);
    cursor: pointer;
  }
  .row:has(input:checked) {
    border-color: var(--accent);
    background: var(--bg-subtle);
  }
  .rows:disabled .row {
    cursor: default;
    opacity: 0.6;
  }
  input {
    flex: none;
    margin-top: 0.25em;
  }
  .text {
    display: grid;
    min-width: 0;
  }
  .hint {
    color: var(--text-muted);
    font-size: var(--text-sm);
  }
</style>
