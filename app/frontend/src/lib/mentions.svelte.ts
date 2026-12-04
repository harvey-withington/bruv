// Mentions: typing "@" in a field opens one app-wide picker of cards and
// projects, and the pick lands in the text as an ordinary Markdown link,
// [Title](bruv:card:<id>) or [Brand / Stream / Project](bruv:project:<id>).
//
// A field opts in with `use:mentionable`. While the picker is open for a
// field, that field's blur is not the end of its edit: `mentions.holds`
// says so.

import { projectLabel } from './pins'
import type { ProjectPath } from './vault.svelte'

export type MentionField = HTMLInputElement | HTMLTextAreaElement

/** Square brackets would end the link's label early. */
function escapeLabel(label: string): string {
  return label.replace(/[\[\]\\]/g, '\\$&')
}

export function cardLink(title: string, id: string): string {
  return `[${escapeLabel(title)}](bruv:card:${id})`
}

export function projectLink(label: string, id: string): string {
  return `[${escapeLabel(label)}](bruv:project:${id})`
}

/**
 * Whether the "@" just typed before the caret starts a mention: at the
 * start of the text or after whitespace, never mid-word (an email address).
 */
export function opensMention(text: string, caret: number): boolean {
  if (caret < 1 || text[caret - 1] !== '@') return false
  return caret === 1 || /\s/.test(text[caret - 2] ?? '')
}

/** Projects whose "Brand / Stream / Project" contains what was typed, in alphabetical order. */
export function searchProjects(paths: readonly ProjectPath[], query: string, limit: number): ProjectPath[] {
  const wanted = query.trim().toLowerCase()
  return paths
    .filter((path) => projectLabel(path).toLowerCase().includes(wanted))
    .sort((a, b) => projectLabel(a).localeCompare(projectLabel(b)))
    .slice(0, limit)
}

class Mentions {
  /** The field the picker is open for, or null while it is closed. */
  field = $state<MentionField | null>(null)
  #at = 0

  /** Opens the picker for a field whose "@" sits just before the caret. */
  open(field: MentionField): void {
    this.#at = (field.selectionStart ?? field.value.length) - 1
    this.field = field
  }

  holds(field: EventTarget | null): boolean {
    return field !== null && field === this.field
  }

  /** Puts the link where the "@" is, and goes back to the field. */
  pick(link: string): void {
    const field = this.field
    if (!field) return
    const typed = field.value[this.#at] === '@'
    const start = typed ? this.#at : (field.selectionStart ?? field.value.length)
    field.setRangeText(`${link} `, start, typed ? start + 1 : start, 'end')
    // The field's owner binds its value: tell it the text changed.
    field.dispatchEvent(new Event('input', { bubbles: true }))
    this.close()
  }

  /** Closes the picker, leaving the "@" as typed. */
  close(): void {
    const field = this.field
    this.field = null
    field?.focus()
  }
}

export const mentions = new Mentions()

/** Lets "@" in a text field open the mention picker. Typed only: not pasted, not reached by deleting. */
export function mentionable(node: MentionField, enabled = true) {
  let on = enabled
  function onInput(event: Event): void {
    if (!on || !(event instanceof InputEvent) || event.inputType !== 'insertText' || event.data !== '@') return
    if (opensMention(node.value, node.selectionStart ?? 0)) mentions.open(node)
  }
  node.addEventListener('input', onInput)
  return {
    update(next = true) {
      on = next
    },
    destroy() {
      node.removeEventListener('input', onInput)
      if (mentions.holds(node)) mentions.field = null
    },
  }
}
