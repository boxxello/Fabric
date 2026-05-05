import { derived, writable } from 'svelte/store';
import type {
  PlaylistResponse,
  PlaylistVideo,
  TranscriptResponse
} from '$lib/services/transcriptService';

export type YouTubeContextKind = 'idle' | 'single' | 'playlist';

export interface YouTubeAttachment {
  kind: 'single' | 'playlist';
  count: number;
  label: string;
  text: string;
  sourceUrl: string;
}

export interface DownloadedYouTubeAttachment {
  id: string;
  title: string;
  sourceUrl: string;
  charCount: number;
  attached: boolean;
  filename: string;
  content: string;
}

export interface YouTubeState {
  url: string;
  kind: YouTubeContextKind;
  title: string;
  transcript: string;
  playlistId: string;
  playlistVideoCount: number;
  playlistVideos: PlaylistVideo[];
  playlistChecked: Record<string, boolean>;
  playlistTranscriptErrors: Record<string, string>;
}

const initialState: YouTubeState = {
  url: '',
  kind: 'idle',
  title: '',
  transcript: '',
  playlistId: '',
  playlistVideoCount: 0,
  playlistVideos: [],
  playlistChecked: {},
  playlistTranscriptErrors: {}
};

export function hasLoadedTranscript(transcript: string): boolean {
  return transcript.trim().length > 0;
}

export function getPlaylistTranscriptError(state: YouTubeState, videoId: string): string | null {
  return state.playlistTranscriptErrors[videoId] || null;
}

export function parseYouTubeVideoId(value: string): string | null {
  const rawValue = value.trim();
  if (!rawValue) {
    return null;
  }

  const candidate = rawValue.startsWith('http://') || rawValue.startsWith('https://')
    ? rawValue
    : `https://${rawValue}`;

  try {
    const url = new URL(candidate);
    const host = url.hostname.replace(/^www\./, '');

    if (host === 'youtu.be') {
      return url.pathname.slice(1) || null;
    }

    if (host === 'youtube.com' || host === 'm.youtube.com') {
      if (url.pathname === '/watch') {
        return url.searchParams.get('v');
      }

      const pathSegments = url.pathname.split('/').filter(Boolean);
      if (pathSegments.length >= 2 && ['embed', 'shorts', 'live'].includes(pathSegments[0])) {
        return pathSegments[1];
      }
    }
  } catch {
    // Fall through to regex parsing for malformed-but-recognizable input.
  }

  const fallbackMatch = rawValue.match(
    /(?:youtube\.com\/watch\?v=|youtu\.be\/|youtube\.com\/embed\/|youtube\.com\/shorts\/|youtube\.com\/live\/)([\w-]{6,})/i
  );
  return fallbackMatch?.[1] ?? null;
}

function buildPlaylistChecked(videos: PlaylistVideo[]): Record<string, boolean> {
  return Object.fromEntries(videos.map((video) => [video.videoId, false]));
}

function slugifyFilename(value: string): string {
  const slug = value
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-+|-+$/g, '')
    .slice(0, 80);

  return slug || 'youtube-transcript';
}

function formatSingleTranscriptContent(state: YouTubeState): string {
  const heading = state.title
    ? `# YouTube Transcript: ${state.title}`
    : '# YouTube Transcript';

  return `${heading}\n\nSource: ${state.url}\n\n${state.transcript}`;
}

function formatPlaylistTranscriptContent(video: PlaylistVideo): string {
  const metadata = [
    `Source: https://www.youtube.com/watch?v=${video.videoId}`,
    video.channel ? `Channel: ${video.channel}` : '',
    video.durationString ? `Duration: ${video.durationString}` : ''
  ].filter(Boolean).join('\n');

  return `# ${video.title}\n\n${metadata}\n\n${video.transcript}`;
}

function buildSingleAttachment(
  state: YouTubeState,
  excludedVideoIds: ReadonlySet<string> = new Set()
): YouTubeAttachment | null {
  if (!hasLoadedTranscript(state.transcript)) {
    return null;
  }

  const videoId = parseYouTubeVideoId(state.url);
  if (videoId && excludedVideoIds.has(videoId)) {
    return null;
  }

  const heading = state.title
    ? `[YouTube Transcript: ${state.title}]`
    : '[YouTube Transcript]';

  return {
    kind: 'single',
    count: 1,
    label: '1 YouTube transcript attached',
    text: `${heading}\n\n${state.transcript}`,
    sourceUrl: state.url
  };
}

function buildPlaylistAttachment(
  state: YouTubeState,
  excludedVideoIds: ReadonlySet<string> = new Set()
): YouTubeAttachment | null {
  const selectedVideos = state.playlistVideos.filter((video) => {
    return (
      state.playlistChecked[video.videoId] &&
      hasLoadedTranscript(video.transcript) &&
      !excludedVideoIds.has(video.videoId)
    );
  });

  if (selectedVideos.length === 0) {
    return null;
  }

  const blocks = selectedVideos
    .map((video, index) => {
      const metadata = [video.channel, video.durationString].filter(Boolean).join(' | ');
      const titleLine = `## ${index + 1}. ${video.title}`;
      const metadataLine = metadata ? `_${metadata}_\n\n` : '';
      return `${titleLine}\n${metadataLine}${video.transcript}`;
    })
    .join('\n\n---\n\n');

  return {
    kind: 'playlist',
    count: selectedVideos.length,
    label: `${selectedVideos.length} playlist transcript${selectedVideos.length === 1 ? '' : 's'} attached`,
    text:
      `[YouTube Playlist Transcripts]\n` +
      `Selected transcripts: ${selectedVideos.length}/${state.playlistVideoCount}\n\n` +
      `${blocks}`,
    sourceUrl: state.url
  };
}

