<script lang="ts">
  import { onMount, tick } from 'svelte'
  import type { CardSearchResult, RecentCard } from '../lib/api/contract.gen'
  import { t } from '../lib/i18n'
  import { cardLink, mentions, projectLink, searchProjects } from '../lib/mentions.svelte'
  import { joinPath, step } from '../lib/pins'
  import type { ProjectPath, VaultStore } from '../lib/vault.svelte'
  import Popover from './Popover.svelte'
  import TypeBadge from './TypeBadge.svelte'

  // The one mention picker, open under whichever field an "@" was typed
  // in. Before typing it offers the cards touched last; typing searches
  // cards and projects. Arrows move, Enter or a press picks, Escape goes
  // back to the field.
  interface Props {
    vault: VaultStore
  }
  let { vault }: Props = $props()

  const CARD_LIMIT = 8
  const PROJECT_LIMIT = 5
  const DEBOUNCE_MS = 150

  /** A card to offer, however it was found. */
  interface CardChoice {
    id: string
    title: string
    type: string
    /** Where it is filed, in words. */
    context: string
  }
  type Row = { key: string; card: CardChoice; path?: never } | { key: string; path: ProjectPath; card?: never }

  /** 1.0's project mention: "Brand / Stream / Project", shown and linked alike. */
  const projectLabel = (path: ProjectPath): string => [path.brand.name, path.stream.name, path.project.name].join(' / ')

  const found = (hit: CardSearchResult): CardChoice => ({ id: hit.card_id, title: hit.title, type: hit.type, context: hit.project_context })
  function recent(card: RecentCard): CardChoice {
    const place = card.places[0]
    return { id: card.id, title: card.title, type: card.type, context: place ? joinPath([place.brand_name, place.stream_name, place.project_name]) : '' }
  }

  async function load(wanted: string): Promise<CardChoice[]> {
    return wanted ? (await vault.searchCards(wanted, CARD_LIMIT)).map(found) : (await vault.recentCards(CARD_LIMIT)).map(recent)
  }

  let query = $state('')
  let cards = $state<CardChoice[]>([])
  let status = $state<'loading' | 'ready' | 'error'>('loading')
  let highlight = $state(0)
  let search = $state<HTMLInputElement | null>(null)

  // Once the popover has moved itself to the top of the page: moving a
  // focused field would drop its focus.
  onMount(() => void tick().then(() => search?.focus()))

  const projects = $derived(query.trim() ? searchProjects(vault.projectPaths(), query, PROJECT_LIMIT) : [])
  const rows = $derived<Row[]>([
    ...cards.map((card) => ({ key: `card:${card.id}`, card })),
    ...projects.map((path) => ({ key: `project:${path.project.id}`, path })),
  ])

  $effect(() => {
    const wanted = query.trim()
    let current = true
    const timer = setTimeout(
      () => {
        load(wanted).then(
          (loaded) => {
            if (!current) return
            cards = loaded
            status = 'ready'
            highlight = 0
          },
          () => {
            if (!current) return
            cards = []
            status = 'error'
          },
        )
      },
      wanted ? DEBOUNCE_MS : 0,
    )
    return () => {
      current = false
      clearTimeout(timer)
    }
  })

  function pick(row: Row | undefined): void {
    if (!row) return
    mentions.pick(row.card ? cardLink(row.card.title, row.card.id) : projectLink(projectLabel(row.path), row.path.project.id))
  }

  function onKeydown(event: KeyboardEvent): void {
    if (event.key !== 'ArrowDown' && event.key !== 'ArrowUp') return
    event.preventDefault()
    highlight = step(highlight, event.key === 'ArrowDown' ? 1 : -1, rows.length)
  }
</script>

<Popover anchor={mentions.field} label={t('mention.title')} onclose={() => mentions.close()} onenter={() => pick(rows[highlight])}>
  <div class="mention-picker">
    <div class="mention-search">
      <input class="mention-input" type="text" aria-label={t('mention.search')} placeholder={t('mention.search')} bind:value={query} oninput={() => (highlight = 0)} onkeydown={onKeydown} bind:this={search} />
    </div>
    {#if status === 'error'}<div class="mention-load-error" role="alert">{t('mention.failed')}</div>{/if}
    {#if rows.length > 0}
      <div class="mention-results" role="listbox" aria-label={t('mention.title')}>
        {#each rows as row, index (row.key)}
          <button class="mention-result" class:active={index === highlight} role="option" aria-selected={index === highlight} tabindex="-1" onpointerenter={() => (highlight = index)} onclick={() => pick(row)}>
            {#if row.card}
              <TypeBadge id={row.card.type} type={vault.cardType(row.card.type)} />
              <span class="mention-text">
                <span class="mention-label">{row.card.title}</span>
                {#if row.card.context}<span class="mention-subtitle">{row.card.context}</span>{/if}
              </span>
            {:else}
              <span class="mention-badge">{t('mention.project')}</span>
              <span class="mention-text"><span class="mention-label">{projectLabel(row.path)}</span></span>
            {/if}
          </button>
        {/each}
      </div>
    {:else if status === 'ready' && query.trim()}
      <div class="mention-empty">{t('mention.none')}</div>
    {/if}
  </div>
</Popover>

<style>
  /* 1.0's picker, filling the popover edge to edge. */
  .mention-picker {
    width: 340px;
    max-width: 100%;
    margin: calc(-1 * var(--space-1));
    overflow: hidden;
    background: var(--bg-surface);
    border-radius: var(--radius);
  }
  .mention-search {
    padding: 0.5rem;
    border-bottom: 1px solid var(--border-muted);
  }
  .mention-input {
    width: 100%;
    padding: 0.35rem 0.5rem;
    background: var(--bg-elevated);
    border: 1px solid var(--border);
    border-radius: 4px;
    color: var(--text-primary);
    font-size: 0.8rem;
    outline: none;
  }
  .mention-input:focus {
    border-color: var(--accent);
  }
  .mention-results {
    max-height: 240px;
    overflow-y: auto;
  }
  .mention-result {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    width: 100%;
    padding: 0.45rem 0.6rem;
    background: none;
    border: none;
    border-bottom: 1px solid var(--border-muted);
    color: var(--text-body);
    font-size: 0.8rem;
    text-align: left;
    cursor: pointer;
    transition: background var(--duration-fast);
  }
  .mention-result:last-child {
    border-bottom: none;
  }
  .mention-result:hover,
  .mention-result.active {
    background: var(--bg-elevated);
  }
  .mention-badge {
    flex-shrink: 0;
    padding: 0.1rem 0.35rem;
    background: var(--text-muted);
    border-radius: 3px;
    color: var(--on-color);
    font-size: 0.6rem;
    font-weight: 600;
    letter-spacing: 0.05em;
    text-transform: uppercase;
  }
  .mention-text {
    display: flex;
    flex: 1;
    flex-direction: column;
    min-width: 0;
    overflow: hidden;
  }
  .mention-label,
  .mention-subtitle {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .mention-subtitle {
    color: var(--text-muted);
    font-size: 0.65rem;
  }
  .mention-empty {
    padding: 0.6rem;
    color: var(--text-muted);
    font-size: 0.8rem;
    text-align: center;
  }
  .mention-load-error {
    padding: 0.5rem 0.6rem;
    border-bottom: 1px solid var(--border-muted);
    color: var(--danger);
    font-size: 0.75rem;
    text-align: center;
  }
</style>
