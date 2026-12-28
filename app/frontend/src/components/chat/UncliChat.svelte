<script lang="ts">
  import { untrack } from 'svelte'
  import { Cpu, X } from 'lucide-svelte'
  import type { UncliChat } from '@goodegg/uncli-chat/element'
  import type { ChatRef, UncliProvider, UncliRunsOn } from '../../lib/api/contract.gen'
  import { followBruv } from '../../lib/bruvLinks'
  import { findCli, followRunsOn, knownCli, type CliFacts } from '../../lib/chat/boardTools'
  import type { UncliPlace } from '../../lib/chat/engine.svelte'
  import { enterKey } from '../../lib/chat/enterKey.svelte'
  import { chatHost, chatMeta, chosenRunsOn, followChatSessions, modeControl, openChatSession, turnContext, UNCLI_LINK_SCHEMES, type ChatSessions } from '../../lib/chat/uncli'
  import { t } from '../../lib/i18n'
  import { ai } from '../../lib/llm/ai.svelte'
  import { session } from '../../lib/session.svelte'
  import { theme } from '../../lib/theme.svelte'
  import { errorMessage, showToast } from '../../lib/toast.svelte'
  import type { VaultStore } from '../../lib/vault.svelte'
  import UncliSessionProblem from './UncliSessionProblem.svelte'

  // A card's or a project's chat on a CLI, through UNCLI (decision 0011):
  // this computer's, in the desktop app, or the server's, for a browser.
  // UNCLI's <uncli-chat> shows the chat's session. The element shows UNCLI's own steps until its CLI is
  // ready (download, sign-in), the approvals, and its own header (New
  // chat, delete, the model). BRUV gives it its sign-in, @mentions of
  // cards, bruv: links, what the chat is about with each turn, the AI's
  // mode (Chat, Suggest, Edit) in its message box, and what Enter does
  // there, as in BRUV's own chat.
  interface Props {
    vault: VaultStore
    chat: ChatRef
    /** Where its UNCLI is, and where its sessions are recorded. */
    place: UncliPlace
    /** The chat's name, a new session's title. */
    title: string
    /** What the chat is about, told to the model with each turn. */
    about: string
    /** The CLI and model new sessions open on. */
    runsOn: UncliRunsOn | null
    onclose?: () => void
    closeLabel?: string
  }
  let { vault, chat, place, title, about, runsOn, onclose, closeLabel }: Props = $props()

  let loaded = $state(false)
  /** The element couldn't be loaded: nothing to show but why. */
  let error = $state('')
  /** The chat's session couldn't be opened: said above the element. */
  let sessionError = $state('')
  /** The CLI that has to be set up before it can be. UNCLI's own setup
   *  steps, which may be another CLI's, are out of sight meanwhile. */
  let missing = $state<UncliProvider | null>(null)
  /** Counts Try again, which opens the session afresh. */
  let attempt = $state(0)
  let el = $state<UncliChat | null>(null)
  /** The CLI the shown session runs on, once the element knows. */
  let runningOn = $state<string | null>(null)
  const meta = $derived(chatMeta(vault.repoId, chat))
  /** The computer the CLI runs on, by name, said in the bar of every chat:
   *  UNCLI's setup steps don't say, and a desktop app on another server
   *  may still run its own CLIs. */
  const computer = $derived(place.host === 'server' ? session.serverPlace : session.localPlace)
  const provider = $derived(runningOn ?? runsOn?.provider ?? null)
  /** The CLI, once UNCLI was asked about one BRUV doesn't know. */
  let asked = $state<{ provider: string; facts: CliFacts | null } | null>(null)
  const facts = $derived(knownCli(provider) ?? (asked?.provider === provider ? asked.facts : null))
  const cli = $derived(facts?.name ?? '')
  const via = $derived(cli ? t('uncli.via', { cli, computer }) : t('uncli.on', { computer }))

  $effect(() => {
    const target = el
    if (!target) return
    return untrack(() => followRunsOn(target, (provider) => (runningOn = provider)))
  })

  $effect(() => {
    const id = provider
    const at = place
    if (!id || knownCli(id)) return
    let current = true
    void findCli(id, () => at.listProviders()).then((found) => {
      if (current) asked = { provider: id, facts: found }
    })
    return () => (current = false)
  })

  // The element (a large module) loads when a chat first opens, not with the app.
  $effect(() => {
    untrack(() => {
      import('@goodegg/uncli-chat/element').then(
        () => (loaded = true),
        (e: unknown) => (error = t('uncli.error.load', { error: errorMessage(e) })),
      )
    })
  })

  $effect(() => {
    untrack(() => void ai.ensure())
  })

  // The host is set as the element mounts, before it connects with its
  // src, so its first request carries BRUV's sign-in; and again when the
  // mode, or what Enter does, changes, which UNCLI then follows.
  $effect(() => {
    const target = el
    const mode = ai.mode
    const enter = enterKey.choice
    if (!target) return
    untrack(() => {
      target.host = chatHost({
        token: place.token,
        follow: (to) => void followBruv(to),
        searchCards: (query) => vault.searchCards(query, 8),
        context: () => turnContext(about, mode),
        enter,
        controls: [modeControl(mode, t, (next) => void ai.setMode(next).catch((e: unknown) => showToast(t('chat.error.mode', { error: errorMessage(e) }), 'error')))],
      })
    })
  })

  // The chat's session, again whenever the chat changes, kept right as the
  // element starts, deletes or loses sessions.
  $effect(() => {
    const target = el
    const key = meta
    const at = place
    void attempt
    if (!target) return
    return untrack(() => {
      const sessions: ChatSessions = {
        get: () => at.getChat(key),
        set: (session) => at.setChat(key, session),
        title: () => title,
        meta: key,
        // Read as each session starts: the choice may change while the chat is open.
        runsOn: () => chosenRunsOn(runsOn),
      }
      sessionError = ''
      missing = null
      openChatSession(target, sessions).catch((e: unknown) => (sessionError = t('uncli.error.session', { error: errorMessage(e) })))
      return followChatSessions(target, sessions, (e) => showToast(t('uncli.error.session', { error: errorMessage(e) }), 'error'))
    })
  })
