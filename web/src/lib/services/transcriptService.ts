import { languageStore } from '$lib/store/language-store';
import { get } from 'svelte/store';

export interface TranscriptResponse {
	transcript: string;
	title: string;
}

export interface PlaylistVideo {
	videoId: string;
	title: string;
	transcript: string;
	duration: number;
	durationString: string;
	channel: string;
	thumbnailUrl: string;
	viewCount: number;
}

export interface PlaylistResponse {
	playlistId: string;
	videoCount: number;
	videos: PlaylistVideo[];
}

export interface TranscriptDownloadFile {
	filename: string;
	content: string;
	type?: string;
}

export function downloadTranscriptFile(file: TranscriptDownloadFile): void {
	const blob = new Blob([file.content], { type: file.type || 'text/markdown;charset=utf-8' });
	const url = URL.createObjectURL(blob);
	const link = document.createElement('a');
	link.href = url;
	link.download = file.filename;
	document.body.appendChild(link);
	link.click();
	link.remove();
	URL.revokeObjectURL(url);
}

function decodeHtmlEntities(text: string): string {
	const textarea = document.createElement('textarea');
	textarea.innerHTML = text;
	return textarea.value;
}

export async function getTranscript(url: string): Promise<TranscriptResponse> {
  try {
    const originalLanguage = get(languageStore);

    const response = await fetch('/youtube/transcript', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({
        url,
        language: originalLanguage // Pass original language to server
      })
    });

    if (!response.ok) {
      const errorData = await response.json();
      throw new Error(errorData.error || `HTTP error! status: ${response.status}`);
    }

    const data = await response.json();
    if (data.error) {
      throw new Error(data.error);
    }

    // Decode HTML entities in transcript
    data.transcript = decodeHtmlEntities(data.transcript);

    // Ensure language is preserved
    if (get(languageStore) !== originalLanguage) {
      languageStore.set(originalLanguage);
    }

    return data;
  } catch (error) {
    throw error instanceof Error ? error : new Error('Failed to fetch transcript');
  }
}

export async function getPlaylist(url: string, language?: string): Promise<PlaylistResponse> {
  const response = await fetch('/youtube/playlist', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ url, language: language || 'en' })
  });

  if (!response.ok) {
    const err = await response.json().catch(() => ({ error: `HTTP ${response.status}` }));
    throw new Error(err.error || `Failed to fetch playlist`);
  }

  const data = await response.json();
  if (data.error) throw new Error(data.error);
  return data;
}

export async function fetchTranscriptForVideo(videoId: string, language?: string): Promise<TranscriptResponse> {
  const videoUrl = `https://www.youtube.com/watch?v=${videoId}`;
  const response = await fetch('/youtube/transcript', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ url: videoUrl, language: language || 'en' })
  });

  if (!response.ok) {
    const err = await response.json().catch(() => ({ error: `HTTP ${response.status}` }));
    throw new Error(err.error || `Failed to fetch transcript`);
  }

  const data = await response.json();
  if (data.error) throw new Error(data.error);
  data.transcript = decodeHtmlEntities(data.transcript);
  return data;
}
