<script lang="ts">
  import type { LLMRouting, RoutePreview, Task } from '../../lib/api/contract.gen'
  import { t } from '../../lib/i18n'
  import { modelLabel, TASKS } from '../../lib/llm/refs'
  import { errorMessage } from '../../lib/toast.svelte'

  // Try it: type a message and see how the router scores it and which
  // model it would pick, against the routing as it stands. No model is
  // called. It asks again a moment after anything changes.
  interface Props {
    /** The routing on show: what the pick is named from, and what a change to asks again. */
    routing: LLMRouting
    /** Asks the server; rejects with why it couldn't say. */
    preview: (task: Task, message: string, toolsOffered: boolean) => Promise<RoutePreview>
    /** How long after the last change it asks, in milliseconds. */
    delay?: number
  }
  let { routing, preview, delay = 250 }: Props = $props()

  let task = $state<Task>('card_chat')
  let message = $state('')
  let tools = $state(true)
  let result = $state<RoutePreview | null>(null)
  let failure = $state('')
  /** Only the answer to the latest question is shown. */
  let asked = 0

  $effect(() => {
    const question = { task, message, tools }
    void JSON.stringify(routing) // any change to the routing asks again
    const turn = ++asked
    if (!question.message.trim()) {
      result = null
      failure = ''
      return
    }
    const timer = setTimeout(async () => {
      try {
        const answer = await preview(question.task, question.message, question.tools)
        if (turn !== asked) return
        result = answer
        failure = ''
      } catch (error) {
        if (turn === asked) failure = errorMessage(error)
      }
    }, delay)
    return () => clearTimeout(timer)
  })

  const picked = $derived(result ? routing.models.find((model) => model.id === result?.model_id) : undefined)
  const via = $derived.by(() => {
    if (!result?.via) return t('llm.try.no_model')
    if (result.via === 'rule') return t('llm.try.via_rule', { rule: result.rule_name || t('llm.rule.position', { n: result.rule_index ?? 0 }) })
    return t(`llm.try.via.${result.via}`)
  })
  const signed = (points: number): string => (points > 0 ? `+${points}` : String(points))
</script>

<div class="try">
  <div class="controls">
    <select class="field" aria-label={t('llm.try.task')} bind:value={task}>
      {#each TASKS as option (option)}
        <option value={option}>{t(`llm.task.${option}`)}</option>
      {/each}
    </select>
    <label><input type="checkbox" bind:checked={tools} />{t('llm.try.tools')}</label>
  </div>
  <textarea class="field" rows="2" aria-label={t('llm.try.message')} placeholder={t('llm.try.placeholder')} bind:value={message}></textarea>
  {#if failure}
    <p class="form-failure" role="alert">{t('llm.try.failed', { error: failure })}</p>
  {:else if result}
    <div class="result" role="status">
      <p><strong>{picked ? modelLabel(picked) : t('llm.try.nothing')}</strong> <span class="via">{via}</span></p>
      <p class="form-hint">{t('llm.try.complexity', { band: t(`llm.band.${result.assessment.band}`), score: result.assessment.score })}</p>
      <ul>
        {#each result.assessment.signals as signal (signal.key)}
          <li><span class="points" class:minus={signal.points < 0}>{signed(signal.points)}</span> {t(`llm.signal.${signal.key}`)}{signal.detail ? ` (${signal.detail})` : ''}</li>
        {/each}
      </ul>
    </div>
  {/if}
</div>

<style>
  .try {
    display: grid;
    gap: var(--space-2);
  }
  .controls {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-3);
  }
  .controls label {
    display: inline-flex;
    align-items: center;
    gap: var(--space-1);
    min-height: var(--hit);
    cursor: pointer;
  }
  .controls input {
    margin: 0;
    accent-color: var(--accent);
  }
  textarea {
    resize: vertical;
  }
  .form-failure {
    margin: 0;
  }
  .result {
    padding: var(--space-2);
    background: var(--bg-elevated);
    border: 1px solid var(--border-muted);
    border-radius: var(--radius-sm);
  }
  .result p {
    margin: 0;
  }
  .via {
    color: var(--text-secondary);
  }
  ul {
    margin: var(--space-1) 0 0;
    padding: 0;
    font-size: var(--text-sm);
    list-style: none;
  }
  .points {
    display: inline-block;
    min-width: 2.5em;
    color: var(--success);
    font-family: monospace;
  }
  .points.minus {
    color: var(--danger);
  }
</style>
