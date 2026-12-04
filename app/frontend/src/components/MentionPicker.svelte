<script lang="ts">
  import { onMount, tick } from 'svelte'
  import type { CardSearchResult, RecentCard } from '../lib/api/contract.gen'
  import { t } from '../lib/i18n'
  import { cardLink, mentions, projectLink, searchProjects } from '../lib/mentions.svelte'
  import { joinPath, projectLabel, step } from '../lib/pins'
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
    <input class="field" type="search" aria-label={t('mention.search')} placeholder={t('mention.search')} bind:value={query} oninput={() => (highlight = 0)} onkeydown={onKeydown} bind:this={search} />
    <ul role="listbox" aria-label={t('mention.title')}>
      {#each rows as row, index (row.key)}
        <li role="option" aria-selected={index === highlight}>
          <button class="menu-item" class:selected={index === highlight} tabindex="-1" onpointerenter={() => (highlight = index)} onclick={() => pick(row)}>
            {#if row.card}
              <TypeBadge id={row.card.type} type={vault.cardType(row.card.type)} />
              <span class="text">
                <span class="title">{row.card.title}</span>
                {#if row.card.context}<span class="context">{row.card.context}</span>{/if}
              </span>
            {:else}
              <span class="kind">{t('mention.project')}</span>
              <span class="text"><span class="title">{projectLabel(row.path)}</span></span>
            {/if}
          </button>
        </li>
      {:else}
        {#if status === 'ready'}<li class="empty-note">{t('mention.none')}</li>{/if}
      {/each}
      {#if status === 'error'}<li class="form-failure" role="alert">{t('mention.failed')}</li>{/if}
    </ul>
  </div>
</Popover>

<style>
  .mention-picker {
    display: flex;
    flex-direction: column;
    gap: var(--space-1);
    width: 340px;
    max-width: 100%;
  }
  ul {
    margin: 0;
    padding: 0;
    list-style: none;
  }
  .menu-item {
    padding: var(--space-1) var(--space-2);
    font-weight: 400;
  }
  .menu-item.selected {
    background: var(--bg-hover);
    color: var(--text-body);
  }
  .text {
    display: flex;
    flex-direction: column;
    min-width: 0;
  }
  .title,
  .context {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .context {
    color: var(--text-muted);
    font-size: var(--text-sm);
  }
  .kind {
    flex: none;
    padding: 0 var(--space-1);
    background: var(--bg-subtle);
    border-radius: var(--radius-sm);
    color: var(--text-muted);
    font-size: var(--text-sm);
  }
  .empty-note,
  .form-failure {
    padding: var(--space-2);
  }
</style>
