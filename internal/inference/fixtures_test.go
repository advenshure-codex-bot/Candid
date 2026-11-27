package inference

import "testing"

func TestSelectionValidation(t *testing.T) {
	t.Run("empty selection is valid", func(t *testing.T) {
		picks, err := parseSelections([]byte(`{"selections":[]}`), 10000)
		if err != nil || picks == nil || len(picks) != 0 {
			t.Fatalf("got %v, %v; want empty selections", picks, err)
		}
	})

	for _, tc := range []struct {
		name string
		body string
	}{
		{"malformed response", `{"selections":[`},
		{"null selections", `{"selections":null}`},
		{"missing timestamp", `{"selections":[{"score":0.7,"reason":"test"}]}`},
		{"timestamp at clip end", `{"selections":[{"offset_ms":10000,"score":0.7,"reason":"test"}]}`},
		{"score outside range", `{"selections":[{"offset_ms":0,"score":2,"reason":"test"}]}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := parseSelections([]byte(tc.body), 10000); err == nil {
				t.Fatal("expected a validation error")
			}
		})
	}
}
