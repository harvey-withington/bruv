// A three-way merge of text, by lines, for taking offline edits home.
//
// `mine` and `theirs` both started from `base`. A stretch only one side
// changed takes that side; one both changed the same way takes either; one
// both changed differently is a conflict, and the merge says so rather
// than guess. No conflict markers are ever written into the text.

export type Merge3Result = { clean: true; text: string } | { clean: false }

export function merge3(base: string, mine: string, theirs: string): Merge3Result {
  if (mine === theirs || theirs === base) return { clean: true, text: mine }
  if (mine === base) return { clean: true, text: theirs }

  const b = base.split('\n')
  const m = mine.split('\n')
  const t = theirs.split('\n')
  const toMine = matchMap(b, m)
  const toTheirs = matchMap(b, t)

  const out: string[] = []
  let i = 0
  let j = 0
  let k = 0
  while (i < b.length || j < m.length || k < t.length) {
    // A line neither side touched: base line i is the current line of both.
    if (i < b.length && toMine[i] === j && toTheirs[i] === k) {
      out.push(b[i]!)
      i++
      j++
      k++
      continue
    }
    // Otherwise the stretch runs to the next base line both sides kept.
    let next = i
    while (next < b.length && !(toMine[next]! >= j && toTheirs[next]! >= k)) next++
    const nextMine = next < b.length ? toMine[next]! : m.length
    const nextTheirs = next < b.length ? toTheirs[next]! : t.length
    const was = b.slice(i, next)
    const mineNow = m.slice(j, nextMine)
    const theirsNow = t.slice(k, nextTheirs)
    if (sameLines(mineNow, was)) out.push(...theirsNow)
    else if (sameLines(theirsNow, was) || sameLines(mineNow, theirsNow)) out.push(...mineNow)
    else return { clean: false }
    i = next
    j = nextMine
    k = nextTheirs
  }
  return { clean: true, text: out.join('\n') }
}

function sameLines(a: string[], b: string[]): boolean {
  return a.length === b.length && a.every((line, i) => line === b[i])
}

// Past this many pairs of lines the middle of two texts is not compared
// line by line: it counts as one changed stretch, which can only turn a
// merge into a conflict, never into a wrong merge.
const MAX_CELLS = 4_000_000

/**
 * For each line of `a`, the index of the line of `b` it is matched to (a
 * longest common subsequence), or -1. Matches only ever go forwards.
 */
export function matchMap(a: string[], b: string[]): number[] {
  const map = new Array<number>(a.length).fill(-1)
  // Most edits touch a small stretch: what the two share at each end is
  // matched as it stands, and only the middle is searched.
  let start = 0
  while (start < a.length && start < b.length && a[start] === b[start]) {
    map[start] = start
    start++
  }
  let endA = a.length
  let endB = b.length
  while (endA > start && endB > start && a[endA - 1] === b[endB - 1]) {
    endA--
    endB--
    map[endA] = endB
  }
  const n = endA - start
  const m = endB - start
  if (n === 0 || m === 0 || n * m > MAX_CELLS) return map

  // lengths[x * width + y] is the longest match of a[start+x..] and b[start+y..].
  const width = m + 1
  const lengths = new Uint32Array((n + 1) * width)
  for (let x = n - 1; x >= 0; x--) {
    for (let y = m - 1; y >= 0; y--) {
      lengths[x * width + y] = a[start + x] === b[start + y] ? lengths[(x + 1) * width + y + 1]! + 1 : Math.max(lengths[(x + 1) * width + y]!, lengths[x * width + y + 1]!)
    }
  }
  let x = 0
  let y = 0
  while (x < n && y < m) {
    if (a[start + x] === b[start + y]) {
      map[start + x] = start + y
      x++
      y++
    } else if (lengths[(x + 1) * width + y]! >= lengths[x * width + y + 1]!) x++
    else y++
  }
  return map
}
