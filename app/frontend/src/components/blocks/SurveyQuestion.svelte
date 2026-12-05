<script lang="ts">
  import { Plus, Trash2 } from 'lucide-svelte'
  import { addOption, answer, chosenOptions, choose, optionsOf, removeOption, renameOption, retype, setMulti } from '../../lib/blocks/survey'
  import { asNumber, asText, maxStars, SURVEY_KINDS, type SurveyQuestion } from '../../lib/blocks/values'
  import { t } from '../../lib/i18n'
  import DraftField from '../DraftField.svelte'

  // One question of a survey, as 1.0's: what it asks, what kind of answer
  // it takes, and the answer (★s for a rating), all edited where they are
  // shown.
  interface Props {
    question: SurveyQuestion
    onchange: (question: SurveyQuestion) => void
    onremove: () => void
  }
  let { question, onchange, onremove }: Props = $props()

  const options = $derived(optionsOf(question))
  const chosen = $derived(chosenOptions(question))
  const max = $derived(maxStars(question.max))
  const stars = $derived(Array.from({ length: max }, (_, index) => index + 1))
  const rating = $derived(asNumber(question.answer))

  function setKind(value: string): void {
    const kind = SURVEY_KINDS.find((candidate) => candidate === value)
    if (kind) onchange(retype(question, kind))
  }
</script>

<div class="question">
  <div class="head">
    <span class="prompt">
      <DraftField value={question.prompt} label={t('block.survey.prompt')} placeholder={t('block.survey.prompt_placeholder')} oncommit={(prompt) => onchange({ ...question, prompt })} />
    </span>
    <select class="kind" aria-label={t('block.survey.kind')} value={question.type} onchange={(event) => setKind(event.currentTarget.value)}>
      {#each SURVEY_KINDS as kind (kind)}
        <option value={kind}>{t(`block.survey.kinds.${kind}`)}</option>
      {/each}
    </select>
    <button class="remove" title={t('block.survey.remove')} aria-label={t('block.survey.remove')} onclick={onremove}><Trash2 size={12} /></button>
  </div>

  {#if question.type === 'text'}
    <span class="answer">
      <DraftField value={asText(question.answer)} label={t('block.survey.answer')} placeholder={t('block.survey.answer_placeholder')} multiline oncommit={(text) => onchange(answer(question, text))} />
    </span>
  {:else if question.type === 'rating'}
    <div class="rating">
      {#each stars as star (star)}
        <button class="star" class:filled={rating >= star} aria-label={t('rating.rate', { value: star, max })} aria-pressed={star === rating} onclick={() => onchange(answer(question, star === rating ? 0 : star))}>★</button>
      {/each}
    </div>
  {:else}
    <div class="choices">
      <label class="multi">
        <input type="checkbox" checked={question.multi === true} onchange={(event) => onchange(setMulti(question, event.currentTarget.checked))} />
        <span>{t('block.survey.multi')}</span>
      </label>
      {#each options as option (option)}
        <div class="option">
          <input type={question.multi ? 'checkbox' : 'radio'} name={question.id} aria-label={option} checked={chosen.includes(option)} onchange={() => onchange(choose(question, option))} />
          <span class="option-text">
            <DraftField value={option} label={t('block.survey.option')} placeholder={t('block.survey.option')} oncommit={(text) => onchange(renameOption(question, option, text))} />
          </span>
          <button class="remove" title={t('block.survey.remove_option')} aria-label={t('block.survey.remove_option')} onclick={() => onchange(removeOption(question, option))}><Trash2 size={10} /></button>
        </div>
      {/each}
      <button class="add" onclick={() => onchange(addOption(question))}><Plus size={12} /> {t('block.survey.add_option')}</button>
    </div>
  {/if}
</div>

<style>
  .question {
    display: flex;
    flex-direction: column;
    gap: 0.4rem;
    min-width: 0;
  }
  .head {
    display: flex;
    align-items: center;
    gap: 0.4rem;
  }
  .prompt,
  .answer,
  .option-text {
    display: flex;
    flex: 1;
    min-width: 0;
  }
  .prompt :global(.field) {
    min-height: 0;
    padding: 0.3rem 0.5rem;
    background: var(--bg-surface);
    border-color: transparent;
    border-radius: 4px;
    font-size: 0.9rem;
    font-weight: 500;
  }
  .kind {
    padding: 0.25rem 0.4rem;
    background: var(--bg-surface);
    border: 1px solid var(--border);
    border-radius: 4px;
    color: var(--text-body);
    font-size: 0.8rem;
    cursor: pointer;
  }
  .remove {
    display: flex;
    align-items: center;
    padding: 0.2rem;
    background: none;
    border: none;
    border-radius: 3px;
    color: var(--text-muted);
    line-height: 1;
    cursor: pointer;
  }
  .remove:hover {
    background: var(--bg-surface);
    color: var(--danger);
  }
  .answer :global(.field) {
    padding: 0.4rem 0.5rem;
    background: var(--bg-surface);
    border-radius: 4px;
    font-size: 0.85rem;
  }
  .rating {
    display: flex;
    gap: 0.2rem;
  }
  .star {
    padding: 0 0.1rem;
    background: none;
    border: none;
    color: var(--text-faint);
    font-size: 1.2rem;
    line-height: 1;
    cursor: pointer;
  }
  .star.filled,
  .star:hover {
    color: var(--warning);
  }
  .choices {
    display: flex;
    flex-direction: column;
    gap: 0.3rem;
  }
  .multi {
    display: flex;
    align-items: center;
    gap: 0.3rem;
    color: var(--text-muted);
    font-size: 0.75rem;
    cursor: pointer;
  }
  .option {
    display: flex;
    align-items: center;
    gap: 0.4rem;
  }
  .option-text :global(.field) {
    min-height: 0;
    padding: 0.25rem 0.4rem;
    background: transparent;
    border-color: transparent;
    border-radius: 3px;
    color: var(--text-body);
    font-size: 0.85rem;
  }
  .option-text :global(.field:focus) {
    background: var(--bg-surface);
    border-color: var(--border);
  }
  .add {
    display: flex;
    align-self: flex-start;
    align-items: center;
    gap: 0.3rem;
    padding: 0.35rem 0.6rem;
    background: none;
    border: 1px dashed var(--border);
    border-radius: 4px;
    color: var(--text-muted);
    font-size: 0.8rem;
    cursor: pointer;
  }
  .add:hover {
    background: var(--bg-surface);
    border-color: var(--accent);
    color: var(--accent);
  }
</style>
