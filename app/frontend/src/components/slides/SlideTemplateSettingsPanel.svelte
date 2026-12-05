<script lang="ts">
  import { untrack } from 'svelte'
  import type { TemplatePrefs } from '../../lib/api/contract.gen'
  import { draggable, dropZone, type DragItem } from '../../lib/dnd.svelte'
  import { t } from '../../lib/i18n'
  import { DROP_END, reorder } from '../../lib/reorder'
  import { session } from '../../lib/session.svelte'
  import { allVisible, type FieldVisible } from '../../lib/settingsSearch'
  import { autoOrder, compilePattern, template } from '../../lib/slides/templates'
  import { errorMessage, showToast } from '../../lib/toast.svelte'
  import DropLine from '../DropLine.svelte'
  import LoadError from '../LoadError.svelte'

  // Settings, Slide Templates, as 1.0's: how a slide left on Auto picks
  // its template. The templates that go by address are listed in the
  // order they are tried; the row itself drags to change it (no grip, as
  // 1.0). Each one's pattern can be replaced; one that doesn't compile is
  // said so as it is typed, and the template's own keeps matching. These
  // belong to the open vault, and each change is saved as it is made.
  interface Props {
    /** The dialog's search. */
    visible?: FieldVisible
  }
  let { visible = allVisible }: Props = $props()

  const ZONE = 'slide-templates'
  const stage = $derived(session.vault?.stage ?? null)
  const prefs = $derived(stage?.templatePrefs ?? {})
  const order = $derived(autoOrder(prefs))
  let saving = $state(false)
  /** Counts the saves that failed: the fields are drawn again then, to show what the vault still holds. */
  let failures = $state(0)
  /** What is being typed in each pattern, by template id, until it is saved. */
  let typed = $state<Record<string, string>>({})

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
      typed = {}
      saving = false
    }
  }

  const move = (id: string, before: string) => void save({ ...prefs, order: reorder(order.map((each) => ({ id: each })), id, before).map((each) => each.id) })

  /** Replaces a template's pattern; an empty one goes back to the template's own. */
  function setPattern(id: string, source: string): void {
    const urlOverrides = Object.fromEntries(Object.entries({ ...prefs.urlOverrides, [id]: source.trim() }).filter(([, pattern]) => pattern !== ''))
    if ((prefs.urlOverrides?.[id] ?? '') !== source.trim()) void save({ ...prefs, order, urlOverrides })
  }

  const invalid = (pattern: string): boolean => pattern.trim() !== '' && !compilePattern(pattern.trim())
</script>

{#if visible('slide_templates')}
  {#if !stage}
    <p class="intro">{t('slide.settings.no_vault')}</p>
  {:else if stage.prefsState === 'error'}
    <LoadError message={t('slide.error.load_prefs', { error: stage.prefsError })} onretry={() => void stage.loadTemplatePrefs()} />
  {:else if stage.prefsState !== 'ready'}
    <p class="intro">{t('common.loading')}</p>
  {:else}
    <p class="intro">{t('slide.settings.intro')}</p>
    <ol class="tpl-list" use:dropZone={{ id: ZONE, accepts, ondrop: (item, before) => move(item.id, before) }}>
      {#each order as id, index (id)}
        {@const override = prefs.urlOverrides?.[id] ?? ''}
        {@const pattern = typed[id] ?? override}
        {@const name = t(`slide.template.${id}`)}
        <DropLine zone={ZONE} before={id} />
        <li class="tpl-row" use:draggable={{ kind: 'slide-template', id, zone: ZONE, disabled: saving }}>
          <div class="tpl-head">
            <span class="tpl-rank">{index + 1}</span>
            <span class="tpl-name">{name}</span>
            {#if override !== ''}
              <button class="tpl-reset" type="button" disabled={saving} aria-label={t('slide.settings.reset_named', { name })} onclick={() => setPattern(id, '')}>{t('slide.settings.reset')}</button>
            {/if}
          </div>
          <label class="tpl-pattern">
            <span class="pattern-label">{t('slide.settings.pattern_label')}</span>
            {#key failures}
              <input type="text" autocomplete="off" spellcheck="false" aria-label={t('slide.settings.pattern', { name })} aria-invalid={invalid(pattern)} placeholder={template(id)?.urlPattern ?? ''} disabled={saving} value={override} oninput={(event) => (typed[id] = event.currentTarget.value)} onchange={(event) => setPattern(id, event.currentTarget.value)} />
            {/key}
          </label>
          {#if invalid(pattern)}
            <p class="pattern-error" role="alert">{t('slide.settings.pattern_invalid')}</p>
          {/if}
        </li>
      {/each}
      <DropLine zone={ZONE} before={DROP_END} />
    </ol>
  {/if}
{/if}

<style>
  .intro {
    font-size: 0.8rem;
    color: var(--text-muted);
    margin: 0 0 0.75rem;
    line-height: 1.45;
  }
  .tpl-list {
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
    margin: 0;
    padding: 0;
    list-style: none;
  }
  .tpl-row {
    border: 1px solid var(--border);
    border-radius: 8px;
    padding: 0.6rem 0.75rem;
    background: var(--bg-elevated);
  }
  .tpl-head {
    display: flex;
    align-items: center;
    gap: 0.5rem;
  }
  .tpl-rank {
    font-size: 0.7rem;
    font-weight: 600;
    color: var(--text-muted);
    min-width: 1.1rem;
  }
  .tpl-name {
    font-size: 0.85rem;
    font-weight: 500;
    color: var(--text-primary);
  }
  .tpl-reset {
    margin-left: auto;
    background: none;
    border: none;
    color: var(--accent);
    font-size: 0.75rem;
    cursor: pointer;
    padding: 0.15rem 0.3rem;
  }
  .tpl-pattern {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    margin-top: 0.45rem;
  }
  .pattern-label {
    font-size: 0.75rem;
    color: var(--text-secondary);
    white-space: nowrap;
  }
  .tpl-pattern input {
    flex: 1;
    font-family: var(--font-mono);
    font-size: 0.78rem;
    padding: 0.4rem 0.55rem;
    border-radius: 6px;
    border: 1px solid var(--border);
    background: transparent;
    color: var(--text-primary);
    outline: none;
    min-width: 0;
  }
  .tpl-pattern input:focus {
    border-color: var(--accent);
  }
  .pattern-error {
    margin: 0.35rem 0 0;
    font-size: 0.75rem;
    color: var(--danger);
  }
</style>
