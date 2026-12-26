<script lang="ts">
  import { untrack } from 'svelte'
  import { Check } from 'lucide-svelte'
  import type { UncliProvider } from '../../lib/api/contract.gen'
  import type { UncliReach } from '../../lib/chat/engine.svelte'
  import { CliSetup, setupBackend } from '../../lib/chat/uncliSetup.svelte'
  import { formatSize } from '../../lib/files'
  import { t } from '../../lib/i18n'
  import Dialog from '../Dialog.svelte'

  // Sets up one CLI on a UNCLI (decision 0011, lib/chat/uncliSetup): two
  // steps, installing UNCLI's own copy of it, then signing it in, each
  // done once it is. Closing reads the CLIs again.
  interface Props {
    reach: UncliReach
    provider: UncliProvider
    /** The computer it is set up on, by name. */
    computer: string
    onclose: () => void
  }
  let { reach, provider, computer, onclose }: Props = $props()

  const setup = untrack(() => new CliSetup(setupBackend(reach), provider.id))
  let code = $state('')
  const cli = $derived(provider.name)
  const pct = $derived(setup.progress && setup.progress.total > 0 ? Math.round((setup.progress.done / setup.progress.total) * 100) : 0)

  $effect(() => untrack(() => setup.start()))
</script>

<Dialog title={t('uncli.cli.setup_title', { cli, computer })} {onclose} size="small">
  {#if setup.busy === 'reading' && !setup.status}
    <p class="field-hint">{t('uncli.setup.checking', { cli })}</p>
  {:else}
    <ol class="steps">
      <li class:done={setup.installed}>
        <span class="num">{#if setup.installed}<Check size={14} />{:else}1{/if}</span>
        <div class="step">
          <h3>{t('uncli.setup.install', { cli })}</h3>
          {#if setup.installed}
            <p>{t('uncli.setup.installed', { version: setup.status?.version ?? '' })}</p>
          {:else if setup.busy === 'installing'}
            <div class="progress" role="progressbar" aria-valuemin={0} aria-valuemax={100} aria-valuenow={pct} aria-label={t('uncli.setup.install', { cli })}>
              <span style:width="{pct}%"></span>
            </div>
            <p>{setup.progress ? t('uncli.setup.progress', { done: formatSize(setup.progress.done), total: formatSize(setup.progress.total) }) : t('uncli.setup.starting')}</p>
          {:else}
            <p>{t('uncli.setup.install_hint', { computer })}</p>
            <button class="btn primary" onclick={() => void setup.install()}>{t('uncli.setup.install_button')}</button>
          {/if}
        </div>
      </li>

      <li class:done={setup.signedIn} class:later={!setup.installed}>
        <span class="num">{#if setup.signedIn}<Check size={14} />{:else}2{/if}</span>
        <div class="step">
          <h3>{t('uncli.setup.sign_in', { cli })}</h3>
          {#if setup.signedIn}
            <p>{setup.status?.email ? t('uncli.setup.signed_in_as', { email: setup.status.email }) : t('uncli.setup.signed_in')}</p>
          {:else if !setup.installed}
            <p>{t('uncli.setup.sign_in_after')}</p>
          {:else if setup.way === 'elsewhere'}
            <p>{t('uncli.setup.elsewhere', { cli, computer })}</p>
            <button class="btn" disabled={setup.busy !== null} onclick={() => void setup.recheck()}>{t('uncli.setup.check_again')}</button>
          {:else if setup.page}
            <a class="btn primary" href={setup.page.url} target="_blank" rel="noopener noreferrer">{t('uncli.setup.open_page')}</a>
            {#if setup.page.approve}
              <p>{t(setup.page.code ? 'uncli.setup.device_code' : 'uncli.setup.device_approve')}</p>
              {#if setup.page.code}<p class="code">{setup.page.code}</p>{/if}
            {:else}
              <p>{t('uncli.setup.paste_code')}</p>
              <form class="code-row" onsubmit={(e) => { e.preventDefault(); void setup.submit(code) }}>
                <input class="field" bind:value={code} aria-label={t('uncli.setup.code')} autocomplete="off" spellcheck="false" />
                <button class="btn primary" type="submit" disabled={!code.trim() || setup.busy === 'verifying'}>{t('uncli.setup.submit')}</button>
              </form>
            {/if}
            <button class="btn subtle" onclick={() => void setup.cancel()}>{t('common.cancel')}</button>
          {:else}
            <p>{t(setup.way === 'device' ? 'uncli.setup.device_hint' : 'uncli.setup.link_hint')}</p>
            <button class="btn primary" disabled={setup.busy !== null} onclick={() => void setup.signIn()}>{t('uncli.setup.sign_in_button')}</button>
          {/if}
        </div>
      </li>
    </ol>
  {/if}
  {#if setup.error}
    <p class="field-hint error" role="alert">{setup.error}</p>
  {/if}

  {#snippet footer()}
    <button class="btn" class:primary={setup.ready} onclick={onclose}>{t(setup.ready ? 'uncli.setup.done' : 'common.close')}</button>
  {/snippet}
</Dialog>

<style>
  .steps {
    display: flex;
    flex-direction: column;
    gap: 1rem;
    margin: 0;
    padding: 0;
    list-style: none;
  }
  .steps li {
    display: flex;
    gap: 0.75rem;
  }
  .later {
    opacity: 0.6;
  }
  .num {
    display: flex;
    flex-shrink: 0;
    align-items: center;
    justify-content: center;
    width: 1.6rem;
    height: 1.6rem;
    border: 1px solid var(--accent);
    border-radius: 50%;
    color: var(--accent);
    font-size: 0.8rem;
  }
  .done .num {
    border-color: var(--success);
    background: var(--success);
    color: var(--bg-surface);
  }
  .step {
    display: flex;
    flex: 1;
    flex-direction: column;
    align-items: flex-start;
    gap: 0.5rem;
    min-width: 0;
  }
  .step h3 {
    margin: 0.15rem 0 0;
    font-size: 0.9rem;
  }
  .step p {
    margin: 0;
    color: var(--text-muted);
    font-size: 0.8rem;
    line-height: 1.4;
  }
  .progress {
    width: 100%;
    height: 6px;
    overflow: hidden;
    border-radius: 3px;
    background: var(--bg-elevated);
  }
  .progress span {
    display: block;
    height: 100%;
    background: var(--accent);
    transition: width 0.2s;
  }
  .code {
    font-family: var(--font-mono);
    font-size: 1.1rem;
    letter-spacing: 0.1em;
    color: var(--text-primary);
  }
  .code-row {
    display: flex;
    gap: 0.5rem;
    width: 100%;
  }
  .code-row input {
    flex: 1;
    min-width: 0;
  }
  .error {
    margin-top: 0.75rem;
    color: var(--danger);
  }
</style>
