<script lang="ts">
  import { GripVertical, Plus } from 'lucide-svelte'
  import { newQuestion } from '../../lib/blocks/survey'
  import { asSurvey, type SurveyQuestion as Question } from '../../lib/blocks/values'
  import { draggable, dropZone, type DragItem } from '../../lib/dnd.svelte'
  import { t } from '../../lib/i18n'
  import { DROP_END, reorder, type DropTarget } from '../../lib/reorder'
  import DropLine from '../DropLine.svelte'
  import SurveyQuestion from './SurveyQuestion.svelte'
  import type { BlockEditorProps } from './types'

  // Questions and their answers, in one view: a question is written and
  // answered in the same place. Questions are dragged by their grip, since
  // everything else in one is somewhere to type or click.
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

{#if questions.length === 0}
  <p class="empty-note">{t('block.survey.empty')}</p>
{/if}

<ul use:dropZone={{ id: zone, accepts, ondrop: drop }}>
  {#each questions as question (question.id)}
    <DropLine {zone} before={question.id} />
    <li use:draggable={{ kind: 'question', id: question.id, zone, handle: '.grip' }}>
      <span class="grip" title={t('common.drag')}><GripVertical size={14} /></span>
      <SurveyQuestion
        {question}
        onchange={(changed) => save(questions.map((other) => (other.id === question.id ? changed : other)))}
        onremove={() => save(questions.filter((other) => other.id !== question.id))}
      />
    </li>
  {/each}
  <DropLine {zone} before={DROP_END} />
</ul>

<button class="btn" onclick={() => save([...questions, newQuestion()])}><Plus size={14} />{t('block.survey.add')}</button>

<style>
  ul {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
    margin: var(--space-1) 0 var(--space-2);
    padding: 0;
    list-style: none;
  }
  li {
    display: flex;
    align-items: flex-start;
    gap: var(--space-1);
    padding: var(--space-2);
    border: 1px solid var(--border-muted);
    border-radius: var(--radius-sm);
  }
  li .grip {
    min-height: var(--hit);
  }
</style>
