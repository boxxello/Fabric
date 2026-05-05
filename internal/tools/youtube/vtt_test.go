package youtube

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRemoveVTTTags(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"<c.colorE5E5E5>Hello</c>", "Hello"},
		{"<c.bg_transparent>World</c>", "World"},
		{"<v Speaker>Text</v>", "Text"},
		{"Plain text no tags", "Plain text no tags"},
		{"<c>tag only open", "tag only open"},
		{"</c>closing only", "closing only"},
		{"<c.color>nested<b>bold</b></c>", "nestedbold"},
		{"", ""},
	}
	for _, tt := range tests {
		got := removeVTTTags(tt.input)
		if got != tt.expected {
			t.Errorf("removeVTTTags(%q) = %q, want %q", tt.input, got, tt.expected)
		}
	}
}

func TestFormatVTTTimestamp(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"00:00:01.234", "00:00:01"},
		{"01:30:45.999", "01:30:45"},
		{"00:00:00.000", "00:00:00"},
		{"12:34:56", "12:34:56"},
		{"", ""},
	}
	for _, tt := range tests {
		got := formatVTTTimestamp(tt.input)
		if got != tt.expected {
			t.Errorf("formatVTTTimestamp(%q) = %q, want %q", tt.input, got, tt.expected)
		}
	}
}

func TestIsTimeStamp(t *testing.T) {
	tests := []struct {
		input    string
		expected bool
	}{
		{"00:00:01", true},
		{"00:00:01.234", true},
		{"00:01", true},
		{"1", true},
		{"123", true},
		{"Hello world", false},
		{"-->", false},
		{"", false},
	}
	for _, tt := range tests {
		got := isTimeStamp(tt.input)
		if got != tt.expected {
			t.Errorf("isTimeStamp(%q) = %v, want %v", tt.input, got, tt.expected)
		}
	}
}

func TestNoLangs(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		expected int
	}{
		{"removes sub-langs pair", []string{"--write-auto-subs", "--sub-langs", "en,en.*", "--skip-download"}, 2},
		{"no sub-langs", []string{"--write-auto-subs", "--skip-download"}, 2},
		{"sub-langs only", []string{"--sub-langs", "en"}, 2},
		{"sub-langs at end", []string{"--write-auto-subs", "--sub-langs"}, 2},
	}
	for _, tt := range tests {
		got := noLangs(tt.args)
		if len(got) != tt.expected {
			t.Errorf("%s: noLangs(%v) length = %d, want %d", tt.name, tt.args, len(got), tt.expected)
		}
	}
}

func TestReplaceSubLangs(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		newLang  string
		expected string
	}{
		{"replaces existing", []string{"--sub-langs", "en,en.*"}, "it", "it,it.*"},
		{"adds when missing", []string{"--write-auto-subs"}, "fr", "fr,fr.*"},
		{"full lang code", []string{"--sub-langs", "en"}, "zh-Hans", "zh-Hans,zh.*,zh"},
	}
	for _, tt := range tests {
		got := replaceSubLangs(tt.args, tt.newLang)
		found := false
		for i, v := range got {
			if v == "--sub-langs" && i+1 < len(got) && got[i+1] == tt.expected {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("%s: replaceSubLangs(%v, %q) = %v, expected --sub-langs %q", tt.name, tt.args, tt.newLang, got, tt.expected)
		}
	}
}

func TestFindVTTFilesWithFallback(t *testing.T) {
	yt := NewYouTube()

	t.Run("empty directory", func(t *testing.T) {
		dir := t.TempDir()
		_, err := yt.findVTTFilesWithFallback(dir, "en")
		if err == nil {
			t.Fatal("expected error for empty directory")
		}
	})

	t.Run("finds matching language", func(t *testing.T) {
		dir := t.TempDir()
		os.WriteFile(filepath.Join(dir, "video.en.vtt"), []byte("WEBVTT\n\n"), 0644)
		os.WriteFile(filepath.Join(dir, "video.es.vtt"), []byte("WEBVTT\n\n"), 0644)

		files, err := yt.findVTTFilesWithFallback(dir, "en")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(files) != 1 || !fileContains(files[0], ".en.vtt") {
			t.Errorf("expected .en.vtt, got %v", files)
		}
	})

	t.Run("falls back to any language file", func(t *testing.T) {
		dir := t.TempDir()
		os.WriteFile(filepath.Join(dir, "video.es.vtt"), []byte("WEBVTT\n\n"), 0644)

		files, err := yt.findVTTFilesWithFallback(dir, "en")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(files) != 1 || !fileContains(files[0], ".es.vtt") {
			t.Errorf("expected .es.vtt fallback, got %v", files)
		}
	})

	t.Run("falls back to first VTT", func(t *testing.T) {
		dir := t.TempDir()
		os.WriteFile(filepath.Join(dir, "video.vtt"), []byte("WEBVTT\n\n"), 0644)

		files, err := yt.findVTTFilesWithFallback(dir, "en")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(files) != 1 {
			t.Errorf("expected 1 file, got %v", files)
		}
	})

	t.Run("prefers language-specific VTT", func(t *testing.T) {
		dir := t.TempDir()
		os.WriteFile(filepath.Join(dir, "video.pt-BR.vtt"), []byte("WEBVTT\n\n"), 0644)
		os.WriteFile(filepath.Join(dir, "video.vtt"), []byte("WEBVTT\n\n"), 0644)

		files, err := yt.findVTTFilesWithFallback(dir, "pt-BR")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(files) != 1 || !fileContains(files[0], ".pt-BR.vtt") {
			t.Errorf("expected .pt-BR.vtt, got %v", files)
		}
	})
}

