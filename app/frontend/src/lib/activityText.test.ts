import { describe, expect, it } from 'vitest'
import type { Activity, Place } from './api/contract.gen'
import { actionPhrase, matchesActivity, placeLabel } from './activityText'

const place: Place = { brand_id: 'b1', brand_name: 'Good Egg', stream_id: 's1', stream_name: 'Apps', project_id: 'p1', project_name: 'BRUV', category_id: 'todo', category_name: 'To do' }
const entry = (patch: Partial<Activity> = {}): Activity => ({ id: 'e1', timestamp: '2027-01-01T00:00:00Z', actor_id: 'u1', actor: 'Harvey', actor_type: 'user', action: 'created', card_id: 'c1', card_title: 'Buy eggs', card_exists: true, place, ...patch })

describe('activityText', () => {
  it('says what was done', () => {
    expect(actionPhrase({ action: 'created' })).toBe('created')
    expect(actionPhrase({ action: 'updated_title', field: 'title' })).toBe('updated title of')
    expect(actionPhrase({ action: 'commented' })).toBe('commented on')
    expect(actionPhrase({ action: 'updated_field', field: 'description' })).toBe('updated description on')
    expect(actionPhrase({ action: 'updated_field', field: '' })).toBe('updated content on')
  })

  it('shows an action it does not know as it is named', () => {
    expect(actionPhrase({ action: 'moved_house' })).toBe('moved house')
  })

  it('says where, leaving out what is not named', () => {
    expect(placeLabel(place)).toBe('Good Egg / Apps / BRUV / To do')
    expect(placeLabel({ ...place, category_name: '' })).toBe('Good Egg / Apps / BRUV')
    expect(placeLabel(null)).toBe('')
  })

  it('matches on the card, who, what and where', () => {
    expect(matchesActivity(entry(), '')).toBe(true)
    expect(matchesActivity(entry(), 'EGGS')).toBe(true)
    expect(matchesActivity(entry(), 'harv')).toBe(true)
    expect(matchesActivity(entry(), 'to do')).toBe(true)
    expect(matchesActivity(entry({ action: 'deleted' }), 'created')).toBe(false)
  })
})
