package youtube

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// mockExecutor implements CommandExecutor for testing.
type mockExecutor struct {
	lookPathFunc  func(file string) (string, error)
	execFunc      func(name string, args ...string) (stdout []byte, stderr []byte, err error)
}

func (m *mockExecutor) LookPath(file string) (string, error) {
	if m.lookPathFunc != nil {
		return m.lookPathFunc(file)
	}
	return file, nil
}

func (m *mockExecutor) Exec(name string, args ...string) ([]byte, []byte, error) {
	if m.execFunc != nil {
		return m.execFunc(name, args...)
	}
	return nil, nil, nil
}

func TestFetchPlaylistVideos_Mocked(t *testing.T) {
	yt := NewYouTube()
	yt.normalizeRegex = nil

	t.Run("yt-dlp not found", func(t *testing.T) {
		yt.Executor = &mockExecutor{
			lookPathFunc: func(file string) (string, error) {
				return "", fmt.Errorf("not found")
			},
		}
		_, err := yt.FetchPlaylistVideos("PL123")
		if err == nil || !strings.Contains(err.Error(), "yt-dlp") {
			t.Errorf("expected yt-dlp not found error, got: %v", err)
		}
	})

	t.Run("successful playlist parse", func(t *testing.T) {
		entries := []struct {
			ID             string `json:"id"`
			Title          string `json:"title"`
			Duration       int    `json:"duration"`
			DurationString string `json:"duration_string"`
			Channel        string `json:"channel"`
			ViewCount      int64  `json:"view_count"`
			Thumbnails     []struct {
				URL    string `json:"url"`
				Height int    `json:"height"`
			} `json:"thumbnails"`
		}{
			{
				ID:             "vid1",
				Title:          "Test Video 1",
				Duration:       300,
				DurationString: "5:00",
				Channel:        "TestChannel",
				ViewCount:      1000,
				Thumbnails: []struct {
					URL    string `json:"url"`
					Height int    `json:"height"`
				}{
					{URL: "https://i.ytimg.com/vi/vid1/default.jpg", Height: 90},
					{URL: "https://i.ytimg.com/vi/vid1/mqdefault.jpg", Height: 180},
				},
			},
			{
				ID:             "vid2",
				Title:          "Test Video 2",
				Duration:       180,
				DurationString: "3:00",
				Channel:        "TestChannel",
				ViewCount:      500,
				Thumbnails:     nil,
			},
		}

		var jsonLines []string
		for _, e := range entries {
			b, _ := json.Marshal(e)
			jsonLines = append(jsonLines, string(b))
		}
		output := strings.Join(jsonLines, "\n")

		yt.Executor = &mockExecutor{
			lookPathFunc: func(file string) (string, error) {
				return "/usr/bin/yt-dlp", nil
			},
			execFunc: func(name string, args ...string) ([]byte, []byte, error) {
				return []byte(output), nil, nil
			},
		}

		videos, err := yt.FetchPlaylistVideos("PL123")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(videos) != 2 {
			t.Fatalf("expected 2 videos, got %d", len(videos))
		}
		if videos[0].Id != "vid1" {
			t.Errorf("expected vid1, got %s", videos[0].Id)
		}
		if videos[0].Title != "Test Video 1" {
			t.Errorf("expected 'Test Video 1', got %s", videos[0].Title)
		}
		if videos[0].Duration != 300 {
			t.Errorf("expected duration 300, got %d", videos[0].Duration)
		}
		if videos[0].DurationString != "5:00" {
			t.Errorf("expected durationString '5:00', got %s", videos[0].DurationString)
		}
		if videos[0].Channel != "TestChannel" {
			t.Errorf("expected channel 'TestChannel', got %s", videos[0].Channel)
		}
		if videos[0].ViewCount != 1000 {
			t.Errorf("expected viewCount 1000, got %d", videos[0].ViewCount)
		}
		if videos[0].ThumbnailUrl != "https://i.ytimg.com/vi/vid1/mqdefault.jpg" {
			t.Errorf("expected mqdefault thumbnail, got %s", videos[0].ThumbnailUrl)
		}
		// TitleNormalized should be set
		if videos[0].TitleNormalized == "" {
			t.Error("expected TitleNormalized to be set")
		}
		// Second video has no thumbnails
		if videos[1].ThumbnailUrl != "" {
			t.Errorf("expected empty thumbnail, got %s", videos[1].ThumbnailUrl)
		}
	})

	t.Run("fallback to uploader for channel", func(t *testing.T) {
		entry := struct {
			ID             string `json:"id"`
			Title          string `json:"title"`
			Duration       int    `json:"duration"`
			DurationString string `json:"duration_string"`
			Channel        string `json:"channel"`
			Uploader       string `json:"uploader"`
			ViewCount      int64  `json:"view_count"`
			Thumbnails     []struct {
				URL    string `json:"url"`
				Height int    `json:"height"`
			} `json:"thumbnails"`
		}{
			ID: "vid3", Title: "No Channel", Duration: 60,
			Channel: "", Uploader: "SomeUploader", ViewCount: 100,
		}
		b, _ := json.Marshal(entry)

		yt.Executor = &mockExecutor{
			lookPathFunc: func(file string) (string, error) { return "/usr/bin/yt-dlp", nil },
			execFunc: func(name string, args ...string) ([]byte, []byte, error) {
				return b, nil, nil
			},
		}

		videos, err := yt.FetchPlaylistVideos("PL123")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(videos) != 1 || videos[0].Channel != "SomeUploader" {
			t.Errorf("expected channel='SomeUploader', got %q", videos[0].Channel)
		}
	})

	t.Run("duration string fallback from seconds", func(t *testing.T) {
		entry := struct {
			ID             string `json:"id"`
			Title          string `json:"title"`
			Duration       int    `json:"duration"`
			DurationString string `json:"duration_string"`
			Channel        string `json:"channel"`
			ViewCount      int64  `json:"view_count"`
			Thumbnails     []struct {
				URL    string `json:"url"`
				Height int    `json:"height"`
			} `json:"thumbnails"`
		}{
			ID: "vid4", Title: "Dur Test", Duration: 125,
			DurationString: "", Channel: "Ch", ViewCount: 1,
		}
		b, _ := json.Marshal(entry)

		yt.Executor = &mockExecutor{
			lookPathFunc: func(file string) (string, error) { return "/usr/bin/yt-dlp", nil },
			execFunc: func(name string, args ...string) ([]byte, []byte, error) {
				return b, nil, nil
			},
		}

		videos, err := yt.FetchPlaylistVideos("PL123")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(videos) != 1 || videos[0].DurationString != "2:05" {
			t.Errorf("expected durationString='2:05', got %q", videos[0].DurationString)
		}
	})

	t.Run("exec error", func(t *testing.T) {
		yt.Executor = &mockExecutor{
			lookPathFunc: func(file string) (string, error) { return "/usr/bin/yt-dlp", nil },
			execFunc: func(name string, args ...string) ([]byte, []byte, error) {
				return nil, []byte("rate limit exceeded"), errors.New("exit 1")
			},
		}

		_, err := yt.FetchPlaylistVideos("PL123")
		if err == nil {
			t.Fatal("expected error")
		}
	})
}

