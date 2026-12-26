<script lang="ts">
  import { untrack } from 'svelte'
  import type { UncliProvider, UncliRunsOn } from '../../lib/api/contract.gen'
  import type { UncliPlace } from '../../lib/chat/engine.svelte'
  import { t } from '../../lib/i18n'
  import UncliSetupDialog from '../ai/UncliSetupDialog.svelte'

  // Why a chat's session couldn't be opened, with Try again. When it is
  // that its CLI isn't ready (not installed, an update of BRUV needs a
  // newer one, signed out), it says so, and on which computer, with Set up
  // right there (UncliSetupDialog), after which the chat is opened again.
  interface Props {
    /** What went wrong, shown unless it turns out to be the CLI. */
    error: string
    place: UncliPlace
    /** The CLI the session was to run on; null: UNCLI's default, its first. */
    runsOn: UncliRunsOn | null
    /** The computer the CLI is on, by name. */
    computer: string
    /** The CLI, once it turns out that it needs setting up. */
    missing?: UncliProvider | null
    onretry: () => void
  }
  let { error, place, runsOn, computer, missing = $bindable(null), onretry }: Props = $props()

  let settingUp = $state(false)

  $effect(() => {
    untrack(() => {
      const chosen = runsOn?.provider
      place.listProviders().then(
        (all) => {
          const cli = chosen ? all.find((p) => p.id === chosen) : all[0]
          if (cli && !cli.ready) missing = cli
        },
        () => {}, // the error itself is on show
      )
    })
  })

  function closeSetup(): void {
    settingUp = false
    onretry()
  }
</script>

<p class="problem" role="alert">
  {missing ? t('uncli.session_setup', { cli: missing.name, computer, reason: missing.reason ?? t('uncli.cli.not_ready') }) : error}
  <span class="actions">
    {#if missing}<button class="btn primary" onclick={() => (settingUp = true)}>{t('uncli.cli.setup')}</button>{/if}
    <button class="btn subtle" onclick={onretry}>{t('common.retry')}</button>
  </span>
</p>

{#if settingUp && missing}
  <UncliSetupDialog reach={place} provider={missing} {computer} onclose={closeSetup} />
{/if}

<style>
  .problem {
    margin: 1rem;
    color: var(--danger);
    font-size: 0.8rem;
  }
  .actions {
    display: flex;
    gap: 0.5rem;
    margin-top: 0.5rem;
  }
</style>
