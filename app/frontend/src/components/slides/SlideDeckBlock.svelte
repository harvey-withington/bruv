<script lang="ts">
  import { Plus, Scissors } from 'lucide-svelte'
  import { captureDialog } from '../../lib/capture/dialog.svelte'
  import { askConfirm } from '../../lib/confirm.svelte'
  import { t } from '../../lib/i18n'
  import { currentIndex, goTo } from '../../lib/slides/console'
  import { addSlide, asDeck, duplicateSlide, moveSlide, newSlide, removeSlide, replaceSlide, type Deck, type DeckSlide } from '../../lib/slides/deck'
  import { errorMessage, showToast } from '../../lib/toast.svelte'
  import type { BlockEditorProps, BlockHost } from '../blocks/types'
  import DeckConsole from './DeckConsole.svelte'
  import SlideEditorDialog from './SlideEditorDialog.svelte'
  import SlideList from './SlideList.svelte'

  // A slide deck on a card: its slides, in order, each opened to edit;
  // and the console that presents it. The deck is the block's value;
  // where the presentation is, and whether its output is on, are not.
  interface Props extends BlockEditorProps {
    host: BlockHost
  }
  let { block, onchange, host }: Props = $props()

  const deck = $derived(asDeck(block.value))
  const live = $derived(host.vault.stage.live(host.cardId, block.id))
  const current = $derived(currentIndex(live, deck.slides.length))

  /** The slide open in the editor, and whether it has yet to join the deck. */
  let editing = $state<{ slide: DeckSlide; fresh: boolean } | null>(null)

  const save = (next: Deck) => onchange({ value: next })

  function saved(slide: DeckSlide): void {
    if (!editing) return
    save(editing.fresh ? addSlide(deck, slide) : replaceSlide(deck, slide))
    editing = null
  }

  async function remove(slide: DeckSlide, name: string): Promise<void> {
    const sure = await askConfirm({ title: t('slide.delete.title', { name }), confirmLabel: t('common.delete'), danger: true })
    if (sure) save(removeSlide(deck, slide.id))
  }

  async function show(index: number): Promise<void> {
    if (index === current) return
    try {
      await host.vault.stage.send(host.cardId, block.id, goTo(live, index))
    } catch (error) {
      showToast(t('slide.error.command', { error: errorMessage(error) }), 'error')
    }
  }
</script>

<div class="deck">
  {#if deck.slides.length === 0}
    <p class="empty">{t('slide.list.empty')}</p>
  {:else}
    <SlideList
      vault={host.vault}
      blockId={block.id}
      slides={deck.slides}
      {current}
      onshow={(index) => void show(index)}
      onedit={(slide) => (editing = { slide, fresh: false })}
      onduplicate={(slide) => save(duplicateSlide(deck, slide.id))}
      ondelete={(slide, name) => void remove(slide, name)}
      onmove={(id, before) => save(moveSlide(deck, id, before))}
    />
  {/if}

  <DeckConsole vault={host.vault} cardId={host.cardId} blockId={block.id} slides={deck.slides}>
    <button class="deck-btn" onclick={() => (editing = { slide: newSlide(), fresh: true })}><Plus size={14} /> {t('slide.list.add')}</button>
    <button class="deck-btn" title={t('slide.list.capture_hint')} onclick={() => captureDialog.open({ deck: { cardId: host.cardId, blockId: block.id, title: host.cardTitle } })}><Scissors size={14} /> {t('slide.list.capture')}</button>
  </DeckConsole>
</div>

{#if editing}
  {#key editing.slide.id}
    <SlideEditorDialog vault={host.vault} cardId={host.cardId} slide={editing.slide} theme={deck.theme} onsave={saved} onclose={() => (editing = null)} />
  {/key}
{/if}

<style>
  .deck {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
  }
  .empty {
    margin: 0;
    padding: 10px 0;
    color: var(--text-muted);
    font-size: var(--text-sm);
  }
</style>