func TestSaveVideosToCSV(t *testing.T) {
	yt := NewYouTube()
	tmpFile := filepath.Join(t.TempDir(), "test.csv")

	videos := []*VideoMeta{
		{Id: "vid1", Title: "Video One"},
		{Id: "vid2", Title: "Video Two"},
	}

	err := yt.SaveVideosToCSV(tmpFile, videos)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	data, err := os.ReadFile(tmpFile)
	if err != nil {
		t.Fatalf("failed to read CSV: %v", err)
	}
	if !strings.Contains(string(data), "VideoID,Title") {
		t.Error("CSV missing header")
	}
	if !strings.Contains(string(data), "vid1,Video One") {
		t.Error("CSV missing first entry")
	}
	if !strings.Contains(string(data), "vid2,Video Two") {
		t.Error("CSV missing second entry")
	}
}

func TestNormalizeFileName(t *testing.T) {
	yt := NewYouTube()
	yt.normalizeRegex = regexp.MustCompile(`[^a-zA-Z0-9]+`)

	tests := []struct {
		input    string
		expected string
	}{
		{"Hello World", "Hello_World"},
		{"Test & Demo", "Test_Demo"},
		{"foo/bar:baz", "foo_bar_baz"},
		{"simple", "simple"},
	}

	for _, tt := range tests {
		got := yt.normalizeFileName(tt.input)
		if got != tt.expected {
			t.Errorf("normalizeFileName(%q) = %q, want %q", tt.input, got, tt.expected)
		}
	}
}

