<script lang="ts">
  import { Plus, Trash2 } from 'lucide-svelte'
  import { addOption, answer, chosenOptions, choose, optionsOf, removeOption, renameOption, retype, setMulti } from '../../lib/blocks/survey'
  import { asNumber, asText, maxStars, SURVEY_KINDS, type SurveyQuestion } from '../../lib/blocks/values'
  import { t } from '../../lib/i18n'
  import DraftField from '../DraftField.svelte'
  import Stars from '../Stars.svelte'

  // One question of a survey: what it asks, what kind of answer it takes,
  // and the answer, all edited where they are shown.
  interface Props {
    question: SurveyQuestion
    onchange: (question: SurveyQuestion) => void
    onremove: () => void
  }
  let { question, onchange, onremove }: Props = $props()

  const options = $derived(optionsOf(question))
  const chosen = $derived(chosenOptions(question))

  function setKind(value: string): void {
    const kind = SURVEY_KINDS.find((candidate) => candidate === value)
    if (kind) onchange(retype(question, kind))
  }
</script>

<div class="question">
  <div class="head">
    <DraftField value={question.prompt} label={t('block.survey.prompt')} placeholder={t('block.survey.prompt_placeholder')} oncommit={(prompt) => onchange({ ...question, prompt })} />
    <select class="field kind" aria-label={t('block.survey.kind')} value={question.type} onchange={(event) => setKind(event.currentTarget.value)}>
      {#each SURVEY_KINDS as kind (kind)}
        <option value={kind}>{t(`block.survey.kinds.${kind}`)}</option>
      {/each}
    </select>
    <button class="icon-btn small danger" title={t('block.survey.remove')} aria-label={t('block.survey.remove')} onclick={onremove}><Trash2 size={14} /></button>
  </div>

  {#if question.type === 'text'}
    <DraftField value={asText(question.answer)} label={t('block.survey.answer')} placeholder={t('block.survey.answer_placeholder')} multiline oncommit={(text) => onchange(answer(question, text))} />
  {:else if question.type === 'rating'}
    <Stars value={asNumber(question.answer)} max={maxStars(question.max)} onrate={(value) => onchange(answer(question, value))} />
  {:else}
    <label class="multi">
      <input type="checkbox" checked={question.multi === true} onchange={(event) => onchange(setMulti(question, event.currentTarget.checked))} />
      {t('block.survey.multi')}
    </label>
    <ul>
      {#each options as option (option)}
        <li>
          <input type={question.multi ? 'checkbox' : 'radio'} name={question.id} aria-label={option} checked={chosen.includes(option)} onchange={() => onchange(choose(question, option))} />
          <DraftField value={option} label={t('block.survey.option')} placeholder={t('block.survey.option')} oncommit={(text) => onchange(renameOption(question, option, text))} />
          <button class="icon-btn small danger" title={t('block.survey.remove_option')} aria-label={t('block.survey.remove_option')} onclick={() => onchange(removeOption(question, option))}><Trash2 size={14} /></button>
        </li>
      {/each}
    </ul>
    <button class="btn add" onclick={() => onchange(addOption(question))}><Plus size={14} />{t('block.survey.add_option')}</button>
  {/if}
</div>

<style>
  .question {
    display: flex;
    flex: 1;
    flex-direction: column;
    align-items: flex-start;
    gap: var(--space-2);
    min-width: 0;
  }
  .head {
    display: flex;
    align-items: center;
    gap: var(--space-1);
    width: 100%;
  }
  .kind {
    flex: none;
    width: auto;
  }
  .multi,
  li {
    display: flex;
    align-items: center;
    gap: var(--space-2);
  }
  .multi {
    color: var(--text-secondary);
    font-size: var(--text-sm);
    cursor: pointer;
  }
  ul {
    display: flex;
    flex-direction: column;
    gap: var(--space-1);
    width: 100%;
    margin: 0;
    padding: 0;
    list-style: none;
  }
  input[type='checkbox'],
  input[type='radio'] {
    flex: none;
    width: 16px;
    height: 16px;
    margin: 0;
    accent-color: var(--accent);
    cursor: pointer;
  }
</style>
