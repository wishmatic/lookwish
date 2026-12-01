package web

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/wishmatic/lookwish/internal/cli"
	"github.com/wishmatic/lookwish/internal/testutil"
)

const youtubeBody = `{
	"transcripts": [
		{"url": "https://www.youtube.com/watch?v=one", "success": true, "title": "A Talk", "transcript": "hello\nthere"},
		{"url": "https://www.youtube.com/watch?v=two", "success": false, "error": "not available"}
	],
	"summary": {"requested": 2, "processed": 2, "successful": 1, "failed": 1, "totalCost": 0.01}
}`

func TestNewYouTubeCommand(t *testing.T) {
	t.Run("prints text", func(t *testing.T) {
		server, requests := testutil.CaptureServer(t, http.StatusOK, youtubeBody)
		deps := cli.Deps{Client: testutil.NewNanoClient(t, server.URL)}

		out, _, err := runCommand(
			t,
			NewYouTubeCommand,
			deps,
			"https://www.youtube.com/watch?v=one",
			"https://www.youtube.com/watch?v=two",
		)
		if err != nil {
			t.Fatalf("Execute() error: %v", err)
		}

		request := testutil.NextRequest(t, requests)
		if request.Path != "/api/youtube-transcribe" {
			t.Errorf("path = %s, want /api/youtube-transcribe", request.Path)
		}

		if got := request.Header.Get("x-api-key"); got != "test-key" {
			t.Errorf("x-api-key = %q, want test-key", got)
		}

		for _, want := range []string{
			"Title: A Talk",
			"hello\nthere",
			"Error: not available",
			"Summary: requested=2 processed=2 successful=1 failed=1 cost=$0.01",
		} {
			if !strings.Contains(out, want) {
				t.Errorf("output does not contain %q:\n%s", want, out)
			}
		}
	})

	t.Run("prints JSON", func(t *testing.T) {
		server, _ := testutil.CaptureServer(t, http.StatusOK, youtubeBody)
		deps := cli.Deps{Client: testutil.NewNanoClient(t, server.URL)}

		out, _, err := runCommand(
			t,
			NewYouTubeCommand,
			deps,
			"https://www.youtube.com/watch?v=one",
			"--json",
		)
		if err != nil {
			t.Fatalf("Execute() error: %v", err)
		}

		var decoded struct {
			Transcripts []struct {
				Title string `json:"title"`
			} `json:"transcripts"`
			Summary struct {
				Requested    int     `json:"requested"`
				TotalCostUSD float64 `json:"total_cost_usd"`
			} `json:"summary"`
		}

		if err := json.Unmarshal([]byte(out), &decoded); err != nil {
			t.Fatalf("decode output %q: %v", out, err)
		}

		if len(decoded.Transcripts) != 2 || decoded.Transcripts[0].Title != "A Talk" {
			t.Errorf("transcripts = %+v, want the fetched transcripts", decoded.Transcripts)
		}

		if decoded.Summary.Requested != 2 || decoded.Summary.TotalCostUSD != 0.01 {
			t.Errorf("summary = %+v, want the requested counts and cost", decoded.Summary)
		}
	})

	t.Run("rejects more than ten URLs", func(t *testing.T) {
		args := []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11"}

		_, _, err := runCommand(t, NewYouTubeCommand, cli.Deps{}, args...)
		if err == nil || !strings.Contains(err.Error(), "1 to 10") {
			t.Errorf("Execute() error = %v, want the URL cap named", err)
		}
	})
}
