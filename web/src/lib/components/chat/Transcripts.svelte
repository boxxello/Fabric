<script lang='ts'>
  import { getToastStore } from '@skeletonlabs/skeleton';
  import { Button } from "$lib/components/ui/button";
  import Input from '$lib/components/ui/input/Input.svelte';
  import { downloadTranscriptFile, getPlaylist, getTranscript, fetchTranscriptForVideo } from '$lib/services/transcriptService';
  import type { PlaylistVideo } from '$lib/services/transcriptService';
  import { languageStore } from '$lib/store/language-store';
  import { get } from 'svelte/store';
  import {
    clearYouTubeAttachment,
    downloadedYouTubeAttachmentBundle,
    downloadedYouTubeAttachments,
    getPlaylistTranscriptError,
    hasLoadedTranscript,
    setAllPlaylistVideosChecked,
    setPlaylistContext,
    setPlaylistVideoChecked,
    setPlaylistVideoError,
    setPlaylistVideoTranscript,
    setSingleTranscriptContext,
    togglePlaylistVideo,
    youtubeAttachment,
    youtubeState
  } from '$lib/store/youtube-store';

  let url = '';
  let loading = false;
  let error = '';

  let isPlaylist = false;
  let playlistLoading = false;
  let fetchingTranscripts = false;
  let fetchedCount = 0;
  let successfulFetchCount = 0;
  let failedFetchCount = 0;
  let fetchingVideoId: string | null = null;

  let searchQuery = '';
  let expandedTranscript: string | null = null;

  const toastStore = getToastStore();
  const isPlaylistInteractionLocked = () =>
    loading || playlistLoading || fetchingTranscripts || fetchingVideoId !== null;
  const isSourceChangeLocked = () =>
    isPlaylistInteractionLocked();

  function isValidYouTubeUrl(u: string) {
    return /^(https?:\/\/)?(www\.)?(youtube\.com|youtu\.be)\/.+$/.test(u);
  }

  function isPlaylistUrl(u: string) {
    return /[?&]list=([a-zA-Z0-9_-]+)/.test(u);
  }

  $: if (url && isValidYouTubeUrl(url)) {
    isPlaylist = isPlaylistUrl(url);
  } else {
    isPlaylist = false;
  }

  $: filteredVideos = searchQuery
    ? $youtubeState.playlistVideos.filter(v =>
        v.title.toLowerCase().includes(searchQuery.toLowerCase()) ||
        v.channel.toLowerCase().includes(searchQuery.toLowerCase())
      )
    : $youtubeState.playlistVideos;

  $: checkedVideos = $youtubeState.playlistVideos.filter(v => $youtubeState.playlistChecked[v.videoId]);
  $: checkedVideoCount = checkedVideos.length;
  $: selectedVideosNeedingTranscript = checkedVideos.filter(v => !hasLoadedTranscript(v.transcript));
  $: selectedLoadedTranscriptCount = checkedVideos.length - selectedVideosNeedingTranscript.length;
  $: hasCheckedVideos = checkedVideoCount > 0;
  $: allVideosChecked = $youtubeState.playlistVideos.length > 0 &&
    $youtubeState.playlistVideos.every(v => $youtubeState.playlistChecked[v.videoId]);

  function toggleAll() {
    if (isPlaylistInteractionLocked()) return;
    setAllPlaylistVideosChecked(!allVideosChecked);
  }

  function canTogglePlaylistSelection(eventTarget: EventTarget | null): boolean {
    return !isPlaylistInteractionLocked() &&
      !(eventTarget instanceof HTMLElement && eventTarget.closest('button,a,input,details,summary'));
  }

  function formatViewCount(n: number): string {
    if (!n) return '';
    if (n >= 1000000) return (n / 1000000).toFixed(1) + 'M views';
    if (n >= 1000) return (n / 1000).toFixed(1) + 'K views';
    return n.toLocaleString() + ' views';
  }

  function copyVideoTranscript(video: PlaylistVideo) {
    navigator.clipboard.writeText(video.transcript).then(() => {
      toastStore.trigger({ message: 'Transcript copied!', background: 'variant-filled-success' });
    });
  }

  function clearAttachment(resetUrl = true) {
    if (isSourceChangeLocked()) return;
    clearYouTubeAttachment();
    searchQuery = '';
    expandedTranscript = null;
    if (resetUrl) {
      url = '';
    }
  }

  async function fetchTranscript() {
    if (isSourceChangeLocked()) return;
    if (!isValidYouTubeUrl(url)) {
      error = 'Please enter a valid YouTube URL';
      toastStore.trigger({ message: error, background: 'variant-filled-error' });
      return;
    }
    loading = true;
    error = '';
    searchQuery = '';
    expandedTranscript = null;
    try {
      const data = await getTranscript(url);
      setSingleTranscriptContext(url, data);
    } catch (err) {
      error = err instanceof Error ? err.message : 'Failed to fetch transcript';
      toastStore.trigger({ message: error, background: 'variant-filled-error' });
    } finally {
      loading = false;
    }
  }

  async function fetchPlaylist() {
    if (isSourceChangeLocked()) return;
    if (!isValidYouTubeUrl(url)) {
      error = 'Please enter a valid YouTube URL';
      toastStore.trigger({ message: error, background: 'variant-filled-error' });
      return;
    }
    playlistLoading = true;
    error = '';
    searchQuery = '';
    expandedTranscript = null;
    try {
      const data = await getPlaylist(url);
      setPlaylistContext(url, data);
    } catch (err) {
      error = err instanceof Error ? err.message : 'Failed to fetch playlist';
      toastStore.trigger({ message: error, background: 'variant-filled-error' });
    } finally {
      playlistLoading = false;
    }
  }

  async function fetchSelectedTranscripts() {
    if (fetchingTranscripts || fetchingVideoId !== null) return;
    const selected = selectedVideosNeedingTranscript;
    if (selected.length === 0) {
      toastStore.trigger({
        message: `${selectedLoadedTranscriptCount} selected transcript${selectedLoadedTranscriptCount === 1 ? '' : 's'} already attached`,
        background: 'variant-filled-success'
      });
      return;
    }
    fetchingTranscripts = true;
    fetchedCount = 0;
    successfulFetchCount = 0;
    failedFetchCount = 0;
    const batchSize = 3;
    for (let i = 0; i < selected.length; i += batchSize) {
      const batch = selected.slice(i, i + batchSize);
      await Promise.allSettled(
        batch.map(async (v) => {
          try {
            const result = await fetchTranscriptForVideo(v.videoId, get(languageStore));
            setPlaylistVideoTranscript(v.videoId, result.transcript);
            successfulFetchCount++;
            fetchedCount++;
          } catch (err) {
            setPlaylistVideoError(v.videoId, err instanceof Error ? err.message : 'error');
            failedFetchCount++;
            fetchedCount++;
          }
        })
      );
    }
    fetchingTranscripts = false;
    const toastMessage = failedFetchCount === 0
      ? `${successfulFetchCount} transcript${successfulFetchCount === 1 ? '' : 's'} loaded`
      : `${successfulFetchCount} loaded, ${failedFetchCount} failed`;
    toastStore.trigger({
      message: toastMessage,
      background: failedFetchCount === 0 ? 'variant-filled-success' : 'variant-filled-warning'
    });
  }

  async function fetchSingleTranscript(video: PlaylistVideo) {
    fetchingVideoId = video.videoId;
    try {
      const result = await fetchTranscriptForVideo(video.videoId, get(languageStore));
      setPlaylistVideoTranscript(video.videoId, result.transcript);
    } catch (err) {
      setPlaylistVideoError(video.videoId, err instanceof Error ? err.message : 'error');
    } finally {
      fetchingVideoId = null;
    }
  }

  async function copyToClipboard() {
    try {
      await navigator.clipboard.writeText($youtubeState.transcript);
      toastStore.trigger({ message: 'Transcript copied!', background: 'variant-filled-success' });
    } catch {
      toastStore.trigger({ message: 'Failed to copy', background: 'variant-filled-error' });
    }
  }

  function copyAllTranscripts() {
    const loaded = $youtubeState.playlistVideos.filter(v => hasLoadedTranscript(v.transcript));
    if (loaded.length === 0) return;
    const text = loaded.map(v => `## ${v.title}\n\n${v.transcript}`).join('\n\n---\n\n');
    navigator.clipboard.writeText(text).then(() => {
      toastStore.trigger({ message: `${loaded.length} transcripts copied!`, background: 'variant-filled-success' });
    });
  }

  function hasLoadedTranscripts() {
    return $youtubeState.playlistVideos.some(v => hasLoadedTranscript(v.transcript));
  }

  function downloadAllTranscripts() {
    if (!$downloadedYouTubeAttachmentBundle) return;
    downloadTranscriptFile($downloadedYouTubeAttachmentBundle);
  }

  async function handleGet() {
    if (isSourceChangeLocked()) return;
    if (isPlaylist) {
      await fetchPlaylist();
    } else {
      await fetchTranscript();
    }
  }
