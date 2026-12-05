<script lang="ts">
  import { Plus } from 'lucide-svelte'
  import { newQuestion } from '../../lib/blocks/survey'
  import { asSurvey, type SurveyQuestion as Question } from '../../lib/blocks/values'
  import { draggable, dropZone, type DragItem } from '../../lib/dnd.svelte'
  import { t } from '../../lib/i18n'
  import { DROP_END, reorder, type DropTarget } from '../../lib/reorder'
  import DropLine from '../DropLine.svelte'
  import SurveyQuestion from './SurveyQuestion.svelte'
  import type { BlockEditorProps } from './types'

  // 1.0's survey: questions and their answers, in one view, each in its
  // own box; a question is written and answered in the same place. A
  // question is dragged by itself; a press in a field types instead.
  let { block, onchange }: BlockEditorProps = $props()

  const questions = $derived(asSurvey(block.value))
  const zone = $derived(`survey:${block.id}`)

  const save = (value: readonly Question[]) => onchange({ value })

  const accepts = (item: DragItem) => item.kind === 'question' && item.zone === zone
  const drop = (item: DragItem, before: DropTarget) => {
    const next = reorder(questions, item.id, before)
    if (next !== questions) save(next)
  }
</script>

<div class="survey">
  {#if questions.length === 0}
    <p class="empty">{t('block.survey.empty')}</p>
  {/if}

  <ul use:dropZone={{ id: zone, accepts, ondrop: drop }}>
    {#each questions as question (question.id)}
      <DropLine {zone} before={question.id} />
      <li use:draggable={{ kind: 'question', id: question.id, zone }}>
        <SurveyQuestion
          {question}
          onchange={(changed) => save(questions.map((other) => (other.id === question.id ? changed : other)))}
          onremove={() => save(questions.filter((other) => other.id !== question.id))}
        />
      </li>
    {/each}
    <DropLine {zone} before={DROP_END} />
  </ul>

  <button class="add" onclick={() => save([...questions, newQuestion()])}><Plus size={14} /> {t('block.survey.add')}</button>
</div>

<style>
  .survey {
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
  }
  .empty {
    margin: 0;
    padding: 0.25rem 0;
    color: var(--text-muted);
    font-size: 0.8rem;
    font-style: italic;
  }
  ul {
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
    margin: 0;
    padding: 0;
    list-style: none;
  }
  ul:empty {
    display: none;
  }
  li {
    padding: 0.5rem;
    background: var(--bg-elevated);
    border: 1px solid var(--border);
    border-radius: 6px;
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
