<script lang="ts">
  import { GripVertical, RotateCcw } from 'lucide-svelte'
  import { untrack } from 'svelte'
  import type { TemplatePrefs } from '../../lib/api/contract.gen'
  import { draggable, dropZone, type DragItem } from '../../lib/dnd.svelte'
  import { t } from '../../lib/i18n'
  import { DROP_END, reorder } from '../../lib/reorder'
  import { session } from '../../lib/session.svelte'
  import { autoOrder, compilePattern, template } from '../../lib/slides/templates'
  import { errorMessage, showToast } from '../../lib/toast.svelte'
  import DropLine from '../DropLine.svelte'
  import LoadError from '../LoadError.svelte'

  // Settings, Slide templates: how a slide left on Auto picks its
  // template. The templates that go by address are listed in the order
  // they are tried, dragged to change it; each one's pattern can be
  // replaced. These belong to the open vault, and each change is saved
  // as it is made.
  const ZONE = 'slide-templates'
  const stage = $derived(session.vault?.stage ?? null)
  const prefs = $derived(stage?.templatePrefs ?? {})
  const order = $derived(autoOrder(prefs))
  let saving = $state(false)
  /** Counts the saves that failed: the fields are drawn again then, to show what the vault still holds. */
  let failures = $state(0)

  $effect(() => {
    const store = stage
    untrack(() => void store?.loadTemplatePrefs())
  })

  const accepts = (item: DragItem): boolean => item.kind === 'slide-template'

  async function save(next: TemplatePrefs): Promise<void> {
    if (!stage) return
    saving = true
    try {
      await stage.saveTemplatePrefs(next)
    } catch (error) {
      showToast(t('slide.error.save_prefs', { error: errorMessage(error) }), 'error')
      await stage.loadTemplatePrefs()
      failures += 1
    } finally {
      saving = false
    }
  }

  const move = (id: string, before: string) => void save({ ...prefs, order: reorder(order.map((each) => ({ id: each })), id, before).map((each) => each.id) })

  /** Replaces a template's pattern; an empty one goes back to the template's own. */
  function setPattern(id: string, source: string): void {
    const urlOverrides = Object.fromEntries(Object.entries({ ...prefs.urlOverrides, [id]: source.trim() }).filter(([, pattern]) => pattern !== ''))
    if ((prefs.urlOverrides?.[id] ?? '') !== source.trim()) void save({ ...prefs, order, urlOverrides })
  }
</script>

{#if !stage}
  <p class="empty-note">{t('slide.settings.no_vault')}</p>
{:else if stage.prefsState === 'error'}
  <LoadError message={t('slide.error.load_prefs', { error: stage.prefsError })} onretry={() => void stage.loadTemplatePrefs()} />
{:else if stage.prefsState !== 'ready'}
  <p class="empty-note">{t('common.loading')}</p>
{:else}
  <p class="form-hint">{t('slide.settings.intro')}</p>
  <ol use:dropZone={{ id: ZONE, accepts, ondrop: (item, before) => move(item.id, before) }}>
    {#each order as id, index (id)}
      {@const own = template(id)?.urlPattern ?? ''}
      {@const override = prefs.urlOverrides?.[id] ?? ''}
      {@const name = t(`slide.template.${id}`)}
      <DropLine zone={ZONE} before={id} />
      <li use:draggable={{ kind: 'slide-template', id, zone: ZONE, handle: '.grip', disabled: saving }}>
        <span class="grip" title={t('common.drag')}><GripVertical size={14} /></span>
        <span class="rank">{index + 1}</span>
        <div class="body">
          <span class="name">{name}</span>
          {#key failures}
            <input class="field" type="text" autocomplete="off" spellcheck="false" aria-label={t('slide.settings.pattern', { name })} aria-invalid={override !== '' && !compilePattern(override)} placeholder={own} disabled={saving} value={override} onchange={(event) => setPattern(id, event.currentTarget.value)} />
          {/key}
          {#if override !== '' && !compilePattern(override)}
            <p class="form-failure" role="alert">{t('slide.settings.pattern_invalid')}</p>
          {/if}
        </div>
        <button class="icon-btn small" disabled={override === '' || saving} title={t(override === '' ? 'slide.settings.reset_none' : 'slide.settings.reset')} aria-label={t('slide.settings.reset_named', { name })} onclick={() => setPattern(id, '')}><RotateCcw size={14} /></button>
      </li>
    {/each}
    <DropLine zone={ZONE} before={DROP_END} />
  </ol>
  <p class="form-hint">{t('slide.settings.pattern_hint')}</p>
{/if}

<style>
  ol {
    display: grid;
    gap: var(--space-2);
    margin: var(--space-3) 0;
    padding: 0;
    list-style: none;
  }
  li {
    display: flex;
    align-items: flex-start;
    gap: var(--space-2);
    padding: var(--space-2);
    background: var(--bg-surface);
    border: 1px solid var(--border);
    border-radius: var(--radius-sm);
  }
  .rank {
    flex: none;
    min-width: 1.25rem;
    color: var(--text-muted);
    font-variant-numeric: tabular-nums;
    text-align: right;
  }
  .body {
    display: grid;
    flex: 1;
    gap: var(--space-1);
    min-width: 0;
  }
  .name {
    font-weight: 500;
  }
  input {
    font-family: var(--font-mono);
    font-size: var(--text-sm);
  }
</style>
