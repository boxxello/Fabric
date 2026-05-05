package restapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/danielmiessler/fabric/internal/tools/youtube"
	"github.com/gin-gonic/gin"
)

func newTestYT() *youtube.YouTube {
	return youtube.NewYouTube()
}

func setupTestRouter(yt *youtube.YouTube) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/youtube/transcript", (&YouTubeHandler{yt: yt}).Transcript)
	r.POST("/youtube/playlist", (&YouTubeHandler{yt: yt}).Playlist)
	return r
}

func TestTranscriptHandler_InvalidRequestBody(t *testing.T) {
	yt := newTestYT()
	r := setupTestRouter(yt)

	req := httptest.NewRequest("POST", "/youtube/transcript", bytes.NewReader([]byte("invalid json")))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestTranscriptHandler_EmptyURL(t *testing.T) {
	yt := newTestYT()
	r := setupTestRouter(yt)

	body, _ := json.Marshal(map[string]string{"url": ""})
	req := httptest.NewRequest("POST", "/youtube/transcript", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}

func TestTranscriptHandler_InvalidURL(t *testing.T) {
	yt := newTestYT()
	r := setupTestRouter(yt)

	body, _ := json.Marshal(map[string]string{"url": "https://example.com"})
	req := httptest.NewRequest("POST", "/youtube/transcript", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestTranscriptHandler_PlaylistURLReturnsError(t *testing.T) {
	yt := newTestYT()
	r := setupTestRouter(yt)

	body, _ := json.Marshal(map[string]string{"url": "https://www.youtube.com/playlist?list=PL1234567890"})
	req := httptest.NewRequest("POST", "/youtube/transcript", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for playlist URL, got %d: %s", w.Code, w.Body.String())
	}
}

func TestPlaylistHandler_InvalidRequestBody(t *testing.T) {
	yt := newTestYT()
	r := setupTestRouter(yt)

	req := httptest.NewRequest("POST", "/youtube/playlist", bytes.NewReader([]byte("not json")))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestPlaylistHandler_NotAPlaylistURL(t *testing.T) {
	yt := newTestYT()
	r := setupTestRouter(yt)

	body, _ := json.Marshal(map[string]string{"url": "https://www.youtube.com/watch?v=dQw4w9WgXcQ"})
	req := httptest.NewRequest("POST", "/youtube/playlist", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for video URL, got %d: %s", w.Code, w.Body.String())
	}
}

func TestPlaylistHandler_InvalidURL(t *testing.T) {
	yt := newTestYT()
	r := setupTestRouter(yt)

	body, _ := json.Marshal(map[string]string{"url": "https://example.com"})
	req := httptest.NewRequest("POST", "/youtube/playlist", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestPlaylistHandler_MissingBodyFields(t *testing.T) {
	yt := newTestYT()
	r := setupTestRouter(yt)

	req := httptest.NewRequest("POST", "/youtube/playlist", bytes.NewReader([]byte("{}")))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	// Empty URL should get caught by validation
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for missing url, got %d: %s", w.Code, w.Body.String())
	}
}

func TestYouTubeHandler_TranslationFieldsPresent(t *testing.T) {
	var req YouTubeRequest
	body := []byte(`{"url":"https://youtu.be/test","language":"en","timestamps":true,"translateTo":"it"}`)
	if err := json.Unmarshal(body, &req); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}
	if req.TranslateTo != "it" {
		t.Errorf("expected translateTo=it, got %s", req.TranslateTo)
	}
	if !req.Timestamps {
		t.Error("expected timestamps=true")
	}
}

func TestPlaylistRequestFields(t *testing.T) {
	var req PlaylistRequest
	body := []byte(`{"url":"https://www.youtube.com/playlist?list=PL123"}`)
	if err := json.Unmarshal(body, &req); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}
	if req.URL != "https://www.youtube.com/playlist?list=PL123" {
		t.Errorf("expected URL, got %s", req.URL)
	}
}
