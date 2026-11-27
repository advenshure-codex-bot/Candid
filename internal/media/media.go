package media

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	ClipWidth  = 270
	ClipHeight = 480

	clipCRF = "23"
)

// GenerateSource produces 12 seconds of video with a display rotation, audio,
// and a comment. The colored markers identify the orientation and test frames.
func GenerateSource(ctx context.Context, output string) error {
	unrotated := filepath.Join(filepath.Dir(output), "unrotated.mp4")
	defer os.Remove(unrotated)

	markers := strings.Join([]string{
		"drawbox=x=20:y=20:w=60:h=60:color=lime:t=fill",
		"drawbox=x=430:y=220:w=100:h=100:color=magenta:t=fill:enable='eq(n,90)'",
		"drawbox=x=430:y=220:w=100:h=100:color=yellow:t=fill:enable='eq(n,186)'",
		"drawbox=x=430:y=220:w=100:h=100:color=cyan:t=fill:enable='eq(n,286)'",
	}, ",")
	if _, err := command(ctx, "ffmpeg", "-nostdin", "-hide_banner", "-v", "error",
		"-f", "lavfi", "-i", "testsrc2=size=960x540:rate=30:duration=12",
		"-f", "lavfi", "-i", "sine=frequency=440:duration=12", "-vf", markers,
		"-c:v", "libx264", "-preset", "ultrafast", "-crf", "18", "-pix_fmt", "yuv420p",
		"-c:a", "aac", unrotated); err != nil {
		return err
	}
	_, err := command(ctx, "ffmpeg", "-nostdin", "-hide_banner", "-v", "error",
		"-display_rotation", "90", "-i", unrotated, "-map", "0", "-c", "copy",
		"-metadata", "comment=candid-synthetic-sentinel", output)
	return err
}

type ClipInfo struct {
	Width    int    `json:"width"`
	Height   int    `json:"height"`
	Codec    string `json:"codec"`
	CRF      string `json:"crf"`
	PixFmt   string `json:"pixel_format"`
	Duration int64  `json:"duration_ms"`
}

// PrepareClip normalizes display orientation before downscaling and verifies
// that the derivative contains just the expected video stream.
func PrepareClip(ctx context.Context, source, output string, start, duration time.Duration) (ClipInfo, error) {
	var info ClipInfo
	_, err := command(ctx, "ffmpeg", "-nostdin", "-hide_banner", "-v", "error",
		"-ss", seconds(start), "-i", source, "-t", seconds(duration),
		"-map", "0:v:0", "-an", "-sn", "-dn",
		"-map_metadata", "-1", "-map_metadata:s:v", "-1", "-map_chapters", "-1",
		"-vf", fmt.Sprintf("scale=-2:%d", ClipHeight), "-c:v", "libx264",
		"-preset", "veryfast", "-crf", clipCRF, "-pix_fmt", "yuv420p", "-movflags", "+faststart", output)
	if err != nil {
		return info, err
	}
	probe, err := inspect(ctx, output)
	if err != nil {
		return info, err
	}
	actualDuration, err := time.ParseDuration(probe.Format.Duration + "s")
	if err != nil {
		return info, fmt.Errorf("read clip duration: %w", err)
	}
	if actualDuration != duration || len(probe.Streams) != 1 {
		return info, fmt.Errorf("clip has duration %s and %d streams, want %s and one video stream",
			actualDuration, len(probe.Streams), duration)
	}
	stream := probe.Streams[0]
	if stream.Type != "video" || stream.Codec != "h264" || stream.Width != ClipWidth || stream.Height != ClipHeight {
		return info, fmt.Errorf("unexpected clip stream: %+v", stream)
	}
	for _, sideData := range stream.SideData {
		if sideData.Rotation != 0 {
			return info, fmt.Errorf("clip still has %v degrees of display rotation", sideData.Rotation)
		}
	}
	return ClipInfo{
		Width: stream.Width, Height: stream.Height, Codec: stream.Codec,
		CRF: clipCRF, PixFmt: stream.PixFmt, Duration: actualDuration.Milliseconds(),
	}, nil
}

// ExtractFrame writes the first frame at or after the requested source time.
// The synthetic source starts at time zero. Preserve its timestamps through
// the seek so the returned time identifies the actual decoded frame.
func ExtractFrame(ctx context.Context, source, output string, at time.Duration) (time.Duration, error) {
	log, err := command(ctx, "ffmpeg", "-nostdin", "-hide_banner", "-loglevel", "info",
		"-copyts", "-ss", seconds(at), "-i", source, "-map", "0:v:0",
		"-vf", "trim=end_frame=1,showinfo", "-frames:v", "1", "-q:v", "2", "-update", "1", output)
	if err != nil {
		return 0, err
	}
	match := framePTS.FindSubmatch(log)
	if match == nil {
		return 0, fmt.Errorf("no decoded frame at or after %s", at)
	}
	actual, err := time.ParseDuration(string(match[1]) + "s")
	if err != nil {
		return 0, fmt.Errorf("read extracted frame time: %w", err)
	}
	fi, err := os.Stat(output)
	if err != nil {
		return 0, fmt.Errorf("inspect extracted frame: %w", err)
	}
	if fi.Size() == 0 {
		return 0, fmt.Errorf("extracted frame is empty at %s", actual)
	}
	return actual, nil
}

var framePTS = regexp.MustCompile(`(?m)^\[Parsed_showinfo_[^\n]*?\bpts_time:([0-9]+(?:\.[0-9]+)?)\s`)

type streamInfo struct {
	Type     string `json:"codec_type"`
	Codec    string `json:"codec_name"`
	PixFmt   string `json:"pix_fmt"`
	Width    int    `json:"width"`
	Height   int    `json:"height"`
	SideData []struct {
		Rotation float64 `json:"rotation"`
	} `json:"side_data_list"`
}

type probeInfo struct {
	Streams []streamInfo `json:"streams"`
	Format  struct {
		Duration string `json:"duration"`
	} `json:"format"`
}

func inspect(ctx context.Context, path string) (probeInfo, error) {
	var info probeInfo
	b, err := command(ctx, "ffprobe", "-v", "error", "-of", "json", "-show_entries",
		"format=duration:stream=codec_type,codec_name,pix_fmt,width,height:stream_side_data=rotation", path)
	if err != nil {
		return info, err
	}
	if err := json.Unmarshal(b, &info); err != nil {
		return info, fmt.Errorf("decode ffprobe result: %w", err)
	}
	return info, nil
}

func seconds(d time.Duration) string {
	return strconv.FormatFloat(d.Seconds(), 'f', 6, 64)
}

func command(ctx context.Context, name string, args ...string) ([]byte, error) {
	b, err := exec.CommandContext(ctx, name, args...).CombinedOutput()
	if ctx.Err() != nil {
		return nil, fmt.Errorf("%s: %w", name, ctx.Err())
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w: %s", name, err, strings.TrimSpace(string(b)))
	}
	return b, nil
}
