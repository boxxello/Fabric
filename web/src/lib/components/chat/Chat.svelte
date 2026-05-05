<script lang="ts">
  import ChatInput from "./ChatInput.svelte";
  import ChatMessages from "./ChatMessages.svelte";
  import Transcripts from "./Transcripts.svelte";
  import DropdownGroup from "./DropdownGroup.svelte";
  import NoteDrawer from "$lib/components/ui/noteDrawer/NoteDrawer.svelte";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import { Label } from "$lib/components/ui/label";
  import { Checkbox } from "$lib/components/ui/checkbox";
  import Tooltip from "$lib/components/ui/tooltip/Tooltip.svelte";
  import { obsidianSettings } from "$lib/store/obsidian-store";
  import { featureFlags } from "$lib/config/features";
  import { getDrawerStore } from '@skeletonlabs/skeleton';
  import { systemPrompt } from "$lib/store/pattern-store";
  import { youtubeAttachment } from "$lib/store/youtube-store";
  import { onMount } from "svelte";

  const drawerStore = getDrawerStore();
  function openDrawer() {
    drawerStore.open({});
  }

  // Column width state (percentage values)
  let leftColumnWidth = 50;
  let rightColumnWidth = 50;
  let isDragging = false;
  let isPatternPreviewOpen = false;

  // Handle horizontal resize functionality
  function startResize(e: MouseEvent | KeyboardEvent) {
    isDragging = true;
    e.preventDefault();
    
    // Add event listeners for drag and release
    window.addEventListener('mousemove', handleResize);
    window.addEventListener('mouseup', stopResize);
  }
  
  // Handle keyboard events for accessibility
  function handleKeyDown(e: KeyboardEvent) {
    // Only respond to Enter or Space key
    if (e.key === 'Enter' || e.key === ' ') {
      startResize(e);
    }
  }
  
  function handleResize(e: MouseEvent) {
    if (!isDragging) return;
    
    // Get container dimensions
    const container = document.querySelector('.chat-container');
    if (!container) return;
    
    const containerRect = container.getBoundingClientRect();
    const containerWidth = containerRect.width;
    
    // Calculate percentage based on mouse position
    const percentage = ((e.clientX - containerRect.left) / containerWidth) * 100;
    
    // Apply constraints (left: 40-80%, right: 20-60%)
    leftColumnWidth = Math.min(Math.max(percentage, 40), 80);
    rightColumnWidth = 100 - leftColumnWidth;
  }
  
  function stopResize() {
    isDragging = false;
    window.removeEventListener('mousemove', handleResize);
    window.removeEventListener('mouseup', stopResize);
  }

  // Clean up event listeners when component is destroyed
  onMount(() => {
    return () => {
      window.removeEventListener('mousemove', handleResize);
      window.removeEventListener('mouseup', stopResize);
    };
  });

  $: showObsidian = $featureFlags.enableObsidianIntegration;
</script>

