// Small text helpers every format needs. Pure, no DOM.

const WORD = /[\p{L}\p{N}]/u

/** How many words a text has: what is between spaces and holds a letter or a digit, so a dash or a row of stars is not one. */
export function countWords(text: string): number {
  return text.split(/\s+/).filter((token) => WORD.test(token)).length
}

/** Inline Markdown as the text it shows, for an outline's titles: "**Bold** [link](url)" is "Bold link". */
export function stripInlineMarkdown(text: string): string {
  return text
    .replace(/!\[([^\]]*)\]\([^)]*\)/g, '$1')
    .replace(/\[([^\]]*)\]\([^)]*\)/g, '$1')
    .replace(/`([^`]*)`/g, '$1')
    .replace(/(\*\*|__)(.*?)\1/g, '$2')
    .replace(/(\*|_)(.*?)\1/g, '$2')
    .replace(/~~(.*?)~~/g, '$1')
    .trim()
}

/** The lines of a text, whatever ends them; index + 1 is the line's number. */
export function splitLines(text: string): string[] {
  return text.split(/\r\n|\r|\n/)
}
