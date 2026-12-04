// Every change to one survey question, as a pure function: the question
// in, the question as changed out. A change that alters nothing returns
// the question it was given.
import { t } from '../i18n'
import { DEFAULT_MAX_STARS, newId, type SurveyAnswer, type SurveyKind, type SurveyQuestion } from './values'

export function newQuestion(): SurveyQuestion {
  return { id: newId('sq'), prompt: '', type: 'text' }
}

function unanswered(question: SurveyQuestion): SurveyQuestion {
  const { answer: _dropped, ...rest } = question
  return rest
}

/** A question's options, each once: they are told apart by their text. */
export function optionsOf(question: SurveyQuestion): string[] {
  return [...new Set(question.options ?? [])]
}

/** The options ticked: one for a single choice, any number for a multiple one. */
export function chosenOptions(question: SurveyQuestion): string[] {
  if (Array.isArray(question.answer)) return question.answer
  return typeof question.answer === 'string' && question.answer !== '' ? [question.answer] : []
}

function nextOptionName(options: readonly string[]): string {
  for (let n = options.length + 1; ; n++) {
    const name = t('block.default_option', { n })
    if (!options.includes(name)) return name
  }
}

/** Changes what kind of question it is. The answer does not carry over; options a choice had are kept. */
export function retype(question: SurveyQuestion, type: SurveyKind): SurveyQuestion {
  if (type === question.type) return question
  const next: SurveyQuestion = { ...unanswered(question), type }
  if (type === 'rating') next.max = DEFAULT_MAX_STARS
  if (type === 'choice' && optionsOf(question).length === 0) next.options = [1, 2].map((n) => t('block.default_option', { n }))
  return next
}

/** Allows one answer or several. The answer does not carry over. */
export function setMulti(question: SurveyQuestion, multi: boolean): SurveyQuestion {
  if (multi === (question.multi === true)) return question
  return { ...unanswered(question), multi }
}

/** Sets the answer; an empty one leaves the question unanswered. */
export function answer(question: SurveyQuestion, value: SurveyAnswer): SurveyQuestion {
  if (value === '' || value === 0 || (Array.isArray(value) && value.length === 0)) return unanswered(question)
  return { ...question, answer: value }
}

/** Ticks an option: the one answer of a single choice, or one more (or one fewer) of a multiple one. */
export function choose(question: SurveyQuestion, option: string): SurveyQuestion {
  if (!question.multi) return answer(question, option)
  const chosen = chosenOptions(question)
  return answer(question, chosen.includes(option) ? chosen.filter((other) => other !== option) : [...chosen, option])
}

export function addOption(question: SurveyQuestion): SurveyQuestion {
  const options = optionsOf(question)
  return { ...question, options: [...options, nextOptionName(options)] }
}

/** Renames an option, and the answer with it. An empty name, or one another option has, changes nothing. */
export function renameOption(question: SurveyQuestion, from: string, to: string): SurveyQuestion {
  const options = optionsOf(question)
  const name = to.trim()
  if (!name || name === from || options.includes(name) || !options.includes(from)) return question
  const renamed = (option: string) => (option === from ? name : option)
  const next: SurveyQuestion = { ...question, options: options.map(renamed) }
  if (typeof question.answer === 'string') next.answer = renamed(question.answer)
  else if (Array.isArray(question.answer)) next.answer = question.answer.map(renamed)
  return next
}

/** Removes an option, and any answer that picked it. */
export function removeOption(question: SurveyQuestion, option: string): SurveyQuestion {
  const next: SurveyQuestion = { ...question, options: optionsOf(question).filter((other) => other !== option) }
  if (typeof question.answer !== 'number' && chosenOptions(question).includes(option)) {
    return answer(next, question.multi ? chosenOptions(question).filter((other) => other !== option) : '')
  }
  return next
}
