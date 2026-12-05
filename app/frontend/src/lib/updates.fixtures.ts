// For tests of updates: a status as the server gives it.
import type { UpdateStatus } from './api/contract.gen'

/** A release build on 2.0.0 that has looked and found 2.1.0, unless told otherwise. */
export function updateStatus(patch: Partial<UpdateStatus> = {}): UpdateStatus {
  return {
    current: '2.0.0',
    dev: false,
    state: 'idle',
    latest: { version: '2.1.0', url: 'https://example.test/releases/2.1.0', published: '2027-01-02T10:00:00Z' },
    available: true,
    auto: true,
    percent: 0,
    checked_at: '2027-01-02T11:00:00Z',
    ...patch,
  }
}
