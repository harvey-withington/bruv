import { beforeEach, describe, expect, it } from 'vitest'
import { fakeBrowser, fakePushServer, SERVER_KEY } from './push.fixtures'
import { DevicePush, keyBytes, keyText } from './push.svelte'
import { toasts } from './toast.svelte'

beforeEach(() => {
  toasts.items = []
})

describe('the keys', () => {
  it('reads the server key from URL-safe base64, padded or not', () => {
    expect([...keyBytes(SERVER_KEY)]).toEqual([251, 255, 190])
    expect([...keyBytes('-_8')]).toEqual([251, 255])
  })

  it("writes the browser's keys as URL-safe base64 without padding", () => {
    expect(keyText(new Uint8Array([251, 255]).buffer)).toBe('-_8')
    expect(keyText(null)).toBe('')
  })
})

describe('DevicePush', () => {
  it.each([
    ['desktop', true, {}],
    ['insecure', false, { secure: false }],
    ['unsupported', false, { supported: false }],
    ['denied', false, { permission: () => 'denied' as const }],
  ] as const)('says %s where the device cannot be subscribed, and does nothing there', async (state, desktop, over) => {
    const server = fakePushServer()
    const push = new DevicePush(server, desktop, fakeBrowser(over))
    expect(push.state).toBe(state)
    await push.load()
    await push.enable()
    expect(push.state).toBe(state)
    expect(push.available).toBe(false)
    expect(server.getPushStatus).not.toHaveBeenCalled()
  })

  it('is on only when the browser and the server both hold the subscription', async () => {
    const both = new DevicePush(fakePushServer(true), false, fakeBrowser({}, 'granted', true))
    await both.load()
    expect(both.state).toBe('on')

    const serverForgot = new DevicePush(fakePushServer(false), false, fakeBrowser({}, 'granted', true))
    await serverForgot.load()
    expect(serverForgot.state).toBe('off')

    const server = fakePushServer(true)
    const browserForgot = new DevicePush(server, false, fakeBrowser())
    await browserForgot.load()
    expect(browserForgot.state).toBe('off')
    // Looking registers nothing and asks the server nothing it need not.
    expect(server.getPushStatus).not.toHaveBeenCalled()
  })

  it("subscribes with the server's key and tells the server what the browser was given", async () => {
    const server = fakePushServer()
    const browser = fakeBrowser()
    const push = new DevicePush(server, false, browser)
    await push.enable()
    expect(push.state).toBe('on')
    expect([...(browser.subscribedWith as Uint8Array)]).toEqual([251, 255, 190])
    expect(server.createPushSubscription).toHaveBeenCalledWith({ endpoint: 'https://push.example/phone', p256dh: '-_8', auth: 'AQID' })
    expect(toasts.items).toEqual([])
  })

  it('drops a subscription the browser already had before making a new one', async () => {
    const browser = fakeBrowser({}, 'granted', true)
    const old = browser.held
    await new DevicePush(fakePushServer(), false, browser).enable()
    expect(browser.held).not.toBe(old)
    expect(browser.held).not.toBeNull()
  })

  it('stays off, and says so, when permission is not given', async () => {
    const server = fakePushServer()
    const dismissed = new DevicePush(server, false, fakeBrowser({}, 'default'))
    await dismissed.enable()
    expect(dismissed.state).toBe('off')

    const refused = new DevicePush(server, false, fakeBrowser({}, 'denied'))
    await refused.enable()
    expect(refused.state).toBe('denied')
    expect(server.createPushSubscription).not.toHaveBeenCalled()
    expect(toasts.items.map((toast) => toast.message)).toEqual(["Couldn't turn on notifications: the browser wasn't given permission.", "Couldn't turn on notifications: the browser wasn't given permission."])
  })

  it('stays off, and says why, when the server will not take the subscription', async () => {
    const server = fakePushServer()
    server.createPushSubscription.mockRejectedValue(new Error('no room'))
    const push = new DevicePush(server, false, fakeBrowser())
    await push.enable()
    expect(push.state).toBe('off')
    expect(push.busy).toBe(false)
    expect(toasts.items[0]?.message).toBe("Couldn't turn on notifications for this device: no room")
  })

  it('unsubscribes in the browser and on the server', async () => {
    const server = fakePushServer(true)
    const browser = fakeBrowser({}, 'granted', true)
    const push = new DevicePush(server, false, browser)
    await push.load()
    await push.disable()
    expect(push.state).toBe('off')
    expect(browser.held).toBeNull()
    expect(server.state.subscribed).toBe(false)
  })

  it('stays on, and says why, when the server cannot be told', async () => {
    const server = fakePushServer(true)
    server.deletePushSubscription.mockRejectedValue(new Error('offline'))
    const push = new DevicePush(server, false, fakeBrowser({}, 'granted', true))
    await push.load()
    await push.disable()
    expect(push.state).toBe('on')
    expect(toasts.items[0]?.message).toBe("Couldn't turn off notifications for this device: offline")
  })
})
