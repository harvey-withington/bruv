<script lang="ts">
  import { draggable, dropZone, type DragItem } from '../../lib/dnd.svelte'
  import { t } from '../../lib/i18n'
  import { DROP_END, reorder } from '../../lib/reorder'
  import type { SettingsForm } from '../../lib/settingsForm.svelte'
  import { allVisible, type FieldVisible } from '../../lib/settingsSearch'
  import { autoOrder, compilePattern, template } from '../../lib/slides/templates'
  import DropLine from '../DropLine.svelte'

  // Settings, Slide Templates, as 1.0's: how a slide left on Auto picks
  // its template. The templates that go by address are listed in the
  // order they are tried; the row itself drags to change it (no grip, as
  // 1.0). Each one's pattern can be replaced; one that doesn't compile is
  // said so as it is typed, and the template's own keeps matching. These
  // belong to the open vault, and are the form's `slideTemplates`
  // section, saved with the dialog.
  interface Props {
    form: SettingsForm
    /** The dialog's search. */
    visible?: FieldVisible
  }
  let { form, visible = allVisible }: Props = $props()

  const ZONE = 'slide-templates'
  const prefs = $derived(form.slideTemplates.draft)
  const order = $derived(autoOrder(prefs ?? {}))

  const accepts = (item: DragItem): boolean => item.kind === 'slide-template'

  function move(id: string, before: string): void {
    if (prefs) prefs.order = reorder(order.map((each) => ({ id: each })), id, before).map((each) => each.id)
  }

  /** Replaces a template's pattern; an empty one goes back to the template's own. */
  function setPattern(id: string, source: string): void {
    if (!prefs) return
    prefs.urlOverrides = Object.fromEntries(Object.entries({ ...prefs.urlOverrides, [id]: source }).filter(([, pattern]) => pattern.trim() !== ''))
  }

  const invalid = (pattern: string): boolean => pattern.trim() !== '' && !compilePattern(pattern.trim())
</script>

{#if visible('slide_templates')}
  {#if form.slideTemplates.state === 'absent'}
    <p class="intro">{t('slide.settings.no_vault')}</p>
  {:else if prefs}
    <p class="intro">{t('slide.settings.intro')}</p>
    <ol class="tpl-list" use:dropZone={{ id: ZONE, accepts, ondrop: (item, before) => move(item.id, before) }}>
      {#each order as id, index (id)}
        {@const pattern = prefs.urlOverrides?.[id] ?? ''}
        {@const name = t(`slide.template.${id}`)}
        <DropLine zone={ZONE} before={id} />
        <li class="tpl-row" use:draggable={{ kind: 'slide-template', id, zone: ZONE }}>
          <div class="tpl-head">
            <span class="tpl-rank">{index + 1}</span>
            <span class="tpl-name">{name}</span>
            {#if pattern !== ''}
              <button class="tpl-reset" type="button" aria-label={t('slide.settings.reset_named', { name })} onclick={() => setPattern(id, '')}>{t('slide.settings.reset')}</button>
            {/if}
          </div>
          <label class="tpl-pattern">
            <span class="pattern-label">{t('slide.settings.pattern_label')}</span>
            <input type="text" autocomplete="off" spellcheck="false" aria-label={t('slide.settings.pattern', { name })} aria-invalid={invalid(pattern)} placeholder={template(id)?.urlPattern ?? ''} value={pattern} oninput={(event) => setPattern(id, event.currentTarget.value)} onchange={(event) => setPattern(id, event.currentTarget.value.trim())} />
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
