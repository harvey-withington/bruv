<script lang="ts">
  import { t } from '../lib/i18n'
  import { DevicePush, type PushBrowser, type PushState } from '../lib/push.svelte'
  import { session } from '../lib/session.svelte'

  // Whether this device is told of notifications with BRUV closed (Web
  // Push), as one of 1.0's settings checkboxes. It is always shown: where
  // it can't be used it is off and disabled, with the line that says why
  // and what would change it.
  interface Props {
    /** The browser to subscribe with; the page's own unless a test passes one. */
    browser?: PushBrowser
  }
  let { browser }: Props = $props()

  const push = $derived(session.server ? new DevicePush(session.server, session.desktop, browser) : null)

  $effect(() => {
    void push?.load()
  })

  const HINT: Record<PushState, string> = {
    desktop: 'push.hint.desktop',
    insecure: 'push.hint.insecure',
    unsupported: 'push.hint.unsupported',
    denied: 'push.hint.denied',
    on: 'push.hint.on',
    off: 'push.hint.off',
  }

  // The tick follows the subscription, not the click: one that couldn't be made leaves it as it was.
  function change(event: Event & { currentTarget: HTMLInputElement }): void {
    const wanted = event.currentTarget.checked
    event.currentTarget.checked = push?.state === 'on'
    void (wanted ? push?.enable() : push?.disable())
  }
</script>

<div class="settings-field">
  <label class="settings-field toggle-field">
    <span class="field-label">{t('push.toggle')}</span>
    <input type="checkbox" checked={push?.state === 'on'} disabled={!push?.available || push.busy} onchange={change} />
  </label>
  <span class="field-hint">{t(HINT[push?.state ?? 'off'])}</span>
</div>
