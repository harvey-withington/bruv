<script lang="ts">
  import { ChevronDown, ChevronRight, Plus, Trash2 } from 'lucide-svelte'
  import type { LLMRouter } from '../../lib/api/contract.gen'
  import { askConfirm } from '../../lib/confirm.svelte'
  import { t } from '../../lib/i18n'
  import type { LLMSettings } from '../../lib/llm/settings.svelte'
  import Spinner from '../Spinner.svelte'
  import RouterEditor from './RouterEditor.svelte'

  // The routers: each picks a model for a request by how complex it
  // looks. One is open at a time. Adding one needs a model to route to.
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

<p class="form-hint">{t('llm.router.hint')}</p>
{#if llm.routing.routers.length === 0}
  <p class="empty-note">{t('llm.router.empty')}</p>
{/if}
<ul>
  {#each llm.routing.routers as router (router.id)}
    {@const expanded = open === router.id}
    <li>
      <div class="head">
        <button class="toggle" aria-expanded={expanded} onclick={() => (open = expanded ? null : router.id)}>
          {#if expanded}<ChevronDown size={16} />{:else}<ChevronRight size={16} />{/if}
          <span class="name">{router.name}</span>
          <span class="count">{t('llm.router.rule_count', { count: router.rules?.length ?? 0 })}</span>
        </button>
        <button class="icon-btn danger" title={t('llm.router.delete_hint')} aria-label={t('llm.router.delete_named', { name: router.name })} onclick={() => void remove(router)}><Trash2 size={16} /></button>
      </div>
      {#if expanded}
        <div class="body">
          <RouterEditor {router} routing={llm.routing} providers={llm.providers} onchange={(next) => void llm.updateRouter(next)} preview={(task, message, tools) => llm.preview(router.id, task, message, tools)} />
        </div>
      {/if}
    </li>
  {/each}
</ul>
<div class="add">
  <button class="btn" disabled={noModels || adding} onclick={() => void add()}>
    {#if adding}<Spinner />{:else}<Plus size={16} />{/if}{t('llm.router.add')}
  </button>
  {#if noModels}<span class="form-hint">{t('llm.router.needs_model')}</span>{/if}
</div>

<style>
  ul {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
    margin: var(--space-2) 0;
    padding: 0;
    list-style: none;
  }
  li {
    background: var(--bg-surface);
    border: 1px solid var(--border);
    border-radius: var(--radius);
  }
  .head {
    display: flex;
    align-items: center;
    gap: var(--space-1);
    padding: 0 var(--space-1) 0 var(--space-2);
  }
  .toggle {
    display: flex;
    flex: 1;
    align-items: center;
    gap: var(--space-2);
    min-width: 0;
    min-height: var(--hit);
    padding: var(--space-1) 0;
    background: none;
    border: none;
    color: var(--text-primary);
    text-align: left;
    cursor: pointer;
  }
  .name {
    font-weight: 600;
    overflow-wrap: anywhere;
  }
  .count {
    margin-left: auto;
    color: var(--text-muted);
    font-size: var(--text-sm);
  }
  .body {
    padding: 0 var(--space-3) var(--space-3);
    border-top: 1px solid var(--border-muted);
  }
  .add {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-2);
  }
</style>
