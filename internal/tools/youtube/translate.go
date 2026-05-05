package youtube

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/danielmiessler/fabric/internal/i18n"
	debuglog "github.com/danielmiessler/fabric/internal/log"
)

const (
	defaultTranslateEndpoint = "https://translate.googleapis.com/translate_a/single"
	maxTranslateChunkSize    = 4000
	translateTimeout         = 30 * time.Second
)

// Translator is the interface for translation services.
type Translator interface {
	Translate(text, sourceLang, targetLang string) (string, error)
}

// GoogleTranslator uses the free Google Translate web API.
type GoogleTranslator struct {
	httpClient *http.Client
	endpoint   string
}

func NewGoogleTranslator() *GoogleTranslator {
	return &GoogleTranslator{
		httpClient: &http.Client{Timeout: translateTimeout},
		endpoint:   defaultTranslateEndpoint,
	}
}

func (t *GoogleTranslator) Translate(text, sourceLang, targetLang string) (string, error) {
	if text == "" {
		return "", nil
	}

	params := url.Values{}
	params.Set("client", "gtx")
	params.Set("sl", sourceLang)
	params.Set("tl", targetLang)
	params.Set("dt", "t")
	params.Set("q", text)

	resp, err := t.httpClient.Get(t.endpoint + "?" + params.Encode())
	if err != nil {
		return "", fmt.Errorf(i18n.T("youtube_translate_request_failed"), err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf(i18n.T("youtube_translate_read_failed"), err)
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf(i18n.T("youtube_translate_status_error"), resp.StatusCode, string(body))
	}

	var result []interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf(i18n.T("youtube_translate_parse_failed"), err)
	}

	var translated strings.Builder
	if len(result) > 0 {
		if sentences, ok := result[0].([]interface{}); ok {
			for _, s := range sentences {
				if sentence, ok := s.([]interface{}); ok && len(sentence) > 0 {
					if txt, ok := sentence[0].(string); ok {
						translated.WriteString(txt)
					}
				}
			}
		}
	}

	ret := translated.String()
	if ret == "" {
		return text, nil
	}
	return ret, nil
}

// TranslateTranscript translates the given transcript text from sourceLang to targetLang.
// It splits long transcripts into chunks to handle API limits.
func (o *YouTube) TranslateTranscript(transcript string, sourceLang string, targetLang string) (string, error) {
	if transcript == "" {
		return "", nil
	}
	if sourceLang == targetLang {
		return transcript, nil
	}

	translator := NewGoogleTranslator()

	if len(transcript) <= maxTranslateChunkSize {
		result, err := translator.Translate(transcript, sourceLang, targetLang)
		if err != nil {
			debuglog.Log("TranslateTranscript fallback: %v", err)
			return transcript, nil
		}
		return result, nil
	}

	var translated strings.Builder
	chunks := splitTextIntoChunks(transcript, maxTranslateChunkSize)
	for i, chunk := range chunks {
		result, err := translator.Translate(chunk, sourceLang, targetLang)
		if err != nil {
			debuglog.Log("TranslateTranscript chunk %d failed: %v", i, err)
			translated.WriteString(chunk)
		} else {
			translated.WriteString(result)
		}
		if i < len(chunks)-1 {
			translated.WriteString("\n")
		}
	}

	return translated.String(), nil
}

func splitTextIntoChunks(text string, maxSize int) []string {
	var chunks []string
	words := strings.Fields(text)
	var current strings.Builder

	for _, word := range words {
		if current.Len()+len(word)+1 > maxSize && current.Len() > 0 {
			chunks = append(chunks, current.String())
			current.Reset()
		}
		if current.Len() > 0 {
			current.WriteString(" ")
		}
		current.WriteString(word)
	}
	if current.Len() > 0 {
		chunks = append(chunks, current.String())
	}

	if len(chunks) == 0 {
		return []string{text}
	}
	return chunks
}
