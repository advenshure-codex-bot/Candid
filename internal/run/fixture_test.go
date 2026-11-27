package run

import (
	"context"
	"encoding/json"
	"image"
	"image/jpeg"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"candid/internal/media"
)

func TestFixtureRun(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	root := t.TempDir()
	rubricPath := filepath.Join("..", "..", "skills", "candid-selection", "SKILL.md")
	gallery, err := Fixture(ctx, root, rubricPath)
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Dir(gallery)

	var m manifest
	if err := json.Unmarshal(readArtifact(t, dir, "manifest.json"), &m); err != nil {
		t.Fatal(err)
	}
	if m.Mode != "fixture" || m.StartMS != 2000 || m.ClipInfo.Duration != 10000 ||
		m.ClipInfo.Width != 270 || m.ClipInfo.Height != 480 || len(m.Models) != 2 {
		t.Fatalf("unexpected manifest: %+v", m)
	}
	page := string(readArtifact(t, dir, "index.html"))
	expectedModels := []string{"Perceptron Mk1.5", "Gemini 3.1 Flash Lite"}
	expectedFrames := [][]struct {
		requestedMS int64
		extractedUS int64
		channelsOn  [3]bool
	}{
		{{3000, 3000000, [3]bool{true, false, true}}, {6200, 6200000, [3]bool{true, true, false}}},
		{{6200, 6200000, [3]bool{true, true, false}}, {9531, 9533333, [3]bool{false, true, true}}},
	}
	for i, result := range m.Models {
		if result.Label != expectedModels[i] || !strings.Contains(page, result.Label) || len(result.Frames) != 2 {
			t.Fatalf("unexpected gallery model: %+v", result)
		}
		for j, pick := range result.Frames {
			want := expectedFrames[i][j]
			if pick.RequestedMS != want.requestedMS || pick.FrameUS != want.extractedUS {
				t.Fatalf("%s timestamps = %d ms, %d µs; want %d ms, %d µs",
					pick.Path, pick.RequestedMS, pick.FrameUS, want.requestedMS, want.extractedUS)
			}
			if !strings.Contains(page, `src="`+pick.Path+`"`) {
				t.Fatalf("gallery does not reference %s", pick.Path)
			}
			img := readJPEG(t, filepath.Join(dir, pick.Path), 540, 960)
			checkPixel(t, img, 270, 480, want.channelsOn)
			checkPixel(t, img, 50, 910, [3]bool{false, true, false})
		}
	}

	sourceProbe := probeMedia(t, ctx, filepath.Join(dir, m.Source))
	for _, property := range []string{"codec_type=audio", "rotation=90", "candid-synthetic-sentinel"} {
		if !strings.Contains(sourceProbe, property) {
			t.Fatalf("synthetic source should exercise %s: %s", property, sourceProbe)
		}
	}
	clip := filepath.Join(dir, m.Clip)
	clipProbe := probeMedia(t, ctx, clip)
	if !strings.Contains(clipProbe, "duration=10.000000") {
		t.Fatalf("unexpected clip duration: %s", clipProbe)
	}
	for _, property := range []string{"codec_type=audio", "rotation=", "candid-synthetic-sentinel"} {
		if strings.Contains(clipProbe, property) {
			t.Fatalf("clip retained %s: %s", property, clipProbe)
		}
	}
	// The marker appears on a single frame. Seeing it one second into the
	// derivative proves the clip starts two seconds into the source.
	previewFrame := filepath.Join(root, "preview.jpg")
	actual, err := media.ExtractFrame(ctx, clip, previewFrame, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if actual != time.Second {
		t.Fatalf("preview frame timestamp = %s, want 1s", actual)
	}
	img := readJPEG(t, previewFrame, 270, 480)
	checkPixel(t, img, 135, 240, [3]bool{true, false, true})
	checkPixel(t, img, 25, 455, [3]bool{false, true, false})
}

func readArtifact(t *testing.T, dir, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func probeMedia(t *testing.T, ctx context.Context, path string) string {
	t.Helper()
	out, err := exec.CommandContext(ctx, "ffprobe", "-v", "error",
		"-show_entries", "format=duration:format_tags=comment:stream=codec_type:stream_side_data=rotation",
		"-of", "compact", path).CombinedOutput()
	if err != nil {
		t.Fatalf("ffprobe %s: %v: %s", path, err, out)
	}
	return string(out)
}

func readJPEG(t *testing.T, path string, width, height int) image.Image {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, err := jpeg.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Dx() != width || img.Bounds().Dy() != height {
		t.Fatalf("%s dimensions = %v, want %dx%d", path, img.Bounds(), width, height)
	}
	return img
}

func checkPixel(t *testing.T, img image.Image, x, y int, want [3]bool) {
	t.Helper()
	r, g, b, _ := img.At(x, y).RGBA()
	channels := [3]uint32{r >> 8, g >> 8, b >> 8}
	for i, channel := range channels {
		if (want[i] && channel < 180) || (!want[i] && channel > 80) {
			t.Fatalf("pixel (%d, %d) = %v, want color channels on %v", x, y, channels, want)
		}
	}
}