<div class="chat-container flex w-full min-h-0 h-full gap-0 overflow-hidden p-2">
  <!-- Left Column -->
  <aside class="left-column flex min-h-0 flex-col gap-2 pr-2" style="width: {leftColumnWidth}%">
    <!-- Dropdowns Group with Model Config -->
    <div class="shrink-0 rounded-lg bg-background/5 p-2">
      <div class="rounded-lg bg-background/10">
        <DropdownGroup />
      </div>
    </div>

    <div class="flex min-h-0 flex-1 flex-col gap-2 overflow-hidden">
      <div class="system-instructions flex min-h-0 flex-1 flex-col gap-2 overflow-hidden pr-1">
        <section class="shrink-0 rounded-lg bg-background/5 p-2">
          <button
            class="flex w-full items-center justify-between gap-3 rounded-md px-1 py-1 text-left transition-colors hover:bg-white/5"
            type="button"
            aria-expanded={isPatternPreviewOpen}
            on:click={() => (isPatternPreviewOpen = !isPatternPreviewOpen)}
          >
            <div class="min-w-0">
              <h2 class="text-sm font-medium text-foreground">Pattern Preview</h2>
              <p class="truncate text-xs text-muted-foreground">
                {$systemPrompt ? 'View the selected instruction layer.' : 'Select a pattern to preview instructions.'}
              </p>
            </div>
            <span class="shrink-0 text-xs text-muted-foreground transition-transform" class:rotate-180={isPatternPreviewOpen}>
              ▼
            </span>
          </button>
          {#if isPatternPreviewOpen}
            <pre class="mt-2 max-h-40 overflow-y-auto whitespace-pre-wrap rounded-lg bg-primary-800/30 p-3 text-sm text-foreground/85 scrollbar-thin scrollbar-thumb-white/10 scrollbar-track-transparent hover:scrollbar-thumb-white/20">{$systemPrompt || 'System instructions will appear here when you select a pattern...'}</pre>
          {/if}
        </section>

        <section
          class="flex min-h-0 flex-1 flex-col overflow-hidden rounded-lg bg-background/5 p-2"
        >
          <div class="mb-2 flex shrink-0 items-center justify-between gap-3">
            <div>
              <h2 class="text-sm font-medium text-foreground">Attachments</h2>
            </div>
            {#if $youtubeAttachment}
              <div class="max-w-[12rem] shrink-0 truncate rounded-full border border-primary/20 bg-primary/5 px-2 py-1 text-[11px] text-muted-foreground/85">
                <span class="font-medium text-foreground/90">YouTube</span>
                <span class="ml-1">{$youtubeAttachment.label}</span>
              </div>
            {/if}
          </div>
          <div class="min-h-0 flex-1 overflow-hidden">
            <div class="h-full overflow-y-auto transcript-scroll">
              <Transcripts />
            </div>
          </div>
        </section>
      </div>
    </div>
  </aside>

  <!-- Resize Handle -->
  <button 
    class="resize-handle" 
    on:mousedown={startResize}
    on:keydown={handleKeyDown}
    type="button"
    aria-label="Resize chat panels"
  ></button>

  <!-- Right Column -->
  <div class="flex min-h-0 flex-col gap-2" style="width: {rightColumnWidth}%">
    <!-- Header with Obsidian Settings -->
    <div class="flex shrink-0 items-center justify-between px-2 py-1">
      <div class="flex items-center gap-2">
        {#if showObsidian}
          <div class="flex items-center gap-2">
            <div class="flex items-center gap-1">
              <Checkbox
                bind:checked={$obsidianSettings.saveToObsidian}
                id="save-to-obsidian"
                class="h-3 w-3"
              />
              <Label for="save-to-obsidian" class="text-xs text-white/70">Save to Obsidian</Label>
            </div>
            {#if $obsidianSettings.saveToObsidian}
              <Input
                id="note-name"
                bind:value={$obsidianSettings.noteName}
                placeholder="Note name..."
                class="h-6 text-xs w-48 bg-white/5 border-none focus:ring-1 ring-white/20"
              />
            {/if}
          </div>
        {/if}
      </div>
      <Button variant="ghost" size="sm" class="h-6 px-2 text-xs opacity-70 hover:opacity-100" on:click={openDrawer}>
        <Tooltip text="Take Notes" position="left">
          <span>Take Notes</span>
        </Tooltip>
      </Button>
    </div>

    <!-- Chat Area -->
    <div class="flex min-h-0 flex-1 flex-col gap-2">
      <!-- Chat History -->
      <div class="min-h-0 flex-1 overflow-hidden rounded-lg bg-background/5">
        <ChatMessages />
      </div>

      <!-- Message Input -->
      <div class="min-h-[16rem] shrink-0 overflow-hidden rounded-lg bg-background/5">
        <ChatInput />
      </div>
    </div>
  </div>
</div>

<NoteDrawer />

<style>
  /* Horizontal resize handle */
  .resize-handle {
    width: 6px;
    margin: 0 -3px;
    height: 100%;
    cursor: col-resize;
    position: relative;
    z-index: 10;
    transition: background-color 0.2s;
  }

  .resize-handle::after {
    content: "";
    position: absolute;
    top: 0;
    left: 50%;
    transform: translateX(-50%);
    height: 100%;
    width: 2px;
    background-color: rgba(255, 255, 255, 0.1);
    transition: background-color 0.2s, width 0.2s;
  }

  .resize-handle:hover::after,
  .resize-handle:focus::after {
    background-color: rgba(255, 255, 255, 0.3);
    width: 4px;
  }

  .resize-handle:focus {
    outline: none;
  }

  .resize-handle:focus-visible::after {
    background-color: rgba(255, 255, 255, 0.5);
    width: 4px;
  }

  @keyframes flash {
    0% { opacity: 1; }
    50% { opacity: 0.5; }
    100% { opacity: 1; }
  }
</style>
