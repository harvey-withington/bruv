<script lang="ts">
  import { CircleCheck, CircleAlert } from 'lucide-svelte'
  import type { UncliProvider } from '../../lib/api/contract.gen'
  import { cliHasBoardTools } from '../../lib/chat/boardTools'
  import type { UncliReach } from '../../lib/chat/engine.svelte'
  import { t } from '../../lib/i18n'
  import UncliSetupDialog from './UncliSetupDialog.svelte'

  // The CLIs a UNCLI can run chats on, like the API providers above them:
  // each one ready, or why not, with Set up (UncliSetupDialog) for one
  // that isn't. Set up stays in sight, disabled with why, where UNCLI
  // can't be reached.
  interface Props {
    /** Null while they are being read. */
    providers: UncliProvider[] | null
    error: string
    /** The computer they are on, by name: a list always says whose it is. */
    computer: string
    /** Where UNCLI is reached to set a CLI up; null: it can't be, for the reason in `unavailable`. */
    reach: UncliReach | null
    unavailable?: string
    /** After setting up: the CLIs are read again. */
    onchanged: () => void
  }
  let { providers, error, computer, reach, unavailable = '', onchanged }: Props = $props()

  const id = $props.id()
  let settingUp = $state<UncliProvider | null>(null)

  function closeSetup(): void {
    settingUp = null
    onchanged()
  }
</script>

{#if error}
  <p class="field-hint error" role="alert">{error}</p>
{:else if !providers}
  <p class="field-hint" aria-busy="true">{t('uncli.cli.checking')}</p>
{:else if providers.length === 0}
  <p class="field-hint">{t('uncli.runs_on.none', { computer })}</p>
{:else}
  <span class="field-label" id="{id}-list">{t('uncli.cli.list', { computer })}</span>
  <ul class="clis" aria-labelledby="{id}-list">
    {#each providers as provider (provider.id)}
      <li class="cli">
        <span class="cli-mark" class:ready={provider.ready}>
          {#if provider.ready}<CircleCheck size={16} />{:else}<CircleAlert size={16} />{/if}
        </span>
        <span class="cli-text">
          <span class="cli-name">{provider.name}</span>
          <span class="cli-state">{provider.ready ? t('uncli.cli.ready') : provider.reason || t('uncli.cli.not_ready')}</span>
          {#if !cliHasBoardTools(provider.id)}
            <span class="cli-state">{t('uncli.cli.no_board_tools')}</span>
          {/if}
        </span>
        {#if !provider.ready}
          <button class="btn" disabled={!reach} title={reach ? undefined : unavailable} onclick={() => (settingUp = provider)}>{t('uncli.cli.setup')}</button>
        {/if}
      </li>
    {/each}
  </ul>
  {#if !reach && unavailable && providers.some((p) => !p.ready)}
    <p class="field-hint">{unavailable}</p>
  {/if}
{/if}

{#if settingUp && reach}
  <UncliSetupDialog {reach} {computer} provider={settingUp} onclose={closeSetup} />
{/if}

<style>
  .clis {
    display: flex;
    flex-direction: column;
    gap: 0.25rem;
    margin: 0 0 0.5rem;
    padding: 0;
    list-style: none;
  }
  .cli {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    padding: 0.5rem 0.75rem;
    border: 1px solid var(--border-muted);
    border-radius: var(--radius-sm);
    background: var(--bg-elevated);
  }
  .cli-mark {
    display: flex;
    color: var(--warning);
  }
  .cli-mark.ready {
    color: var(--success);
  }
  .cli-text {
    display: flex;
    flex: 1;
    flex-direction: column;
    min-width: 0;
  }
  .cli-name {
    font-weight: 500;
  }
  .cli-state {
    color: var(--text-muted);
    font-size: 0.75rem;
  }
  .error {
    color: var(--danger);
  }
</style>