</script>

<div class="flex h-full min-h-0 flex-col gap-2">
  <div class="shrink-0 space-y-1">
    <h3 class="text-sm font-semibold text-foreground">YouTube Source Material</h3>
    <p class="text-xs text-muted-foreground">
      Load a transcript or playlist, then use the selected transcripts with the current pattern.
    </p>
  </div>

  <!-- URL Input Bar -->
  <div class="flex shrink-0 gap-2">
    <Input
      bind:value={url}
      placeholder="Paste a YouTube video or playlist URL to attach..."
      class="flex-1 rounded-lg border bg-background px-3 py-1.5 text-sm focus:ring-2 focus:ring-primary/30 transition-shadow"
      disabled={isSourceChangeLocked()}
    />
    <Button
      variant="secondary"
      on:click={handleGet}
      disabled={isSourceChangeLocked() || !url}
      class="px-4 shrink-0"
    >
      {#if loading || playlistLoading}
        <div class="spinner"></div>
      {:else}
        {isPlaylist ? 'Load Playlist' : 'Load Transcript'}
      {/if}
    </Button>
  </div>

  <!-- Error -->
  {#if error}
    <div class="flex shrink-0 items-start gap-2 bg-destructive/10 text-destructive border border-destructive/20 rounded-lg p-3 text-xs">
      <svg class="h-4 w-4 shrink-0 mt-0.5" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" d="M12 9v3.75m-9.303 3.376c-.866 1.5.217 3.374 1.948 3.374h14.71c1.73 0 2.813-1.874 1.948-3.374L13.949 3.378c-.866-1.5-3.032-1.5-3.898 0L2.697 16.126ZM12 15.75h.007v.008H12v-.008Z"/></svg>
      <span class="flex-1">{error}</span>
    </div>
  {/if}

  {#if $youtubeAttachment}
    <div class="flex shrink-0 items-center justify-between gap-3 rounded-lg border border-primary/20 bg-primary/5 px-3 py-2 text-xs">
      <div class="min-w-0">
        <div class="font-medium text-foreground/85">Attached source material</div>
        <div class="truncate text-muted-foreground/80">
          {$youtubeAttachment.label}. Use selected transcripts with the current pattern.
        </div>
      </div>
      <Button
        variant="outline"
        size="sm"
        class="h-7 shrink-0 text-xs"
        on:click={() => clearAttachment(false)}
        disabled={isSourceChangeLocked()}
      >
        Clear Attachment
      </Button>
    </div>
  {/if}

  {#if $downloadedYouTubeAttachments.length > 0}
    <div class="shrink-0 rounded-lg border border-border/40 bg-background/35 p-2">
      <div class="mb-1.5 flex items-center justify-between gap-2">
        <h4 class="text-xs font-semibold text-foreground/85">
          Downloaded transcript{$downloadedYouTubeAttachments.length === 1 ? '' : 's'}
        </h4>
        <div class="flex shrink-0 items-center gap-1.5">
          <span class="rounded-full bg-muted/40 px-2 py-0.5 text-[10px] text-muted-foreground">
            {$downloadedYouTubeAttachments.length}
          </span>
          <button
            class="rounded-md px-2 py-0.5 text-[10px] text-muted-foreground transition-colors hover:bg-muted/50 hover:text-foreground"
            type="button"
            on:click={downloadAllTranscripts}
          >
            Download All
          </button>
        </div>
      </div>
      <div class="max-h-24 space-y-1 overflow-y-auto transcript-preview pr-1">
        {#each $downloadedYouTubeAttachments as attachment}
          <div class="flex items-center justify-between gap-2 rounded-md bg-muted/25 px-2 py-1.5 text-xs">
            <a
              class="min-w-0 flex-1 truncate text-foreground/80 hover:text-foreground"
              href={attachment.sourceUrl}
              target="_blank"
              rel="noreferrer"
              title={attachment.title}
            >
              {attachment.title}
            </a>
            <span class="shrink-0 text-[10px] text-muted-foreground">
              {attachment.charCount.toLocaleString()} chars
            </span>
            <button
              class="shrink-0 rounded-md px-1.5 py-0.5 text-[10px] text-muted-foreground transition-colors hover:bg-muted/50 hover:text-foreground"
              type="button"
              on:click={() => downloadTranscriptFile(attachment)}
            >
              Download
            </button>
            {#if $youtubeState.kind === 'playlist'}
              <span
                class="shrink-0 rounded-full px-1.5 py-0.5 text-[10px] {attachment.attached ? 'bg-primary/10 text-primary' : 'bg-muted/40 text-muted-foreground'}"
              >
                {attachment.attached ? 'attached' : 'loaded'}
              </span>
            {/if}
          </div>
        {/each}
      </div>
    </div>
  {/if}

<!-- Playlist View -->
{#if $youtubeState.kind === 'playlist' && $youtubeState.playlistVideos.length > 0}
  <div class="flex min-h-0 flex-1 flex-col gap-3">
    <!-- Toolbar -->
    <div class="flex items-center justify-between gap-2">
      <span class="text-xs text-muted-foreground font-medium tabular-nums">
        {$youtubeState.playlistVideoCount} video{$youtubeState.playlistVideoCount !== 1 ? 's' : ''}
      </span>
      <div class="flex items-center gap-1.5">
        <button
          class="text-xs px-2.5 py-1 rounded-md hover:bg-muted-foreground/10 transition-colors focus:outline-none focus:ring-1 focus:ring-primary/30"
          on:click={toggleAll}
          disabled={isPlaylistInteractionLocked()}
        >
          {allVideosChecked ? 'Deselect All' : 'Select All'}
        </button>
        <Button
          variant="secondary"
          size="sm"
          class="h-7 text-xs"
          on:click={fetchSelectedTranscripts}
          disabled={!hasCheckedVideos || isPlaylistInteractionLocked()}
        >
          {#if fetchingTranscripts}
            <span class="spinner mr-1.5"></span>
            {fetchedCount}/{selectedVideosNeedingTranscript.length}
          {:else}
            Attach Selected ({checkedVideoCount})
          {/if}
        </Button>
        {#if hasLoadedTranscripts()}
          <Button
            variant="outline"
            size="sm"
            class="h-7 text-xs"
            on:click={copyAllTranscripts}
            disabled={isPlaylistInteractionLocked()}
          >
            Copy All
          </Button>
        {/if}
      </div>
    </div>

    <!-- Search (only for large playlists) -->
    {#if $youtubeState.playlistVideos.length > 5}
      <div class="relative">
        <svg class="absolute left-2.5 top-1/2 -translate-y-1/2 h-3.5 w-3.5 text-muted-foreground/50" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" d="m21 21-5.197-5.197m0 0A7.5 7.5 0 1 0 5.196 5.196a7.5 7.5 0 0 0 10.607 10.607Z"/></svg>
        <input
          type="text"
          bind:value={searchQuery}
          placeholder="Filter videos by title or channel..."
          class="w-full rounded-lg border border-border/60 bg-background/50 pl-8 pr-3 py-1.5 text-xs focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary/40 transition-all placeholder:text-muted-foreground/50"
          disabled={isPlaylistInteractionLocked()}
        />
        {#if searchQuery}
          <button
            class="absolute right-2 top-1/2 -translate-y-1/2 text-muted-foreground/50 hover:text-muted-foreground transition-colors"
            on:click={() => searchQuery = ''}
            aria-label="Clear search"
            disabled={isPlaylistInteractionLocked()}
          >
            <svg class="h-3.5 w-3.5" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" d="M6 18 18 6M6 6l12 12"/></svg>
          </button>
        {/if}
      </div>
    {/if}

    <!-- Video Cards -->
    <div class="video-list min-h-0 flex-1 space-y-2 overflow-y-auto py-1">
      {#each filteredVideos as video}
        {@const isChecked = $youtubeState.playlistChecked[video.videoId]}
        {@const hasTranscript = hasLoadedTranscript(video.transcript)}
        {@const transcriptError = getPlaylistTranscriptError($youtubeState, video.videoId)}
        {@const hasError = !!transcriptError}

        <div
          class="group flex gap-3 p-3 rounded-xl border transition-all cursor-pointer
            {isChecked
              ? 'bg-primary/5 border-primary/30 shadow-sm'
              : 'bg-background/40 border-border/40 hover:bg-muted/20 hover:border-border shadow-none'}"
          role="button"
          tabindex="0"
          on:click={(e) => { if (canTogglePlaylistSelection(e.target)) togglePlaylistVideo(video.videoId); }}
          on:keydown={(e) => {
            if ((e.key === 'Enter' || e.key === ' ') && canTogglePlaylistSelection(e.target)) {
              e.preventDefault();
              togglePlaylistVideo(video.videoId);
            }
          }}
        >
          <!-- Thumbnail -->
          <div class="relative shrink-0 rounded-lg overflow-hidden">
            {#if video.thumbnailUrl}
              <img
                src={video.thumbnailUrl}
                alt={video.title}
                class="w-32 h-[76px] object-cover"
                loading="lazy"
              />
            {:else}
              <div class="w-32 h-[76px] bg-muted/30 flex items-center justify-center">
                <svg class="h-6 w-6 text-muted-foreground/30" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" d="m15.75 10.5 4.72-4.72a.75.75 0 0 1 1.28.53v11.38a.75.75 0 0 1-1.28.53l-4.72-4.72M4.5 18.75h9a2.25 2.25 0 0 0 2.25-2.25v-9a2.25 2.25 0 0 0-2.25-2.25h-9A2.25 2.25 0 0 0 2.25 7.5v9a2.25 2.25 0 0 0 2.25 2.25Z"/></svg>
              </div>
            {/if}
            {#if video.durationString}
              <span class="absolute bottom-1.5 right-1.5 bg-black/85 backdrop-blur-sm text-white text-[10px] px-1.5 py-0.5 rounded font-mono leading-none tracking-tight">
                {video.durationString}
              </span>
            {/if}
            {#if fetchingVideoId === video.videoId}
              <div class="absolute inset-0 bg-black/50 flex items-center justify-center">
                <div class="spinner-white h-5 w-5"></div>
              </div>
            {/if}
          </div>

          <!-- Info -->
          <div class="flex-1 min-w-0 flex flex-col justify-between gap-1">
            <div class="min-w-0">
              <div class="flex items-start justify-between gap-2">
                <p class="text-xs font-semibold leading-snug line-clamp-2 text-foreground/90" title={video.title}>
                  {video.title}
                </p>
                <input
                  type="checkbox"
                  checked={isChecked}
                  on:click|stopPropagation
                  on:change|stopPropagation={(event) => {
                    setPlaylistVideoChecked(video.videoId, (event.currentTarget as HTMLInputElement).checked);
                  }}
                  class="h-4 w-4 rounded accent-primary cursor-pointer shrink-0 opacity-60 group-hover:opacity-100 checked:opacity-100 transition-opacity mt-0.5"
                  disabled={isPlaylistInteractionLocked()}
                  aria-label="Select {video.title}"
                />
              </div>
              {#if video.channel}
                <p class="text-[11px] text-muted-foreground/70 mt-0.5 leading-tight">
                  {video.channel}{#if video.viewCount} <span class="text-muted-foreground/40">·</span> {formatViewCount(video.viewCount)}{/if}
                </p>
              {/if}
            </div>

            <!-- Actions -->
            <div class="flex items-center gap-1.5 flex-wrap">
              {#if hasError}
                <span class="text-[11px] px-2.5 py-1 rounded-md bg-destructive/10 text-destructive font-medium">Failed</span>
                <button
                  class="text-[11px] px-2.5 py-1 rounded-md hover:bg-muted-foreground/10 text-muted-foreground transition-colors focus:outline-none focus:ring-1 focus:ring-muted-foreground/20"
                  on:click|stopPropagation={() => fetchSingleTranscript(video)}
                  disabled={isPlaylistInteractionLocked()}
                >Retry</button>
              {:else if !hasTranscript}
                <button
                  class="text-[11px] px-2.5 py-1 rounded-md bg-primary/10 hover:bg-primary/20 text-primary font-medium transition-colors focus:outline-none focus:ring-1 focus:ring-primary/30"
                  on:click|stopPropagation={() => fetchSingleTranscript(video)}
                  disabled={isPlaylistInteractionLocked()}
                >
                  {#if fetchingVideoId === video.videoId}
                    <span class="spinner mr-1"></span>
                  {/if}
                  Fetch Transcript
                </button>
              {:else}
                <span class="text-[11px] px-2.5 py-1 rounded-md bg-emerald-500/10 text-emerald-600 font-medium inline-flex items-center gap-1">
                  <span class="w-1 h-1 rounded-full bg-emerald-500 inline-block"></span>
                  Loaded — {video.transcript.length.toLocaleString()} chars
                </span>
                <button
                  class="text-[11px] px-2.5 py-1 rounded-md hover:bg-muted-foreground/10 text-muted-foreground transition-colors focus:outline-none focus:ring-1 focus:ring-muted-foreground/20"
                  on:click|stopPropagation={() => copyVideoTranscript(video)}
                  disabled={isPlaylistInteractionLocked()}
                >Copy</button>
              {/if}

              {#if hasTranscript}
                <button
                  class="text-[11px] px-2.5 py-1 rounded-md hover:bg-muted-foreground/10 text-muted-foreground transition-colors focus:outline-none focus:ring-1 focus:ring-muted-foreground/20"
                  on:click|stopPropagation={() => expandedTranscript === video.videoId ? expandedTranscript = null : expandedTranscript = video.videoId}
                  disabled={isPlaylistInteractionLocked()}
                >
                  {expandedTranscript === video.videoId ? '▲ Hide' : '▶ Preview'}
                </button>
              {/if}
            </div>

            <!-- Transcript Preview -->
            {#if hasTranscript && expandedTranscript === video.videoId}
              <div class="mt-1 rounded-lg bg-muted/40 border border-border/20 p-3 max-h-44 overflow-y-auto transcript-preview">
                <pre class="text-[11px] leading-relaxed whitespace-pre-wrap text-foreground/75">{video.transcript}</pre>
              </div>
            {:else if hasError}
              <div class="mt-1 rounded-lg border border-destructive/20 bg-destructive/10 p-3">
                <p class="text-[11px] leading-relaxed text-destructive/90">{transcriptError}</p>
              </div>
            {/if}
          </div>
        </div>

      {/each}

      {#if searchQuery && filteredVideos.length === 0}
        <div class="flex flex-col items-center justify-center py-8 text-muted-foreground/50">
          <svg class="h-8 w-8 mb-2" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" d="m21 21-5.197-5.197m0 0A7.5 7.5 0 1 0 5.196 5.196a7.5 7.5 0 0 0 10.607 10.607Z"/></svg>
          <p class="text-xs">No videos match "{searchQuery}"</p>
          <button
            class="text-[11px] mt-1 underline hover:text-muted-foreground"
            on:click={() => searchQuery = ''}
            disabled={isPlaylistInteractionLocked()}
          >Clear search</button>
        </div>
      {/if}
    </div>

    <!-- Bottom toolbar -->
  </div>

  <!-- Playlist Loading Skeleton -->
{:else if playlistLoading}
  <div class="min-h-0 flex-1 space-y-2 overflow-y-auto py-1">
    {#each Array(4) as _}
      <div class="flex gap-3 p-3 rounded-xl border border-border/20 animate-pulse">
        <div class="w-32 h-[76px] rounded-lg bg-muted/30"></div>
        <div class="flex-1 space-y-2 py-0.5">
          <div class="h-3.5 bg-muted/30 rounded w-3/4"></div>
          <div class="h-3 bg-muted/20 rounded w-1/3"></div>
          <div class="h-6 bg-muted/20 rounded w-24 mt-2"></div>
        </div>
      </div>
    {/each}
  </div>
{/if}

<!-- Single Video Transcript -->
{#if $youtubeState.transcript}
  <div class="flex min-h-0 flex-1 flex-col gap-3 rounded-xl border bg-muted/20 p-4">
    <div class="flex items-center justify-between gap-2">
      <h3 class="text-sm font-semibold truncate" title={$youtubeState.title}>{$youtubeState.title || 'Transcript'}</h3>
      <Button variant="outline" size="sm" class="h-7 text-xs shrink-0" on:click={copyToClipboard}>Copy</Button>
    </div>
    <div class="transcript-preview min-h-0 flex-1 overflow-y-auto rounded-lg border bg-background p-3">
      <pre class="text-xs leading-relaxed whitespace-pre-wrap text-foreground/75">{$youtubeState.transcript}</pre>
    </div>
  </div>

  <!-- Single Video Loading -->
{:else if loading}
  <div class="flex min-h-0 flex-1 items-center justify-center gap-2 py-8">
    <div class="spinner-lg"></div>
    <span class="text-xs text-muted-foreground">Fetching transcript...</span>
  </div>
{/if}
</div>

<style>
  .spinner {
    width: 1rem;
    height: 1rem;
    border: 2px solid currentColor;
    border-right-color: transparent;
    border-radius: 50%;
    animation: spin 0.75s linear infinite;
    display: inline-block;
    vertical-align: middle;
  }

  .spinner-lg {
    width: 1.5rem;
    height: 1.5rem;
    border: 2.5px solid var(--color-primary, #818cf8);
    border-right-color: transparent;
    border-radius: 50%;
    animation: spin 0.75s linear infinite;
  }

  .spinner-white {
    border: 2.5px solid rgba(255,255,255,0.4);
    border-right-color: rgba(255,255,255,0.9);
    border-radius: 50%;
    animation: spin 0.75s linear infinite;
  }

  @keyframes spin {
    from { transform: rotate(0deg); }
    to { transform: rotate(360deg); }
  }

  /* Scrollbar for video list + transcript previews + outer scroll wrapper */
  .video-list,
  .transcript-preview,
  :global(.transcript-scroll) {
    scrollbar-width: thin;
    scrollbar-color: hsl(var(--muted-foreground) / 0.12) transparent;
  }

  .video-list::-webkit-scrollbar,
  .transcript-preview::-webkit-scrollbar,
  :global(.transcript-scroll)::-webkit-scrollbar {
    width: 5px;
    height: 5px;
  }

  .video-list::-webkit-scrollbar-track,
  .transcript-preview::-webkit-scrollbar-track,
  :global(.transcript-scroll)::-webkit-scrollbar-track {
    background: transparent;
    margin: 2px 0;
  }

  .video-list::-webkit-scrollbar-thumb,
  .transcript-preview::-webkit-scrollbar-thumb,
  :global(.transcript-scroll)::-webkit-scrollbar-thumb {
    background: hsl(var(--muted-foreground) / 0.12);
    border-radius: 99px;
  }

  .video-list::-webkit-scrollbar-thumb:hover,
  .transcript-preview::-webkit-scrollbar-thumb:hover,
  :global(.transcript-scroll)::-webkit-scrollbar-thumb:hover {
    background: hsl(var(--muted-foreground) / 0.25);
  }
</style>