func fileContains(path, substr string) bool {
	return len(path) > 0 && len(substr) > 0 && path[len(path)-len(substr):] == substr
}

func TestReadAndCleanVTTFile(t *testing.T) {
	yt := NewYouTube()

	t.Run("basic VTT cleaning", func(t *testing.T) {
		dir := t.TempDir()
		vttContent := `WEBVTT

00:00:01.000 --> 00:00:03.000
Hello world

00:00:04.000 --> 00:00:06.000
<c.colorE5E5E5>This is colored</c>
`
		vttPath := filepath.Join(dir, "test.en.vtt")
		os.WriteFile(vttPath, []byte(vttContent), 0644)

		result, err := yt.readAndCleanVTTFile(vttPath)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !contains(result, "Hello world") {
			t.Errorf("expected 'Hello world' in result, got: %s", result)
		}
		if !contains(result, "This is colored") {
			t.Errorf("expected 'This is colored' in result, got: %s", result)
		}
	})

	t.Run("empty VTT returns error", func(t *testing.T) {
		dir := t.TempDir()
		vttPath := filepath.Join(dir, "empty.en.vtt")
		os.WriteFile(vttPath, []byte("WEBVTT\n\n"), 0644)

		_, err := yt.readAndCleanVTTFile(vttPath)
		if err == nil {
			t.Fatal("expected error for empty VTT")
		}
	})
}

func TestReadAndFormatVTTWithTimestamps(t *testing.T) {
	yt := NewYouTube()

	t.Run("basic timestamp formatting", func(t *testing.T) {
		dir := t.TempDir()
		vttContent := `WEBVTT

00:00:01.000 --> 00:00:03.000
Hello world

00:00:10.000 --> 00:00:12.000
Second segment
`
		vttPath := filepath.Join(dir, "test.en.vtt")
		os.WriteFile(vttPath, []byte(vttContent), 0644)

		result, err := yt.readAndFormatVTTWithTimestamps(vttPath)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !contains(result, "[00:00:01] Hello world") {
			t.Errorf("expected timestamped text, got: %s", result)
		}
		if !contains(result, "[00:00:10] Second segment") {
			t.Errorf("expected second timestamped text, got: %s", result)
		}
	})
}

func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func TestSplitTextIntoChunks(t *testing.T) {
	t.Run("empty text", func(t *testing.T) {
		chunks := splitTextIntoChunks("", 100)
		if len(chunks) == 1 && chunks[0] == "" {
			return
		}
		if len(chunks) > 0 && chunks[0] != "" {
			t.Errorf("expected empty chunks, got %v", chunks)
		}
	})

	t.Run("small text fits in one chunk", func(t *testing.T) {
		chunks := splitTextIntoChunks("hello world", 100)
		if len(chunks) != 1 || chunks[0] != "hello world" {
			t.Errorf("expected single chunk, got %v", chunks)
		}
	})

	t.Run("large text splits into chunks", func(t *testing.T) {
		text := ""
		word := "word "
		for len(text) < 200 {
			text += word
		}
		chunks := splitTextIntoChunks(text, 50)
		if len(chunks) < 2 {
			t.Errorf("expected multiple chunks, got %d: %v", len(chunks), chunks)
		}
	})
}

func TestContainsHelper(t *testing.T) {
	if !contains("hello world", "world") {
		t.Error("contains should find substring")
	}
	if contains("hello world", "xyz") {
		t.Error("contains should not find missing substring")
	}
}
