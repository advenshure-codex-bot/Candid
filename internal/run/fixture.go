package run

import (
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"os"
	"path/filepath"
	"time"

	"candid/internal/inference"
	"candid/internal/media"
)

const (
	windowStart = 2 * time.Second
	windowSize  = 10 * time.Second
)

type frame struct {
	inference.Selection
	RequestedMS int64  `json:"requested_source_ms"`
	FrameUS     int64  `json:"extracted_source_us"`
	Path        string `json:"path"`
}

type model struct {
	Label   string  `json:"label"`
	ModelID string  `json:"model_id"`
	Frames  []frame `json:"frames"`
}

type manifest struct {
	Mode         string         `json:"mode"`
	Source       string         `json:"source"`
	StartMS      int64          `json:"start_ms"`
	Clip         string         `json:"clip"`
	ClipInfo     media.ClipInfo `json:"clip_info"`
	ClipSHA256   string         `json:"clip_sha256"`
	RubricSHA256 string         `json:"rubric_sha256"`
	Models       []model        `json:"models"`
}

// Fixture prepares one synthetic clip, applies the two canned responses, and
// returns the gallery path. Each invocation gets its own output directory.
func Fixture(ctx context.Context, runsDir, rubricPath string) (string, error) {
	fixtures, err := inference.LoadFixtures(windowSize.Milliseconds())
	if err != nil {
		return "", err
	}
	rubricHash, err := fileSHA256(rubricPath)
	if err != nil {
		return "", fmt.Errorf("read rubric: %w", err)
	}
	if err := os.MkdirAll(runsDir, 0o700); err != nil {
		return "", err
	}
	dir, err := os.MkdirTemp(runsDir, "fixture-")
	if err != nil {
		return "", err
	}
	complete := false
	defer func() {
		if !complete {
			os.RemoveAll(dir)
		}
	}()

	m := manifest{
		Mode: "fixture", Source: "source.mp4", Clip: "clip.mp4",
		StartMS: windowStart.Milliseconds(), RubricSHA256: rubricHash,
	}
	source := filepath.Join(dir, m.Source)
	if err := media.GenerateSource(ctx, source); err != nil {
		return "", fmt.Errorf("generate synthetic source: %w", err)
	}
	clip := filepath.Join(dir, m.Clip)
	m.ClipInfo, err = media.PrepareClip(ctx, source, clip, windowStart, windowSize)
	if err != nil {
		return "", fmt.Errorf("prepare clip: %w", err)
	}
	m.ClipSHA256, err = fileSHA256(clip)
	if err != nil {
		return "", err
	}

	for _, fixture := range fixtures {
		result := model{Label: fixture.Label, ModelID: fixture.ModelID, Frames: make([]frame, 0, len(fixture.Picks))}
		for i, pick := range fixture.Picks {
			name := fmt.Sprintf("%s-%d.jpg", fixture.Slug, i+1)
			requested := windowStart + time.Duration(pick.OffsetMS)*time.Millisecond
			actual, err := media.ExtractFrame(ctx, source, filepath.Join(dir, name), requested)
			if err != nil {
				return "", fmt.Errorf("extract %s pick %d: %w", fixture.Label, i+1, err)
			}
			result.Frames = append(result.Frames, frame{
				Selection: pick, RequestedMS: requested.Milliseconds(), FrameUS: actual.Microseconds(), Path: name,
			})
		}
		m.Models = append(m.Models, result)
	}

	if err := ctx.Err(); err != nil {
		return "", err
	}
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(dir, "manifest.json"), append(data, '\n'), 0o600); err != nil {
		return "", err
	}
	gallery := filepath.Join(dir, "index.html")
	if err := renderGallery(gallery, m); err != nil {
		return "", err
	}
	complete = true
	return gallery, nil
}

func fileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

//go:embed gallery.html
var galleryHTML string

var galleryTemplate = template.Must(template.New("gallery").Funcs(template.FuncMap{
	"seconds": func(us int64) string { return fmt.Sprintf("%.3f", float64(us)/1e6) },
}).Parse(galleryHTML))

func renderGallery(path string, m manifest) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	err = galleryTemplate.Execute(f, m)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	return closeErr
}