// ytDlpPlaylistFixture is a realistic yt-dlp --flat-playlist --dump-json
// output captured from yt-dlp >= 2024.04. It covers normal entries, unicode
// titles, missing duration/channel/thumbnails, and interstitial garbage lines.
const ytDlpPlaylistFixture = `{"id": "dQw4w9WgXcQ", "title": "Rick Astley - Never Gonna Give You Up", "duration": 212, "duration_string": "3:32", "channel": "Rick Astley", "uploader": null, "view_count": 1600000000, "thumbnails": [{"url": "https://i.ytimg.com/vi/dQw4w9WgXcQ/default.jpg", "height": 90, "width": 120}, {"url": "https://i.ytimg.com/vi/dQw4w9WgXcQ/mqdefault.jpg", "height": 180, "width": 320}, {"url": "https://i.ytimg.com/vi/dQw4w9WgXcQ/hqdefault.jpg", "height": 360, "width": 480}]}
{"id": "abc123", "title": "Video with no duration string", "duration": 3661, "channel": null, "uploader": "SomeChannel", "view_count": 42000, "thumbnails": [{"url": "https://i.ytimg.com/vi/abc123/default.jpg", "height": 90}]}
{"id": "xyz789", "title": "生の日本語タイトル", "duration": 0, "channel": null, "uploader": null, "view_count": null, "thumbnails": []}
{"id": "missing_title_but_valid", "title": "", "duration": 120, "channel": "StillWorks", "view_count": 100}
[debug] some interstitial debug line from yt-dlp
{"id": "deleted_vid", "title": "This video is unavailable", "duration": null, "channel": null, "uploader": null, "view_count": 0, "thumbnails": []}
`

func TestFetchPlaylistVideos_RealFixture(t *testing.T) {
	yt := NewYouTube()
	yt.Executor = &mockExecutor{
		lookPathFunc: func(file string) (string, error) { return "/usr/bin/yt-dlp", nil },
		execFunc: func(name string, args ...string) ([]byte, []byte, error) {
			return []byte(ytDlpPlaylistFixture), nil, nil
		},
	}

	videos, err := yt.FetchPlaylistVideos("PLTestFixture123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Should parse 5 valid JSON entries, skip debug line
	if len(videos) < 4 {
		t.Fatalf("expected at least 4 videos from fixture, got %d", len(videos))
	}

	// Video 1: full metadata, largest thumbnail ≥ 138px → hqdefault
	v1 := findVideo(videos, "dQw4w9WgXcQ")
	if v1 == nil {
		t.Fatal("missing dQw4w9WgXcQ")
	}
	if v1.Title != "Rick Astley - Never Gonna Give You Up" {
		t.Errorf("v1 title: %q", v1.Title)
	}
	if v1.Duration != 212 {
		t.Errorf("v1 duration: %d", v1.Duration)
	}
	if v1.DurationString != "3:32" {
		t.Errorf("v1 durationString: %q", v1.DurationString)
	}
	if v1.Channel != "Rick Astley" {
		t.Errorf("v1 channel: %q", v1.Channel)
	}
	if v1.ViewCount != 1600000000 {
		t.Errorf("v1 viewCount: %d", v1.ViewCount)
	}
	if !strings.Contains(v1.ThumbnailUrl, "hqdefault") {
		t.Errorf("v1 thumbnail: expected largest >=138px (hqdefault), got %q", v1.ThumbnailUrl)
	}

	// Video 2: no channel → falls back to uploader; no duration_string → computed
	v2 := findVideo(videos, "abc123")
	if v2 == nil {
		t.Fatal("missing abc123")
	}
	if v2.Channel != "SomeChannel" {
		t.Errorf("v2 channel fallback: expected 'SomeChannel', got %q", v2.Channel)
	}
	// 3661 seconds = 61 minutes 1 second → "61:01"
	if v2.DurationString != "61:01" {
		t.Errorf("v2 durationString computed: expected '61:01', got %q", v2.DurationString)
	}
	if v2.ViewCount != 42000 {
		t.Errorf("v2 viewCount: %d", v2.ViewCount)
	}

	// Video 3: missing channel and uploader → empty channel; no thumbnails
	v3 := findVideo(videos, "xyz789")
	if v3 == nil {
		t.Fatal("missing xyz789")
	}
	if v3.Channel != "" {
		t.Errorf("v3 channel: expected empty, got %q", v3.Channel)
	}
	if v3.ThumbnailUrl != "" {
		t.Errorf("v3 thumbnailUrl: expected empty, got %q", v3.ThumbnailUrl)
	}
	if v3.Duration != 0 {
		t.Errorf("v3 duration: expected 0, got %d", v3.Duration)
	}

	// Video 4: empty title → accepted with empty string title
	v4 := findVideo(videos, "missing_title_but_valid")
	if v4 == nil {
		t.Fatal("missing missing_title_but_valid")
	}
	if v4.Title != "" {
		t.Errorf("v4 title: expected empty, got %q", v4.Title)
	}

	// Deleted/unavailable video: duration is null (JSON null → Go 0)
	v5 := findVideo(videos, "deleted_vid")
	if v5 == nil {
		t.Fatal("missing deleted_vid")
	}
	if v5.Duration != 0 {
		t.Errorf("v5 duration null→0: %d", v5.Duration)
	}
}

func findVideo(videos []*VideoMeta, id string) *VideoMeta {
	for _, v := range videos {
		if v.Id == id {
			return v
		}
	}
	return nil
}
