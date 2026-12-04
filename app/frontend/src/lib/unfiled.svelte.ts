// The vault's unfiled cards: the ones filed in no category, which is what
// the Inbox shows first. The list is read again whenever something that
// could change it happens.
import type { CardSummary } from './api/contract.gen'
import { LiveList } from './liveList.svelte'

export class UnfiledCards extends LiveList<CardSummary> {
  get cards(): CardSummary[] {
    return this.items
  }
}
