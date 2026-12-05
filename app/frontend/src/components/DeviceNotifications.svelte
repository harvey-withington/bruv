<script lang="ts">
  import { t } from '../lib/i18n'
  import { DevicePush, type PushBrowser, type PushState } from '../lib/push.svelte'
  import { session } from '../lib/session.svelte'
  import Toggle from './Toggle.svelte'

  // Whether this device is told of notifications with BRUV closed (Web
  // Push). The switch is always shown: where it can't be used it is off
  // and disabled, with the line that says why and what would change it.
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
</script>

<Toggle
  checked={push?.state === 'on'}
  label={t('push.toggle')}
  text={t('push.toggle')}
  disabled={!push?.available || push.busy}
  onchange={(checked) => void (checked ? push?.enable() : push?.disable())}
/>
<p class="form-hint">{t(HINT[push?.state ?? 'off'])}</p>
