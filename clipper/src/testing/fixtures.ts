// What the tests share: a paired extension's settings, a clip and a job.

import type { ClipJob, ClipResult, ClipperSettings } from '../lib/types'

export const SERVER = 'http://127.0.0.1:9870'

export const settings = (patch: Partial<ClipperSettings> = {}): ClipperSettings => ({
  serverURL: SERVER,
  deviceToken: 'device-token',
  deviceID: 'd1',
  repoID: 'r1',
  repoName: 'Home',
  deckTarget: null,
  categoryID: '',
  categoryName: '',
  ...patch,
})

export const clip = (patch: Partial<ClipResult> = {}): ClipResult => ({
  platform: 'twitter',
  canonicalUrl: 'https://x.com/ada/status/1',
  author: 'Ada',
  handle: '@ada',
  text: 'Notes on the analytical engine',
  media: [],
  extras: {},
  ...patch,
})

export const job = (patch: Partial<ClipJob> = {}): ClipJob => ({
  id: 'job-1',
  createdAt: '2026-12-05T09:00:00.000Z',
  clip: clip(),
  includeInDeck: false,
  media: [],
  ...patch,
})
