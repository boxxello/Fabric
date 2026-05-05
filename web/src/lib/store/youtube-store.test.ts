import { beforeEach, describe, expect, it } from 'vitest';
import { get } from 'svelte/store';

import type { PlaylistResponse } from '$lib/services/transcriptService';
import {
  buildYouTubeAttachment,
  clearYouTubeAttachment,
  downloadedYouTubeAttachmentBundle,
  downloadedYouTubeAttachments,
  setPlaylistContext,
  setPlaylistVideoChecked,
  setPlaylistVideoTranscript,
  setSingleTranscriptContext,
  togglePlaylistVideo,
  youtubeAttachment,
  youtubeState
} from './youtube-store';

describe('youtube attachment store', () => {
  beforeEach(() => {
    clearYouTubeAttachment();
  });

  it('builds a single-video attachment payload', () => {
    setSingleTranscriptContext('https://www.youtube.com/watch?v=abc123xyz', {
      title: 'Single video',
      transcript: 'Transcript body'
    });

    expect(get(youtubeAttachment)).toEqual({
      kind: 'single',
      count: 1,
      label: '1 YouTube transcript attached',
      text: '[YouTube Transcript: Single video]\n\nTranscript body',
      sourceUrl: 'https://www.youtube.com/watch?v=abc123xyz'
    });
  });

  it('exposes a downloadable single-video transcript file', () => {
    setSingleTranscriptContext('https://www.youtube.com/watch?v=abc123xyz', {
      title: 'Single video',
      transcript: 'Transcript body'
    });

    expect(get(downloadedYouTubeAttachments)).toEqual([
      {
        id: 'abc123xyz',
        title: 'Single video',
        sourceUrl: 'https://www.youtube.com/watch?v=abc123xyz',
        charCount: 15,
        attached: true,
        filename: 'single-video.md',
        content:
          '# YouTube Transcript: Single video\n\n' +
          'Source: https://www.youtube.com/watch?v=abc123xyz\n\n' +
          'Transcript body'
      }
    ]);
  });

  it('builds a playlist attachment payload with only selected loaded videos', () => {
    const playlist: PlaylistResponse = {
      playlistId: 'playlist-1',
      videoCount: 3,
      videos: [
        {
          videoId: 'video-1',
          title: 'First video',
          transcript: '',
          duration: 61,
          durationString: '1:01',
          channel: 'Channel One',
          thumbnailUrl: '',
          viewCount: 100
        },
        {
          videoId: 'video-2',
          title: 'Second video',
          transcript: '',
          duration: 122,
          durationString: '2:02',
          channel: 'Channel Two',
          thumbnailUrl: '',
          viewCount: 200
        },
        {
          videoId: 'video-3',
          title: 'Third video',
          transcript: '',
          duration: 183,
          durationString: '3:03',
          channel: 'Channel Three',
          thumbnailUrl: '',
          viewCount: 300
        }
      ]
    };

    setPlaylistContext('https://www.youtube.com/playlist?list=playlist-1', playlist);
    togglePlaylistVideo('video-1');
    togglePlaylistVideo('video-2');
    togglePlaylistVideo('video-3');
    setPlaylistVideoTranscript('video-1', 'Transcript one');
    setPlaylistVideoTranscript('video-3', 'Transcript three');

    expect(get(youtubeAttachment)).toEqual({
      kind: 'playlist',
      count: 2,
      label: '2 playlist transcripts attached',
      text:
        '[YouTube Playlist Transcripts]\n' +
        'Selected transcripts: 2/3\n\n' +
        '## 1. First video\n' +
        '_Channel One | 1:01_\n\n' +
        'Transcript one\n\n---\n\n' +
        '## 2. Third video\n' +
        '_Channel Three | 3:03_\n\n' +
        'Transcript three',
      sourceUrl: 'https://www.youtube.com/playlist?list=playlist-1'
    });
  });

  it('exposes downloaded playlist transcripts and a markdown bundle', () => {
    const playlist: PlaylistResponse = {
      playlistId: 'playlist-1',
      videoCount: 2,
      videos: [
        {
          videoId: 'video-1',
          title: 'First video',
          transcript: '',
          duration: 61,
          durationString: '1:01',
          channel: 'Channel One',
          thumbnailUrl: '',
          viewCount: 100
        },
        {
          videoId: 'video-2',
          title: 'Second video',
          transcript: '',
          duration: 122,
          durationString: '2:02',
          channel: 'Channel Two',
          thumbnailUrl: '',
          viewCount: 200
        }
      ]
    };

    setPlaylistContext('https://www.youtube.com/playlist?list=playlist-1', playlist);
    setPlaylistVideoChecked('video-2', true);
    setPlaylistVideoTranscript('video-1', 'Transcript one');
    setPlaylistVideoTranscript('video-2', 'Transcript two');

    expect(get(downloadedYouTubeAttachments)).toEqual([
      {
        id: 'video-1',
        title: 'First video',
        sourceUrl: 'https://www.youtube.com/watch?v=video-1',
        charCount: 14,
        attached: false,
        filename: 'first-video.md',
        content:
          '# First video\n\n' +
          'Source: https://www.youtube.com/watch?v=video-1\n' +
          'Channel: Channel One\n' +
          'Duration: 1:01\n\n' +
          'Transcript one'
      },
      {
        id: 'video-2',
        title: 'Second video',
        sourceUrl: 'https://www.youtube.com/watch?v=video-2',
        charCount: 14,
        attached: true,
        filename: 'second-video.md',
        content:
          '# Second video\n\n' +
          'Source: https://www.youtube.com/watch?v=video-2\n' +
          'Channel: Channel Two\n' +
          'Duration: 2:02\n\n' +
          'Transcript two'
      }
    ]);

    expect(get(downloadedYouTubeAttachmentBundle)).toEqual({
      filename: 'youtube-transcripts.md',
      content:
        '# First video\n\n' +
        'Source: https://www.youtube.com/watch?v=video-1\n' +
        'Channel: Channel One\n' +
        'Duration: 1:01\n\n' +
        'Transcript one\n\n---\n\n' +
        '# Second video\n\n' +
        'Source: https://www.youtube.com/watch?v=video-2\n' +
        'Channel: Channel Two\n' +
        'Duration: 2:02\n\n' +
        'Transcript two'
    });
  });

  it('suppresses an attachment payload for excluded inline video ids', () => {
    setSingleTranscriptContext('https://www.youtube.com/watch?v=abc123xyz', {
      title: 'Inline duplicate',
      transcript: 'Transcript body'
    });

    expect(buildYouTubeAttachment(get(youtubeState), new Set(['abc123xyz']))).toBeNull();
  });

  it('clears the attachment state back to idle', () => {
    setSingleTranscriptContext('https://www.youtube.com/watch?v=abc123xyz', {
      title: 'Reset check',
      transcript: 'Transcript body'
    });

    clearYouTubeAttachment();

    expect(get(youtubeState)).toEqual({
      url: '',
      kind: 'idle',
      title: '',
      transcript: '',
      playlistId: '',
      playlistVideoCount: 0,
      playlistVideos: [],
      playlistChecked: {},
      playlistTranscriptErrors: {}
    });
  });

  it('filters excluded selected playlist videos out of the attachment payload', () => {
    const playlist: PlaylistResponse = {
      playlistId: 'playlist-1',
      videoCount: 3,
      videos: [
        {
          videoId: 'video-1',
          title: 'First video',
          transcript: '',
          duration: 61,
          durationString: '1:01',
          channel: 'Channel One',
          thumbnailUrl: '',
          viewCount: 100
        },
        {
          videoId: 'video-2',
          title: 'Second video',
          transcript: '',
          duration: 122,
          durationString: '2:02',
          channel: 'Channel Two',
          thumbnailUrl: '',
          viewCount: 200
        },
        {
          videoId: 'video-3',
          title: 'Third video',
          transcript: '',
          duration: 183,
          durationString: '3:03',
          channel: 'Channel Three',
          thumbnailUrl: '',
          viewCount: 300
        }
      ]
    };

    setPlaylistContext('https://www.youtube.com/playlist?list=playlist-1', playlist);
    togglePlaylistVideo('video-1');
    togglePlaylistVideo('video-2');
    togglePlaylistVideo('video-3');
    setPlaylistVideoTranscript('video-1', 'Transcript one');
    setPlaylistVideoTranscript('video-2', 'Transcript two');
    setPlaylistVideoTranscript('video-3', 'Transcript three');

    expect(buildYouTubeAttachment(get(youtubeState), new Set(['video-2', 'video-3']))).toEqual({
      kind: 'playlist',
      count: 1,
      label: '1 playlist transcript attached',
      text:
        '[YouTube Playlist Transcripts]\n' +
        'Selected transcripts: 1/3\n\n' +
        '## 1. First video\n' +
        '_Channel One | 1:01_\n\n' +
        'Transcript one',
      sourceUrl: 'https://www.youtube.com/playlist?list=playlist-1'
    });
  });
});
