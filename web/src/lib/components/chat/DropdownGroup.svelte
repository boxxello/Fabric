<script lang="ts">
  import Patterns from "./Patterns.svelte";
  import Models from "./Models.svelte";
  import ModelConfig from "./ModelConfig.svelte";
  import SessionSelector from "./SessionSelector.svelte";
  import { Select } from "$lib/components/ui/select";
  import { Label } from "$lib/components/ui/label";
  import { languageStore } from '$lib/store/language-store';
  import { strategies, selectedStrategy, fetchStrategies } from '$lib/store/strategy-store';
  import { patternVariables } from '$lib/store/pattern-store';
  import { onMount } from 'svelte';

  const languages = [
    { code: '', name: 'Default Language' },
    { code: 'en', name: 'English' },
    { code: 'fr', name: 'French' },
    { code: 'es', name: 'Spanish' },
    { code: 'de', name: 'German' },
    { code: 'zh', name: 'Chinese' },
    { code: 'ja', name: 'Japanese' },
    { code: 'it', name: 'Italian' }
  ];

  let variablesJsonString = '';

  // Parse JSON string and update variables store
  function updateVariables() {
    try {
      if (variablesJsonString.trim() === '') {
        patternVariables.set({});
      } else {
        const parsed = JSON.parse(variablesJsonString);
        if (typeof parsed === 'object' && parsed !== null && !Array.isArray(parsed)) {
          patternVariables.set(parsed);
        }
      }
    } catch (e) {
      // Don't update the store if JSON is invalid - just ignore the error
      // This allows partial typing without breaking
    }
  }

  onMount(() => {
    fetchStrategies();
  });
</script>

<div class="grid gap-3 xl:grid-cols-[minmax(0,1.4fr)_minmax(20rem,1fr)]">
  <div class="grid gap-3 md:grid-cols-2">
    <div class="space-y-1.5">
      <Label class="block text-xs text-white/70">Pattern</Label>
      <Patterns />
    </div>

    <div class="space-y-1.5">
      <Label class="block text-xs text-white/70">Model</Label>
      <Models />
    </div>

    <div class="space-y-1.5">
      <Label class="block text-xs text-white/70">Language</Label>
      <Select
        bind:value={$languageStore}
        class="h-9 bg-primary-800/30 border-none hover:bg-primary-800/40 transition-colors"
      >
        {#each languages as lang}
          <option value={lang.code}>{lang.name}</option>
        {/each}
      </Select>
    </div>

    <div class="space-y-1.5">
      <Label class="block text-xs text-white/70">Strategy</Label>
      <Select
        bind:value={$selectedStrategy}
        class="h-9 bg-primary-800/30 border-none hover:bg-primary-800/40 transition-colors"
      >
        <option value="">None</option>
        {#each $strategies as strategy}
          <option value={strategy.name}>{strategy.name} - {strategy.description}</option>
        {/each}
      </Select>
    </div>

    <div class="md:col-span-2">
      <SessionSelector />
    </div>

    <div class="md:col-span-2 space-y-1.5">
      <Label for="pattern-variables" class="block text-xs text-white/70">Pattern Variables (JSON)</Label>
      <textarea
        id="pattern-variables"
        bind:value={variablesJsonString}
        on:input={updateVariables}
        placeholder="{`{\"lang_code\": \"fr\", \"role\": \"expert\"}`}"
        class="min-h-24 w-full rounded-md border-none bg-primary-800/30 px-3 py-2 text-sm text-white placeholder-white/50 transition-colors hover:bg-primary-800/40 focus:outline-none focus:ring-1 focus:ring-white/20"
        style="font-family: 'JetBrains Mono', 'Fira Code', 'Consolas', monospace;"
      ></textarea>
    </div>
  </div>

  <div class="rounded-lg border border-white/5 bg-background/5 p-1">
    <ModelConfig />
  </div>
</div>