</script>

<section class="uncli-chat" aria-label={t(chat.kind === 'project' ? 'chat.project_title' : 'chat.title')}>
  <div class="uncli-bar">
    <span class="uncli-via"><Cpu size={14} />{via}</span>
    {#if onclose}
      <button class="icon-btn" title={closeLabel ?? t('chat.close')} aria-label={closeLabel ?? t('chat.close')} onclick={onclose}><X size={16} /></button>
    {/if}
  </div>
  {#if error}
    <p class="uncli-note error" role="alert">{error}</p>
  {:else if loaded}
    {#if sessionError}
      <UncliSessionProblem error={sessionError} {place} {runsOn} {computer} bind:missing onretry={() => attempt++} />
    {/if}
    {#if runningOn && facts && !facts.board_tools}
      <p class="uncli-note">{t('uncli.no_board_tools')}</p>
    {/if}
    <uncli-chat bind:this={el} hidden={missing !== null} src={place.url} scheme={theme.current} link-schemes={UNCLI_LINK_SCHEMES} storage-key="bruv-chat"></uncli-chat>
  {:else}
    <p class="uncli-note">{t('common.loading')}</p>
  {/if}
</section>

<style>
  .uncli-chat {
    display: flex;
    flex-direction: column;
    height: 100%;
    min-height: 0;
    background: var(--bg-surface);
  }
  .uncli-bar {
    display: flex;
    flex-shrink: 0;
    align-items: center;
    justify-content: space-between;
    gap: 0.5rem;
    padding: 0.25rem 0.5rem 0.25rem 0.75rem;
    border-bottom: 1px solid var(--border-muted);
  }
  .uncli-via {
    display: inline-flex;
    align-items: center;
    gap: 0.375rem;
    min-height: 1.75rem;
    color: var(--text-muted);
    font-size: 0.75rem;
  }
  uncli-chat {
    display: block;
    flex: 1;
    min-height: 0;
    min-width: 0;
  }
  uncli-chat[hidden] {
    display: none;
  }
  .uncli-note {
    margin: 1rem;
    color: var(--text-muted);
    font-size: 0.8rem;
  }
  .uncli-note.error {
    color: var(--danger);
  }
</style>
