<script lang="ts">
  import { ChevronDown, ChevronRight, Plus, Trash2 } from 'lucide-svelte'
  import type { LLMRouter } from '../../lib/api/contract.gen'
  import { askConfirm } from '../../lib/confirm.svelte'
  import { t } from '../../lib/i18n'
  import type { LLMSettings } from '../../lib/llm/settings.svelte'
  import RouterEditor from './RouterEditor.svelte'

  // The routers, as 1.0's: each picks a model for a request by how complex
  // it looks. One is open at a time. Adding one needs a model to route to.
  interface Props {
    llm: LLMSettings
  }
  let { llm }: Props = $props()

  let open = $state<string | null>(null)
  let adding = $state(false)
  const noModels = $derived(llm.routing.models.length === 0)

  async function add(): Promise<void> {
    adding = true
    const id = await llm.addRouter()
    adding = false
    if (id) open = id
  }

  async function remove(router: LLMRouter): Promise<void> {
    const confirmed = await askConfirm({ title: t('llm.router.delete_title', { name: router.name }), message: t('llm.router.delete_message'), confirmLabel: t('common.delete') })
    if (confirmed) void llm.removeRouter(router.id)
  }
</script>

<div class="routers">
  {#if llm.routing.routers.length === 0}
    <p class="routers-empty">{t('llm.router.empty')}</p>
  {/if}
  {#each llm.routing.routers as router (router.id)}
    {@const expanded = open === router.id}
    <div class="router-row" class:expanded>
      <div class="router-head">
        <button class="router-toggle" aria-expanded={expanded} onclick={() => (open = expanded ? null : router.id)}>
          {#if expanded}<ChevronDown size={14} />{:else}<ChevronRight size={14} />{/if}
          <span class="router-name">{router.name}</span>
          <span class="router-meta">{t('llm.router.rule_count', { count: router.rules?.length ?? 0 })}</span>
        </button>
        <button class="btn subtle router-delete" title={t('llm.router.delete_hint')} aria-label={t('llm.router.delete_named', { name: router.name })} onclick={() => void remove(router)}><Trash2 size={12} /> {t('common.delete')}</button>
      </div>
      {#if expanded}
        <div class="router-body">
          <RouterEditor {router} routing={llm.routing} providers={llm.providers} onchange={(next) => void llm.updateRouter(next)} preview={(task, message, tools) => llm.preview(router.id, task, message, tools)} />
        </div>
      {/if}
    </div>
  {/each}
  <button class="add-btn" disabled={noModels || adding} onclick={() => void add()}><Plus size={14} /> {t('llm.router.add')}</button>
  {#if noModels}<p class="routers-empty">{t('llm.router.needs_model')}</p>{/if}
</div>

<style>
  .routers {
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
  }
  .routers-empty {
    margin: 0;
    color: var(--text-muted);
    font-size: 0.8rem;
    font-style: italic;
  }
  .router-row {
    border: 1px solid var(--border);
    border-radius: 6px;
    overflow: hidden;
  }
  .router-row.expanded {
    border-color: color-mix(in srgb, var(--accent) 40%, var(--border));
  }
  .router-head {
    display: flex;
    align-items: center;
  }
  .router-toggle {
    display: flex;
    flex: 1;
    align-items: center;
    gap: 0.4rem;
    min-width: 0;
    padding: 0.5rem 0.65rem;
    background: none;
    border: none;
    color: var(--text-body);
    font-size: 0.82rem;
    text-align: left;
    cursor: pointer;
  }
  .router-toggle:hover {
    background: var(--bg-subtle-hover);
  }
  .router-name {
    font-weight: 500;
    overflow-wrap: anywhere;
  }
  .router-meta {
    margin-left: auto;
    color: var(--text-muted);
    font-size: 0.7rem;
  }
  .btn.subtle {
    min-height: 0;
    padding: 0.35rem 0.75rem;
    background: none;
    border-color: transparent;
    border-radius: 6px;
    color: var(--text-muted);
    font-size: 0.78rem;
  }
  .router-delete:hover:not(:disabled) {
    color: var(--danger);
  }
  .router-body {
    padding: 0.65rem;
    background: var(--bg-elevated);
    border-top: 1px solid var(--border-muted);
  }
  .add-btn {
    display: flex;
    align-items: center;
    gap: 0.3rem;
    padding: 0.35rem 0.65rem;
    background: none;
    border: 1px dashed var(--border);
    border-radius: 6px;
    color: var(--text-muted);
    font-size: 0.8rem;
    cursor: pointer;
  }
  .add-btn:hover:not(:disabled) {
    border-color: var(--accent);
    color: var(--accent);
  }
  .add-btn:disabled {
    opacity: 0.5;
    cursor: default;
  }
</style>
