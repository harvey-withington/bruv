<script lang="ts">
  import { untrack } from 'svelte'
  import type { UncliChat } from '@goodegg/uncli-chat/element'
  import type { UncliReach } from '../../lib/chat/engine.svelte'
  import { t } from '../../lib/i18n'
  import { theme } from '../../lib/theme.svelte'
  import { errorMessage } from '../../lib/toast.svelte'
  import Dialog from '../Dialog.svelte'

  // Sets up a CLI on a UNCLI (decision 0011): UNCLI's own steps, which
  // download its copy of the CLI and sign it in. They are UNCLI's chat
  // element with no session, which shows them while its CLI isn't ready.
  interface Props {
    reach: UncliReach
    /** The CLI's name, for the title. */
    cli: string
    onclose: () => void
  }
  let { reach, cli, onclose }: Props = $props()

  let loaded = $state(false)
  let error = $state('')
  let el = $state<UncliChat | null>(null)

  $effect(() => {
    untrack(() => {
      import('@goodegg/uncli-chat/element').then(
        () => (loaded = true),
        (e: unknown) => (error = t('uncli.error.load', { error: errorMessage(e) })),
      )
    })
  })

  // The host is set before the element connects, so its first request carries BRUV's sign-in.
  $effect(() => {
    const target = el
    if (target) untrack(() => (target.host = { headers: () => ({ Authorization: `Bearer ${reach.token}` }) }))
  })
</script>

<Dialog title={t('uncli.cli.setup_title', { cli })} {onclose} size="large">
  <p class="field-hint">{t('uncli.cli.setup_hint')}</p>
  {#if error}
    <p class="note error" role="alert">{error}</p>
  {:else if loaded}
    <uncli-chat bind:this={el} src={reach.url} scheme={theme.current} storage-key="bruv-setup"></uncli-chat>
  {:else}
    <p class="note">{t('common.loading')}</p>
  {/if}
</Dialog>

<style>
  uncli-chat {
    display: block;
    height: min(60vh, 32rem);
    min-width: 0;
  }
  .note {
    color: var(--text-muted);
    font-size: 0.8rem;
  }
  .error {
    color: var(--danger);
  }
</style>
