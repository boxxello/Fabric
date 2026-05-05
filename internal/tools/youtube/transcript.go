package youtube

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/danielmiessler/fabric/internal/i18n"
	debuglog "github.com/danielmiessler/fabric/internal/log"
	"github.com/kballard/go-shellquote"
)

func (o *YouTube) GrabTranscriptForUrl(url string, language string) (ret string, err error) {
	var videoId string
	if videoId, err = o.extractAndValidateVideoId(url); err != nil {
		return
	}
	return o.GrabTranscript(videoId, language)
}

func (o *YouTube) GrabTranscript(videoId string, language string) (ret string, err error) {
	return o.GrabTranscriptWithArgs(videoId, language, "")
}

func (o *YouTube) GrabTranscriptWithArgs(videoId string, language string, additionalArgs string) (ret string, err error) {
	return o.tryMethodYtDlp(videoId, language, additionalArgs)
}

func (o *YouTube) GrabTranscriptWithTimestamps(videoId string, language string) (ret string, err error) {
	return o.GrabTranscriptWithTimestampsWithArgs(videoId, language, "")
}

func (o *YouTube) GrabTranscriptWithTimestampsWithArgs(videoId string, language string, additionalArgs string) (ret string, err error) {
	return o.tryMethodYtDlpWithTimestamps(videoId, language, additionalArgs)
}

