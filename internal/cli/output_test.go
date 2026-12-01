package cli

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestWriteJSON(t *testing.T) {
	t.Run("writes the encoded value", func(t *testing.T) {
		out := &bytes.Buffer{}

		if err := WriteJSON(out, map[string]int{"count": 2}); err != nil {
			t.Fatalf("WriteJSON() error: %v", err)
		}

		var decoded map[string]int
		if err := json.Unmarshal(out.Bytes(), &decoded); err != nil {
			t.Fatalf("decode output %q: %v", out.String(), err)
		}

		if decoded["count"] != 2 {
			t.Errorf("count = %d, want 2", decoded["count"])
		}
	})
}

func TestJSONString(t *testing.T) {
	t.Run("renders indented JSON", func(t *testing.T) {
		text, err := JSONString([]string{"a", "b"})
		if err != nil {
			t.Fatalf("JSONString() error: %v", err)
		}

		if !strings.Contains(text, "\"a\"") || !strings.Contains(text, "\n") {
			t.Errorf("JSONString() = %q, want indented JSON", text)
		}
	})
}

func TestFormatUSD(t *testing.T) {
	cases := map[string]struct {
		amount float64
		want   string
	}{
		"a whole amount":   {amount: 1, want: "$1"},
		"a decimal amount": {amount: 0.125, want: "$0.125"},
		"zero":             {amount: 0, want: "$0"},
	}

	for name, tt := range cases {
		t.Run(name, func(t *testing.T) {
			if got := FormatUSD(tt.amount); got != tt.want {
				t.Errorf("FormatUSD(%v) = %q, want %q", tt.amount, got, tt.want)
			}
		})
	}
}
