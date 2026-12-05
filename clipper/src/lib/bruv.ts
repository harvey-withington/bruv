// Every call the extension makes on a BRUV server, by what it is for. The
// method names and the shapes the server answers with are known here and
// nowhere else, so a change to the server's API is a change to this file.

import { postCapture, repoRPC, serverRPC } from './api'
import type { CapturePrefs, CapturePreview, ClipJob, ClipperSettings, DeckTarget } from './types'

const DECK_BLOCK = 'slide_deck'

export type RepoSummary = { id: string; name: string }

// listRepos is the vaults a clip can go to: the ones switched on.
export async function listRepos(s: ClipperSettings): Promise<RepoSummary[]> {
  const repos = (await serverRPC<Array<RepoSummary & { disabled?: boolean }>>(s, 'ListRepos', [])) ?? []
  return repos.filter((repo) => !repo.disabled).map(({ id, name }) => ({ id, name }))
}

// A category with the path to it, as the pin picker lists it.
export type CategoryPath = { categoryId: string; breadcrumb: string }

type Named = { id: string; name: string }
type Tree = { brands?: Array<Named & { streams?: Array<Named & { projects?: Array<Named & { categories?: Named[] }> }> }> }

// listCategories is every category in the vault, in the order the sidebar
// shows them.
export async function listCategories(s: ClipperSettings): Promise<CategoryPath[]> {
  const tree = await repoRPC<Tree>(s, 'GetTree', [])
  const paths: CategoryPath[] = []
  for (const brand of tree?.brands ?? []) {
    for (const stream of brand.streams ?? []) {
      for (const project of stream.projects ?? []) {
        for (const category of project.categories ?? []) {
          paths.push({ categoryId: category.id, breadcrumb: [brand.name, stream.name, project.name, category.name].join(' › ') })
        }
      }
    }
  }
  return paths
}

// The vault's capture preferences. They are the server's, never kept in
// chrome.storage: the phone and the extension must agree about what
// happens to a 3.5 GB video.
export async function getCapturePrefs(s: ClipperSettings): Promise<CapturePrefs | null> {
  const prefs = await repoRPC<CapturePrefs | null>(s, 'GetCapturePrefs', [])
  return prefs ? { ...prefs, triggers: prefs.triggers ?? {} } : null
}

// What capturing an address would do, as the server reads it. Writes
// nothing.
export function getCapturePreview(s: ClipperSettings, url: string): Promise<CapturePreview | null> {
  return repoRPC<CapturePreview | null>(s, 'GetCapturePreview', [url])
}

// What the server says of a capture it took.
export type CaptureResult = {
  cardId: string
  slideAppended: boolean
  pending: boolean
  pinFailed?: boolean
  pinError?: string
  mediaNotes?: string[]
}

function submission(job: ClipJob): Record<string, unknown> {
  return {
    clip: job.clip,
    media: job.media,
    linkMedia: job.linkMedia,
    avatarName: job.avatarName,
    avatarBase64: job.avatarBase64,
  }
}

// createCapture makes a card from a clip: typed, tagged, filed where the
// settings say and, when asked, added to the deck as a slide. The server
// does all of it in one step, so a clip either lands whole or not at all.
// It goes under the job's id: sent again because the answer never came,
// it is answered with the card the first sending made, not a second one.
export function createCapture(s: ClipperSettings, job: ClipJob): Promise<CaptureResult> {
  const deck = job.includeInDeck ? s.deckTarget : null
  return postCapture<CaptureResult>(s, {
    ...submission(job),
    jobId: job.id,
    options: {
      includeInDeck: deck !== null,
      // The deck is sent even for a card that isn't going in it: a card
      // filed "with the deck" goes wherever the deck's card is.
      deckCardID: s.deckTarget?.cardID ?? '',
      deckBlockID: s.deckTarget?.blockID ?? '',
      categoryID: s.categoryID,
      title: job.title ?? '',
    },
  })
}

// completeCapture fills a pending clip's card in place with what this
// browser read. The slide bound to the card shows the post without being
// added again.
export function completeCapture(s: ClipperSettings, cardID: string, job: ClipJob): Promise<CaptureResult> {
  return postCapture<CaptureResult>(s, { cardId: cardID, ...submission(job) })
}

// A clip the server couldn't read, waiting for a real browser. `url` is
// empty for a card that has lost its Source block: it can't be completed,
// and the list says so rather than hiding it.
export type PendingCard = { id: string; title: string; url: string }

export async function listPendingCaptures(s: ClipperSettings): Promise<PendingCard[]> {
  const pending = (await repoRPC<Array<{ cardId: string; title: string; url: string }>>(s, 'ListPendingCaptures', [])) ?? []
  return pending.map((each) => ({ id: each.cardId, title: each.title ?? '', url: each.url ?? '' }))
}

export async function deleteCard(s: ClipperSettings, cardID: string): Promise<void> {
  await repoRPC(s, 'DeleteCard', [cardID])
}

// A card as the deck picker lists it. `context` says where it is filed.
export type CardChoice = { id: string; title: string; context: string }

type Place = { brand_name: string; stream_name: string; project_name: string; category_name: string }

// findCards is the cards matching what was typed, or the ones changed most
// recently when nothing was.
export async function findCards(s: ClipperSettings, query: string, limit: number): Promise<CardChoice[]> {
  const q = query.trim()
  if (q) {
    const found = (await repoRPC<Array<{ card_id: string; title: string; project_context?: string }>>(s, 'SearchCards', [q, limit])) ?? []
    return found.map((card) => ({ id: card.card_id, title: card.title, context: card.project_context ?? '' }))
  }
  const recent = (await repoRPC<Array<{ id: string; title: string; places?: Place[] }>>(s, 'ListRecentCards', [limit])) ?? []
  return recent.map((card) => {
    const place = card.places?.[0]
    return { id: card.id, title: card.title, context: place ? [place.brand_name, place.stream_name, place.project_name].join(' › ') : '' }
  })
}

type Block = { id: string; type: string; label: string; key?: string; value: unknown }
type Card = { id: string; blocks?: Block[] }

// deckOf is a card's slide deck as a target for clips, or null when the
// card has none. A card's first deck is the one: cards with two are rare.
export async function deckOf(s: ClipperSettings, cardID: string, title: string): Promise<DeckTarget | null> {
  const detail = await repoRPC<{ card: Card }>(s, 'GetCard', [cardID])
  const deck = (detail.card.blocks ?? []).find((block) => block.type === DECK_BLOCK)
  if (!deck) return null
  return { cardID, blockID: deck.id, name: `${title}${deck.label ? ` › ${deck.label}` : ''}` }
}

// createDeck makes a card that holds an empty slide deck, beside whatever
// blocks its type gave it.
export async function createDeck(s: ClipperSettings, name: string, blockLabel: string): Promise<DeckTarget> {
  const card = await repoRPC<Card>(s, 'CreateCard', [{ title: name }])
  const deck: Block = { id: `blk-${crypto.randomUUID().slice(0, 8)}`, type: DECK_BLOCK, label: blockLabel, value: { slides: [] } }
  await repoRPC(s, 'UpdateCard', [card.id, { blocks: [...(card.blocks ?? []), deck] }])
  return { cardID: card.id, blockID: deck.id, name }
}
