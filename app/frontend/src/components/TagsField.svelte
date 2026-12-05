<script lang="ts">
  import type { ProjectTag } from '../lib/api/contract.gen'
  import { t } from '../lib/i18n'
  import { layer } from '../lib/layers'
  import { step } from '../lib/pins'
  import { addTags, hasTag, removeTag, suggestTags, tagLook } from '../lib/tags'
  import Popover from './Popover.svelte'
  import TagChip from './TagChip.svelte'

  // A card's tags: chips, and a field that adds more. Focusing the field
  // offers the project's tags the card lacks; typing narrows them, and a
  // name that is new is added as typed. A comma adds what is typed so far.
  interface Props {
    tags: readonly string[]
    /** The project's tags: the ones on offer, with their colours and icons. */
    projectTags?: readonly ProjectTag[]
    tagColors?: Readonly<Record<string, string>>
    onchange: (tags: string[]) => void
  }
  let { tags, projectTags = [], tagColors = {}, onchange }: Props = $props()

  let draft = $state('')
  let focused = $state(false)
  let offering = $state(false)
  let highlight = $state(-1)
  let field = $state<HTMLInputElement | null>(null)
  let box = $state<HTMLElement | null>(null)
  const offersId = $props.id()

  const suggestions = $derived(suggestTags(projectTags, tags, draft))
  const typed = $derived(draft.trim())
  const isNew = $derived(typed !== '' && !hasTag(tags, typed) && !projectTags.some((tag) => tag.name.toLowerCase() === typed.toLowerCase()))
  const showList = $derived(offering && focused && (suggestions.length > 0 || isNew))

  function add(text: string): void {
    const next = addTags(tags, text)
    draft = ''
    highlight = -1
    if (next !== tags) onchange([...next])
  }

  function onInput(): void {
    offering = true
    highlight = -1
    if (draft.includes(',')) add(draft)
  }

  function onEnter(event: KeyboardEvent): boolean | void {
    add(suggestions[highlight]?.name ?? draft)
    if (event.ctrlKey || event.metaKey) return false // and on to the card, which closes
  }

  // The offers, while showing, take Escape first; the next one empties the field.
  function onEscape(): void {
    draft = ''
    field?.blur()
  }

  function onKeydown(event: KeyboardEvent): void {
    if (event.key !== 'ArrowDown' && event.key !== 'ArrowUp') return
    event.preventDefault()
    offering = true
    highlight = step(highlight, event.key === 'ArrowDown' ? 1 : -1, suggestions.length)
  }
</script>

<div class="tags" bind:this={box} use:layer={{ enabled: focused, onEscape, onEnter }}>
  {#each tags as name (name)}
    <TagChip look={tagLook(name, projectTags, tagColors)} onremove={() => onchange([...removeTag(tags, name)])} />
  {/each}
  <input
    type="text"
    role="combobox"
    aria-label={t('tags.add')}
    aria-expanded={showList}
    aria-controls={offersId}
    aria-autocomplete="list"
    placeholder={t('tags.placeholder')}
    enterkeyhint="done"
    bind:value={draft}
    bind:this={field}
    oninput={onInput}
    onkeydown={onKeydown}
    onfocus={() => ((focused = true), (offering = true))}
    onblur={() => (focused = false)}
  />
</div>

{#if showList}
  <Popover anchor={box} label={t('tags.offers')} role="listbox" onclose={() => (offering = false)} onenter={onEnter}>
    <!-- pointerdown is prevented so the field keeps focus while a tag is picked. -->
    <div id={offersId} class="offers" role="presentation" onpointerdown={(event) => event.preventDefault()}>
      {#each suggestions as tag, index (tag.id)}
        <button class="menu-item" class:selected={index === highlight} role="option" aria-selected={index === highlight} tabindex="-1" onclick={() => add(tag.name)}>
          <TagChip look={{ name: tag.name, color: tag.color || undefined, icon: tag.icon }} />
        </button>
      {/each}
      {#if isNew}
        <p class="empty-note">{t('tags.create', { name: typed })}</p>
      {/if}
    </div>
  </Popover>
{/if}

<style>
  /* 1.0's tags row: chips, then a small boxed field. */
  .tags {
    display: flex;
    flex: 1;
    flex-wrap: wrap;
    align-items: center;
    gap: 0.3rem;
    min-width: 0;
  }
  input {
    flex-shrink: 1;
    width: 100px;
    padding: 0.25rem 0.4rem;
    background: var(--bg-elevated);
    border: 1px solid var(--border);
    border-radius: 4px;
    color: var(--text-primary);
    font-size: 0.75rem;
  }
  input:focus {
    outline: none;
    border-color: var(--accent);
  }
  .offers {
    min-width: 12rem;
  }
  .empty-note {
    padding: var(--space-1) var(--space-3);
  }
</style>
