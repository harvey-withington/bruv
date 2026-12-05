<script lang="ts">
  import type { LLMRouting, RoutePreview, Task } from '../../lib/api/contract.gen'
  import { t } from '../../lib/i18n'
  import { modelLabel, TASKS } from '../../lib/llm/refs'
  import { errorMessage } from '../../lib/toast.svelte'

  // Try it, as 1.0's: type a message and see how the router scores it and which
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
  <div class="try-controls">
    <select aria-label={t('llm.try.task')} bind:value={task}>
      {#each TASKS as option (option)}
        <option value={option}>{t(`llm.task.${option}`)}</option>
      {/each}
    </select>
    <label class="try-tools"><input type="checkbox" bind:checked={tools} /> {t('llm.try.tools')}</label>
  </div>
  <textarea rows="2" aria-label={t('llm.try.message')} placeholder={t('llm.try.placeholder')} bind:value={message}></textarea>
  {#if failure}
    <p class="try-error" role="alert">{t('llm.try.failed', { error: failure })}</p>
  {:else if result}
    <div class="try-result" role="status">
      <div class="try-pick">
        <strong>{picked ? modelLabel(picked) : t('llm.try.nothing')}</strong>
        <span>{via}</span>
      </div>
      <div class="try-score">{t('llm.try.complexity', { band: t(`llm.band.${result.assessment.band}`), score: result.assessment.score })}</div>
      <ul class="try-signals">
        {#each result.assessment.signals as signal (signal.key)}
          <li><span class="pts" class:neg={signal.points < 0}>{signed(signal.points)}</span> {t(`llm.signal.${signal.key}`)}{signal.detail ? ` (${signal.detail})` : ''}</li>
        {/each}
      </ul>
    </div>
  {/if}
</div>

<style>
  .try {
    display: flex;
    flex-direction: column;
    gap: 0.35rem;
  }
  .try-controls {
    display: flex;
    align-items: center;
    gap: 0.6rem;
  }
  .try-tools {
    display: flex;
    align-items: center;
    gap: 0.25rem;
    color: var(--text-secondary);
    font-size: 0.75rem;
  }
  .try-tools input {
    margin: 0;
  }
  textarea,
  select {
    padding: 0.3rem 0.45rem;
    background: var(--bg-base);
    border: 1px solid var(--border);
    border-radius: 5px;
    color: var(--text-primary);
    font-size: 0.8rem;
    outline: none;
    resize: vertical;
  }
  textarea:focus,
  select:focus {
    border-color: var(--accent);
  }
  .try-error {
    margin: 0;
    color: var(--danger);
    font-size: 0.75rem;
    overflow-wrap: anywhere;
  }
  .try-result {
    padding: 0.45rem 0.55rem;
    background: color-mix(in srgb, var(--accent) 7%, transparent);
    border-radius: 6px;
    color: var(--text-body);
    font-size: 0.78rem;
  }
  .try-pick {
    display: flex;
    flex-wrap: wrap;
    align-items: baseline;
    gap: 0.5rem;
  }
  .try-pick span,
  .try-score {
    color: var(--text-secondary);
  }
  .try-signals {
    margin: 0.25rem 0 0;
    padding-left: 0;
    color: var(--text-muted);
    font-size: 0.72rem;
    list-style: none;
  }
  .pts {
    display: inline-block;
    min-width: 2.2em;
    color: var(--success);
    font-variant-numeric: tabular-nums;
  }
  .pts.neg {
    color: var(--danger);
  }
</style>
