package youtube

import (
	"bufio"
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/danielmiessler/fabric/internal/i18n"
	debuglog "github.com/danielmiessler/fabric/internal/log"
)

// FetchPlaylistVideos fetches all videos from a YouTube playlist using yt-dlp.
//
// yt-dlp version compatibility:
//   Tested with yt-dlp >= 2024.04. The --flat-playlist --dump-json output format
//   is stable but not formally versioned. If yt-dlp changes its JSON schema, the
//   fields used below may break.
//
// Expected JSON fields per playlist entry (--flat-playlist --dump-json):
//   id              string   required  YouTube video ID
//   title           string   required  Video title
//   duration        number   optional  Duration in seconds (0 if unavailable)
//   duration_string string   optional  Human-readable duration "M:SS" or "H:MM:SS"
//   channel         string   optional  Channel name; falls back to uploader field
//   uploader        string   optional  Used as channel fallback
//   view_count      number   optional  View count (0 if private/unavailable)
//   thumbnails      []object optional  Array of {url, height, width}; best >=138px
//
// Graceful fallback:
//   Missing duration: defaults to 0, computed durationString from seconds
//   Missing channel: falls back to uploader field
//   Missing thumbnails: empty thumbnailUrl
//   Missing view_count: defaults to 0
//   Invalid JSON lines: silently skipped
func (o *YouTube) FetchPlaylistVideos(playlistID string) (ret []*VideoMeta, err error) {
	if o.Executor == nil {
		o.Executor = &DefaultExecutor{}
	}
	if _, err = o.Executor.LookPath("yt-dlp"); err != nil {
		err = errors.New(i18n.T("youtube_ytdlp_not_found"))
		return
	}

	if o.normalizeRegex == nil {
		o.normalizeRegex = regexp.MustCompile(`[^a-zA-Z0-9]+`)
	}

	playlistURL := "https://www.youtube.com/playlist?list=" + playlistID
	args := []string{
		"--flat-playlist",
		"--dump-json",
		"--socket-timeout", "30",
		"--no-warnings",
		playlistURL,
	}

	debuglog.Debug(debuglog.Trace, "yt-dlp playlist %+v\n", "yt-dlp "+strings.Join(args, " "))

	stdout, stderrBytes, cmdErr := o.Executor.Exec("yt-dlp", args...)
	if cmdErr != nil {
		errMsg := string(stderrBytes)
		if errMsg == "" {
			errMsg = string(stdout)
		}
		err = fmt.Errorf("failed to fetch playlist: %s", strings.TrimSpace(errMsg))
		return
	}

	scanner := bufio.NewScanner(bytes.NewReader(stdout))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var entry struct {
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
				Width  int    `json:"width"`
			} `json:"thumbnails"`
		}
		if err = json.Unmarshal([]byte(line), &entry); err != nil {
			continue
		}
		if entry.ID != "" {
			thumbURL := ""
			if len(entry.Thumbnails) > 0 {
				for i := len(entry.Thumbnails) - 1; i >= 0; i-- {
					if entry.Thumbnails[i].Height >= 138 {
						thumbURL = entry.Thumbnails[i].URL
						break
					}
				}
				if thumbURL == "" {
					thumbURL = entry.Thumbnails[len(entry.Thumbnails)-1].URL
				}
			}
			durationStr := entry.DurationString
			if durationStr == "" && entry.Duration > 0 {
				durationStr = fmt.Sprintf("%d:%02d", entry.Duration/60, entry.Duration%60)
			}
			channel := entry.Channel
			if channel == "" {
				channel = entry.Uploader
			}
			ret = append(ret, &VideoMeta{
				Id:              entry.ID,
				Title:           entry.Title,
				TitleNormalized: o.normalizeFileName(entry.Title),
				Duration:        entry.Duration,
				DurationString:  durationStr,
				Channel:         channel,
				ViewCount:       entry.ViewCount,
				ThumbnailUrl:    thumbURL,
			})
		}
	}
	return
}

// SaveVideosToCSV saves the list of videos to a CSV file.
func (o *YouTube) SaveVideosToCSV(filename string, videos []*VideoMeta) (err error) {
	var file *os.File
	if file, err = os.Create(filename); err != nil {
		return
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	if err = writer.Write([]string{"VideoID", "Title"}); err != nil {
		return
	}

	for _, record := range videos {
		if err = writer.Write([]string{record.Id, record.Title}); err != nil {
			return
		}
	}

	return
}

// FetchAndSavePlaylist fetches all videos in a playlist and saves them to a CSV file.
func (o *YouTube) FetchAndSavePlaylist(playlistID, filename string) (err error) {
	var videos []*VideoMeta
	if videos, err = o.FetchPlaylistVideos(playlistID); err != nil {
		err = fmt.Errorf("%s", fmt.Sprintf(i18n.T("error_fetching_playlist_videos"), err))
		return
	}

	if err = o.SaveVideosToCSV(filename, videos); err != nil {
		err = fmt.Errorf("%s", fmt.Sprintf(i18n.T("youtube_error_saving_csv"), err))
		return
	}

	fmt.Printf("%s\n", fmt.Sprintf(i18n.T("youtube_playlist_saved_to"), filename))
	return
}

func (o *YouTube) FetchAndPrintPlaylist(playlistID string) (err error) {
	var videos []*VideoMeta
	if videos, err = o.FetchPlaylistVideos(playlistID); err != nil {
		err = fmt.Errorf("%s", fmt.Sprintf(i18n.T("error_fetching_playlist_videos"), err))
		return
	}

	fmt.Printf("%s\n", fmt.Sprintf(i18n.T("youtube_playlist_header"), playlistID))
	fmt.Printf("%s\n", i18n.T("youtube_video_id_title_header"))
	for _, video := range videos {
		fmt.Printf("%s: %s\n", video.Id, video.Title)
	}
	return
}
