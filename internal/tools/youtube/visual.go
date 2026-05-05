package youtube

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/danielmiessler/fabric/internal/i18n"
	"github.com/kballard/go-shellquote"
)

var ffmpegPtsTimeRegex = regexp.MustCompile(`pts_time:([0-9]+(?:\.[0-9]+)?)`)

func parseFFmpegFrameTimes(logOutput string) []float64 {
	matches := ffmpegPtsTimeRegex.FindAllStringSubmatch(logOutput, -1)
	frameTimes := make([]float64, 0, len(matches))
	for _, match := range matches {
		if len(match) < 2 {
			continue
		}
		frameTime, err := strconv.ParseFloat(match[1], 64)
		if err != nil {
			continue
		}
		frameTimes = append(frameTimes, frameTime)
	}
	return frameTimes
}

func formatCueTimestamp(seconds float64) string {
	if seconds < 0 {
		seconds = 0
	}
	totalMilliseconds := int(seconds*1000 + 0.5)
	hours := totalMilliseconds / 3_600_000
	minutes := (totalMilliseconds % 3_600_000) / 60_000
	secs := (totalMilliseconds % 60_000) / 1000
	milliseconds := totalMilliseconds % 1000
	return fmt.Sprintf("%02d:%02d:%02d.%03d", hours, minutes, secs, milliseconds)
}

func visualCueRange(frameTimes []float64, index int) (string, string) {
	start := float64(index)
	if index < len(frameTimes) {
		start = frameTimes[index]
	}

	end := start + 0.999
	if index+1 < len(frameTimes) && frameTimes[index+1] > start {
		end = frameTimes[index+1] - 0.001
	}

	return formatCueTimestamp(start), formatCueTimestamp(end)
}

// GrabVisual retrieves visual data from the video by extracting frames via FFmpeg and OCR parsing them via Tesseract.
func (o *YouTube) GrabVisual(videoId string, language string, additionalArgs string, sensitivity float64, fps int) (string, error) {
	if o.Executor == nil {
		o.Executor = &DefaultExecutor{}
	}
	if _, err := o.Executor.LookPath("yt-dlp"); err != nil {
		return "", errors.New(i18n.T("youtube_ytdlp_required_visual_extraction"))
	}
	if _, err := o.Executor.LookPath("ffmpeg"); err != nil {
		return "", errors.New(i18n.T("youtube_ffmpeg_required_visual_extraction"))
	}
	if _, err := o.Executor.LookPath("tesseract"); err != nil {
		return "", errors.New(i18n.T("youtube_tesseract_required_visual_extraction"))
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()

	tempDir, err := os.MkdirTemp("", "fabric-vfabric-"+videoId+"-*")
	if err != nil {
		return "", fmt.Errorf(i18n.T("youtube_failed_create_temp_dir"), err)
	}
	defer os.RemoveAll(tempDir)

	videoURL := "https://www.youtube.com/watch?v=" + videoId

	ytArgs := []string{"-f", "bv", "--get-url"}
	if additionalArgs != "" {
		parsed, parseErr := shellquote.Split(additionalArgs)
		if parseErr != nil {
			return "", fmt.Errorf(i18n.T("youtube_invalid_ytdlp_arguments"), parseErr)
		}
		ytArgs = append(ytArgs, parsed...)
	}
	ytArgs = append(ytArgs, "--", videoURL)

	urlBytes, _, err := o.Executor.Exec("yt-dlp", ytArgs...)
	if err != nil {
		return "", fmt.Errorf(i18n.T("youtube_failed_get_stream_url"), err)
	}

	streamUrls := strings.Split(strings.TrimSpace(string(urlBytes)), "\n")
	var streamUrl string
	for _, u := range streamUrls {
		if strings.HasPrefix(u, "http") {
			streamUrl = strings.TrimSpace(u)
			break
		}
	}
	if streamUrl == "" {
		return "", errors.New(i18n.T("youtube_failed_parse_http_stream_url"))
	}

	var filter string
	if fps > 0 {
		filter = fmt.Sprintf("fps=%d,showinfo", fps)
	} else {
		filter = fmt.Sprintf("select='gt(scene,%f)',showinfo", sensitivity)
	}

	framePattern := filepath.Join(tempDir, "frame_%04d.jpg")
	// Use raw exec here so we can capture ffmpeg's stderr showinfo timestamps.
	cmdFfmpeg := exec.CommandContext(ctx, "ffmpeg", "-i", streamUrl, "-vf", filter, "-fps_mode", "vfr", framePattern)
	ffmpegOutput, ffmpegErr := cmdFfmpeg.CombinedOutput()
	if ffmpegErr != nil {
		return "", fmt.Errorf(i18n.T("youtube_ffmpeg_frame_extraction_failed"), ffmpegErr, string(ffmpegOutput))
	}
	frameTimes := parseFFmpegFrameTimes(string(ffmpegOutput))

	files, err := filepath.Glob(filepath.Join(tempDir, "frame_*.jpg"))
	if err != nil {
		return "", err
	}

	var wg sync.WaitGroup
	results := make([]string, len(files))
	var errs []error
	var errMut sync.Mutex
	sem := make(chan struct{}, runtime.NumCPU())

	for i, file := range files {
		wg.Add(1)
		sem <- struct{}{}
		go func(idx int, f string) {
			defer wg.Done()
			defer func() { <-sem }()

			ocrOut, ocrStderr, ocrErr := o.Executor.Exec("tesseract", f, "-", "stdout")
			if ocrErr != nil {
				errMut.Lock()
				errs = append(errs, fmt.Errorf(i18n.T("youtube_tesseract_frame_failed"), idx, ocrErr, string(ocrStderr)))
				errMut.Unlock()
				return
			}

			text := strings.TrimSpace(string(ocrOut))
			if text != "" && len(text) > 10 {
				results[idx] = text
			}
		}(i, file)
	}
	wg.Wait()

	if len(errs) > 0 {
		return "", errs[0]
	}

	var sb strings.Builder
	for i, text := range results {
		if text != "" {
			start, end := visualCueRange(frameTimes, i)
			sb.WriteString(fmt.Sprintf("\n%s --> %s\n", start, end))
			sb.WriteString(i18n.T("youtube_visual_frame_cue"))
			sb.WriteString("\n")
			sb.WriteString(text)
			sb.WriteString("\n")
		}
	}

	ret := sb.String()
	if ret == "" {
		return "", errors.New(i18n.T("youtube_no_clear_text_visual_frames"))
	}
	return ret, nil
}
