import { describe, expect, it } from 'vitest'
import { llmConfig, notifyConfig, preferences, uiPreferences } from '../components/settingsFixtures'
import { agentsSummary, anyOnCli, appearanceSummary, behaviourSummary, captureAskSummary, captureSummary, clisSummary, dueSummary, emailSummary, inboxSummary, serverSummary, webhookSummary, writingSummary } from './settingsSummary'

describe('settingsSummary', () => {
  it('says how General is set', () => {
    expect(appearanceSummary('dark', 260)).toBe('Dark · Sidebar 260px')
    expect(writingSummary('send', preferences)).toBe('Enter sends · First category: Ideas')
    expect(writingSummary('newline', { ...preferences, default_category_name: '' })).toBe('Enter starts a new line')
    expect(inboxSummary(uiPreferences)).toBe('Up to 21 cards, 25 activity entries')
    expect(serverSummary({ ...preferences, server_name: 'Den' }, 'RIPPED')).toBe('Den · Updates: automatic')
    expect(serverSummary(preferences, 'RIPPED')).toBe('RIPPED · Updates: automatic')
  })

  it("says what chats run on, this app's only in the desktop app", () => {
    const server = { ...llmConfig, chat_engine: 'uncli' as const }
    expect(clisSummary({ ...uiPreferences, chat_engine: 'uncli' }, server, 'DEVIANT (this PC)', 'RIPPED')).toBe('This app: A CLI on DEVIANT (this PC) · Phones and browsers: A CLI on RIPPED')
    expect(clisSummary(null, llmConfig, '', 'RIPPED')).toBe("Phones and browsers: BRUV's own engine")
    expect(anyOnCli(null, server)).toBe(true)
    expect(anyOnCli({ ...uiPreferences, chat_engine: 'server' }, llmConfig)).toBe(true)
    expect(anyOnCli({ ...uiPreferences, chat_engine: 'builtin' }, llmConfig)).toBe(false)
    expect(agentsSummary(llmConfig)).toBe('API keys')
    expect(behaviourSummary(llmConfig)).toBe('Edit — AI fills in card fields · Warn when budget exceeded')
  })

  it('says where notifications go, and when', () => {
    expect(emailSummary(notifyConfig)).toBe('Not set up')
    expect(emailSummary({ ...notifyConfig, smtp_host: 'smtp.x.test', smtp_to_addr: 'a@x.test' })).toBe('smtp.x.test · a@x.test')
    expect(webhookSummary(notifyConfig)).toBe('Not set up')
    expect(dueSummary(preferences)).toBe('24 hours before, 1 hour before, When due')
    expect(dueSummary({ ...preferences, due_date_thresholds: [] })).toBe('None')
    expect(dueSummary({ ...preferences, due_date_notify: false })).toBe('Off')
  })

  it('says what a capture keeps and when it asks', () => {
    expect(captureSummary({ triggers: {} })).toBe('Video: Best that fits · Images: All')
    expect(captureAskSummary({ triggers: {}, askMode: 'never' })).toBe('Never')
  })
})