export function buildYouTubeAttachment(
  state: YouTubeState,
  excludedVideoIds: ReadonlySet<string> = new Set()
): YouTubeAttachment | null {
  if (state.kind === 'single') {
    return buildSingleAttachment(state, excludedVideoIds);
  }

  if (state.kind === 'playlist') {
    return buildPlaylistAttachment(state, excludedVideoIds);
  }

  return null;
}

export const youtubeState = writable<YouTubeState>(initialState);

export const youtubeAttachment = derived(youtubeState, ($youtubeState) =>
  buildYouTubeAttachment($youtubeState)
);

export const attachedTranscriptCount = derived(youtubeAttachment, ($youtubeAttachment) => {
  return $youtubeAttachment?.count ?? 0;
});

export const downloadedYouTubeAttachments = derived(youtubeState, ($youtubeState) => {
  if ($youtubeState.kind === 'single' && hasLoadedTranscript($youtubeState.transcript)) {
    const videoId = parseYouTubeVideoId($youtubeState.url) ?? $youtubeState.url;
    return [
      {
        id: videoId,
        title: $youtubeState.title || 'YouTube transcript',
        sourceUrl: $youtubeState.url,
        charCount: $youtubeState.transcript.length,
        attached: true,
        filename: `${slugifyFilename($youtubeState.title || videoId)}.md`,
        content: formatSingleTranscriptContent($youtubeState)
      }
    ];
  }

  if ($youtubeState.kind === 'playlist') {
    return $youtubeState.playlistVideos
      .filter((video) => hasLoadedTranscript(video.transcript))
      .map((video) => ({
        id: video.videoId,
        title: video.title,
        sourceUrl: `https://www.youtube.com/watch?v=${video.videoId}`,
        charCount: video.transcript.length,
        attached: !!$youtubeState.playlistChecked[video.videoId],
        filename: `${slugifyFilename(video.title || video.videoId)}.md`,
        content: formatPlaylistTranscriptContent(video)
      }));
  }

  return [];
});

export const downloadedYouTubeAttachmentBundle = derived(
  downloadedYouTubeAttachments,
  ($downloadedYouTubeAttachments) => {
    if ($downloadedYouTubeAttachments.length === 0) {
      return null;
    }

    return {
      filename: 'youtube-transcripts.md',
      content: $downloadedYouTubeAttachments
        .map((attachment) => attachment.content)
        .join('\n\n---\n\n')
    };
  }
);

export function clearYouTubeAttachment() {
  youtubeState.set(initialState);
}

export function setSingleTranscriptContext(url: string, data: TranscriptResponse) {
  youtubeState.set({
    url,
    kind: 'single',
    title: data.title,
    transcript: data.transcript,
    playlistId: '',
    playlistVideoCount: 0,
    playlistVideos: [],
    playlistChecked: {},
    playlistTranscriptErrors: {}
  });
}

export function setPlaylistContext(url: string, data: PlaylistResponse) {
  youtubeState.set({
    url,
    kind: 'playlist',
    title: '',
    transcript: '',
    playlistId: data.playlistId,
    playlistVideoCount: data.videoCount,
    playlistVideos: data.videos,
    playlistChecked: buildPlaylistChecked(data.videos),
    playlistTranscriptErrors: {}
  });
}

export function togglePlaylistVideo(videoId: string) {
  youtubeState.update((state) => ({
    ...state,
    playlistChecked: {
      ...state.playlistChecked,
      [videoId]: !state.playlistChecked[videoId]
    }
  }));
}

export function setPlaylistVideoChecked(videoId: string, checked: boolean) {
  youtubeState.update((state) => ({
    ...state,
    playlistChecked: {
      ...state.playlistChecked,
      [videoId]: checked
    }
  }));
}

export function setAllPlaylistVideosChecked(checked: boolean) {
  youtubeState.update((state) => ({
    ...state,
    playlistChecked: Object.fromEntries(
      state.playlistVideos.map((video) => [video.videoId, checked])
    )
  }));
}

export function setPlaylistVideoTranscript(videoId: string, transcript: string) {
  youtubeState.update((state) => ({
    ...state,
    playlistTranscriptErrors: {
      ...state.playlistTranscriptErrors,
      [videoId]: ''
    },
    playlistVideos: state.playlistVideos.map((video) =>
      video.videoId === videoId ? { ...video, transcript } : video
    )
  }));
}

export function setPlaylistVideoError(videoId: string, error: string) {
  youtubeState.update((state) => ({
    ...state,
    playlistTranscriptErrors: {
      ...state.playlistTranscriptErrors,
      [videoId]: error
    },
    playlistVideos: state.playlistVideos.map((video) =>
      video.videoId === videoId ? { ...video, transcript: '' } : video
    )
  }));
}