func detectError(ytOutput io.Reader) error {
	scanner := bufio.NewScanner(ytOutput)
	for scanner.Scan() {
		curLine := scanner.Text()
		debuglog.Debug(debuglog.Trace, "%s\n", curLine)
		errorMessages := map[string]string{
			"429":                                 i18n.T("youtube_rate_limit_exceeded"),
			"Too Many Requests":                   i18n.T("youtube_rate_limit_exceeded"),
			"Sign in to confirm you're not a bot": i18n.T("youtube_auth_required_bot_detection"),
			"Use --cookies-from-browser":          i18n.T("youtube_auth_required_bot_detection"),
		}

		for key, message := range errorMessages {
			if strings.Contains(curLine, key) {
				return fmt.Errorf("%s", message)
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return errors.New(i18n.T("youtube_ytdlp_stderr_error"))
	}
	return nil
}

func noLangs(args []string) []string {
	var (
		i int
		v string
	)
	for i, v = range args {
		if strings.Contains(v, "--sub-langs") {
			break
		}
	}
	if i == 0 || i == len(args)-1 {
		return args
	}
	return append(args[0:i], args[i+2:]...)
}

func replaceSubLangs(args []string, newLang string) []string {
	langMatch := newLang[:2]
	langOpts := newLang + "," + langMatch + ".*"
	if langMatch != newLang {
		langOpts += "," + langMatch
	}
	for i, v := range args {
		if v == "--sub-langs" && i+1 < len(args) {
			newArgs := make([]string, len(args))
			copy(newArgs, args)
			newArgs[i+1] = langOpts
			return newArgs
		}
	}
	return append(args, "--sub-langs", langOpts)
}

func (o *YouTube) tryMethodYtDlpInternal(videoId string, language string, additionalArgs string, processVTTFileFunc func(filename string) (string, error)) (ret string, err error) {
	if o.Executor == nil {
		o.Executor = &DefaultExecutor{}
	}
	if _, err = o.Executor.LookPath("yt-dlp"); err != nil {
		err = errors.New(i18n.T("youtube_ytdlp_not_found"))
		return
	}

	tempDir := filepath.Join(os.TempDir(), "fabric-youtube-"+videoId)
	if err = os.MkdirAll(tempDir, 0755); err != nil {
		err = fmt.Errorf("%s", fmt.Sprintf(i18n.T("youtube_failed_create_temp_dir"), err))
		return
	}
	defer os.RemoveAll(tempDir)

	videoURL := "https://www.youtube.com/watch?v=" + videoId
	outputPath := filepath.Join(tempDir, "%(title)s.%(ext)s")

	baseArgs := []string{
		"--write-auto-subs",
		"--skip-download",
		"--sub-format", "vtt",
		"--sleep-requests", "2",
		"--sleep-interval", "2",
		"--max-sleep-interval", "8",
		"--socket-timeout", "30",
		"-o", outputPath,
	}

	args := append([]string{}, baseArgs...)

	if language != "" {
		langMatch := language[:2]
		langOpts := language + "," + langMatch + ".*"
		if langMatch != language {
			langOpts += "," + langMatch
		}
		args = append(args, "--sub-langs", langOpts)
	}

	if additionalArgs != "" {
		additionalArgsList, err := shellquote.Split(additionalArgs)
		if err != nil {
			return "", fmt.Errorf("%s", fmt.Sprintf(i18n.T("youtube_invalid_ytdlp_arguments"), err))
		}
		args = append(args, additionalArgsList...)
	}

	args = append(args, videoURL)

	fallbackLangs := []string{"it", "fr", "de", "es", "ja", "zh-Hans", "pt", "ru", "ko", "ar"}
	for retry := -1; retry < len(fallbackLangs)+1; retry++ {
		if retry > 0 {
			time.Sleep(time.Duration(500+retry*300) * time.Millisecond)
		}
		tryArgs := append([]string{}, args...)
		if retry >= 0 && retry < len(fallbackLangs) {
			tryArgs = replaceSubLangs(tryArgs, fallbackLangs[retry])
		} else if retry == len(fallbackLangs) {
			tryArgs = noLangs(tryArgs)
		}
		var ytOutput []byte
		ytOutput, _, err = o.Executor.Exec("yt-dlp", tryArgs...)
		debuglog.Debug(debuglog.Trace, "yt-dlp %+v\n", "yt-dlp "+strings.Join(tryArgs, " "))
		ytReader := bytes.NewReader(ytOutput)
		if err = detectError(ytReader); err == nil {
			break
		}
	}
	if err != nil {
		return
	}
	vttFiles, err := o.findVTTFilesWithFallback(tempDir, language)
	if err != nil {
		return "", err
	}
	return processVTTFileFunc(vttFiles[0])
}

func (o *YouTube) tryMethodYtDlp(videoId string, language string, additionalArgs string) (ret string, err error) {
	return o.tryMethodYtDlpInternal(videoId, language, additionalArgs, o.readAndCleanVTTFile)
}

func (o *YouTube) tryMethodYtDlpWithTimestamps(videoId string, language string, additionalArgs string) (ret string, err error) {
	return o.tryMethodYtDlpInternal(videoId, language, additionalArgs, o.readAndFormatVTTWithTimestamps)
}

func (o *YouTube) readAndCleanVTTFile(filename string) (ret string, err error) {
	var content []byte
	if content, err = os.ReadFile(filename); err != nil {
		return
	}

	lines := strings.Split(string(content), "\n")
	var textBuilder strings.Builder
	seenSegments := make(map[string]struct{})

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || line == "WEBVTT" || strings.Contains(line, "-->") ||
			strings.HasPrefix(line, "NOTE") || strings.HasPrefix(line, "STYLE") ||
			strings.HasPrefix(line, "Kind:") || strings.HasPrefix(line, "Language:") ||
			isTimeStamp(line) {
			continue
		}
		line = removeVTTTags(line)
		if line != "" {
			if _, exists := seenSegments[line]; !exists {
				textBuilder.WriteString(line)
				textBuilder.WriteString(" ")
				seenSegments[line] = struct{}{}
			}
		}
	}

	ret = strings.TrimSpace(textBuilder.String())
	if ret == "" {
		err = errors.New(i18n.T("youtube_no_transcript_content"))
	}
	return
}

func (o *YouTube) readAndFormatVTTWithTimestamps(filename string) (ret string, err error) {
	var content []byte
	if content, err = os.ReadFile(filename); err != nil {
		return
	}

	lines := strings.Split(string(content), "\n")
	var textBuilder strings.Builder
	var currentTimestamp string
	seenSegments := make(map[string]string)

	for _, line := range lines {
		line = strings.TrimSpace(line)

		if line == "" || line == "WEBVTT" || strings.HasPrefix(line, "NOTE") ||
			strings.HasPrefix(line, "STYLE") || strings.HasPrefix(line, "Kind:") ||
			strings.HasPrefix(line, "Language:") {
			continue
		}

		if strings.Contains(line, "-->") {
			parts := strings.Split(line, " --> ")
			if len(parts) >= 1 {
				currentTimestamp = formatVTTTimestamp(parts[0])
			}
			continue
		}

		if isTimeStamp(line) && !strings.Contains(line, ":") {
			continue
		}

		if line != "" {
			cleanText := removeVTTTags(line)
			if cleanText != "" && currentTimestamp != "" {
				shouldInclude := true
				if lastTimestamp, exists := seenSegments[cleanText]; exists {
					if !shouldIncludeRepeat(lastTimestamp, currentTimestamp) {
						shouldInclude = false
					}
				}

				if shouldInclude {
					timestampedLine := fmt.Sprintf("[%s] %s", currentTimestamp, cleanText)
					textBuilder.WriteString(timestampedLine + "\n")
					seenSegments[cleanText] = currentTimestamp
				}
			}
		}
	}

	ret = strings.TrimSpace(textBuilder.String())
	if ret == "" {
		err = errors.New(i18n.T("youtube_no_transcript_content"))
	}
	return
}

func formatVTTTimestamp(vttTime string) string {
	parts := strings.Split(vttTime, ".")
	if len(parts) > 0 {
		return parts[0]
	}
	return vttTime
}

func isTimeStamp(s string) bool {
	return timestampRegex.MatchString(s)
}

func removeVTTTags(s string) string {
	return vttTagRegex.ReplaceAllString(s, "")
}

func shouldIncludeRepeat(lastTimestamp, currentTimestamp string) bool {
	lastSeconds, err1 := parseTimestampToSeconds(lastTimestamp)
	currentSeconds, err2 := parseTimestampToSeconds(currentTimestamp)

	if err1 != nil || err2 != nil {
		return true
	}

	timeDiffSeconds := currentSeconds - lastSeconds
	return timeDiffSeconds >= TimeGapForRepeats
}

func parseTimestampToSeconds(timestamp string) (int, error) {
	parts := strings.Split(timestamp, ":")
	if len(parts) < 2 || len(parts) > 3 {
		return 0, fmt.Errorf("%s", fmt.Sprintf(i18n.T("youtube_invalid_timestamp_format"), timestamp))
	}

	var hours, minutes, seconds int
	var err error

	if len(parts) == 3 {
		if hours, err = strconv.Atoi(parts[0]); err != nil {
			return 0, err
		}
		if minutes, err = strconv.Atoi(parts[1]); err != nil {
			return 0, err
		}
		if seconds, err = parseSeconds(parts[2]); err != nil {
			return 0, err
		}
	} else {
		if minutes, err = strconv.Atoi(parts[0]); err != nil {
			return 0, err
		}
		if seconds, err = parseSeconds(parts[1]); err != nil {
			return 0, err
		}
	}

	return hours*3600 + minutes*60 + seconds, nil
}

func parseSeconds(secondsStr string) (int, error) {
	if secondsStr == "" {
		return 0, errors.New(i18n.T("youtube_empty_seconds_string"))
	}

	intPart := secondsStr
	if idx := strings.Index(secondsStr, "."); idx != -1 {
		if idx == 0 {
			intPart = "0"
		} else {
			intPart = secondsStr[:idx]
		}
	}

	seconds, err := strconv.Atoi(intPart)
	if err != nil {
		return 0, fmt.Errorf("%s", fmt.Sprintf(i18n.T("youtube_invalid_seconds_format"), secondsStr, err))
	}

	return seconds, nil
}

func (o *YouTube) findVTTFilesWithFallback(dir, requestedLanguage string) ([]string, error) {
	var vttFiles []string

	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if !info.IsDir() && strings.HasSuffix(strings.ToLower(path), ".vtt") {
			vttFiles = append(vttFiles, path)
		}
		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("%s", fmt.Sprintf(i18n.T("youtube_failed_walk_directory"), err))
	}

	if len(vttFiles) == 0 {
		return nil, errors.New(i18n.T("youtube_no_vtt_files_found"))
	}

	if requestedLanguage == "" {
		return []string{vttFiles[0]}, nil
	}

	for _, file := range vttFiles {
		if strings.Contains(file, "."+requestedLanguage+".vtt") {
			return []string{file}, nil
		}
	}

	for _, file := range vttFiles {
		if languageFileRegex.MatchString(file) {
			return []string{file}, nil
		}
	}

	return []string{vttFiles[0]}, nil
}
