package inference

import (
	"embed"
	"encoding/json"
	"fmt"
	"strings"
)

//go:embed fixtures/*.json
var files embed.FS

type Selection struct {
	OffsetMS int64   `json:"offset_ms"`
	Score    float64 `json:"score"`
	Reason   string  `json:"reason"`
}

type Fixture struct {
	Label   string
	ModelID string
	Slug    string
	Picks   []Selection
}

func LoadFixtures(durationMS int64) ([]Fixture, error) {
	fixtures := []Fixture{
		{Label: "Perceptron Mk1.5", ModelID: "perceptron/perceptron-mk1.5", Slug: "perceptron"},
		{Label: "Gemini 3.1 Flash Lite", ModelID: "google/gemini-3.1-flash-lite", Slug: "gemini"},
	}
	for i := range fixtures {
		fixture := &fixtures[i]
		data, err := files.ReadFile("fixtures/" + fixture.Slug + ".json")
		if err != nil {
			return nil, err
		}
		fixture.Picks, err = parseSelections(data, durationMS)
		if err != nil {
			return nil, fmt.Errorf("%s fixture: %w", fixture.Label, err)
		}
	}
	return fixtures, nil
}

func parseSelections(data []byte, durationMS int64) ([]Selection, error) {
	var response struct {
		Selections []struct {
			OffsetMS *int64   `json:"offset_ms"`
			Score    *float64 `json:"score"`
			Reason   string   `json:"reason"`
		} `json:"selections"`
	}
	if err := json.Unmarshal(data, &response); err != nil {
		return nil, fmt.Errorf("decode selections: %w", err)
	}
	if response.Selections == nil || len(response.Selections) > 3 {
		return nil, fmt.Errorf("expected a selections array with at most three picks")
	}
	picks := make([]Selection, 0, len(response.Selections))
	for i, entry := range response.Selections {
		if entry.OffsetMS == nil || *entry.OffsetMS < 0 || *entry.OffsetMS >= durationMS {
			return nil, fmt.Errorf("pick %d has an offset outside [0, %d) ms", i+1, durationMS)
		}
		if entry.Score == nil || *entry.Score < 0 || *entry.Score > 1 {
			return nil, fmt.Errorf("pick %d needs a score from 0 to 1", i+1)
		}
		reason := strings.TrimSpace(entry.Reason)
		if reason == "" {
			return nil, fmt.Errorf("pick %d needs a reason", i+1)
		}
		picks = append(picks, Selection{OffsetMS: *entry.OffsetMS, Score: *entry.Score, Reason: reason})
	}
	return picks, nil
}
