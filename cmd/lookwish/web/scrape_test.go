package web

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/wishmatic/lookwish/internal/cli"
	"github.com/wishmatic/lookwish/internal/nanogpt"
	"github.com/wishmatic/lookwish/internal/testutil"
)

const scrapeBody = `{
	"results": [
		{
			"url": "https://example.com",
			"success": true,
			"title": "Example",
			"markdown": "# Example"
		},
		{"url": "https://example.org", "success": false, "error": "blocked"}
	],
	"summary": {"stealthModeUsed": false, "successCount": 1}
}`

func TestNewScrapeCommand(t *testing.T) {
	t.Run("prints text", func(t *testing.T) {
		server, requests := testutil.CaptureServer(t, http.StatusOK, scrapeBody)
		deps := cli.Deps{Client: testutil.NewNanoClient(t, server.URL)}

		out, _, err := runCommand(
			t,
			NewScrapeCommand,
			deps,
			"https://example.com",
			"https://example.org",
		)
		if err != nil {
			t.Fatalf("Execute() error: %v", err)
		}

		request := testutil.NextRequest(t, requests)
		if request.Path != "/api/scrape-urls" {
			t.Errorf("path = %s, want /api/scrape-urls", request.Path)
		}

		if got := request.Header.Get("Authorization"); got != "Bearer test-key" {
			t.Errorf("Authorization = %q, want the bearer key", got)
		}

		body := request.JSONBody(t)
		if body["provider"] != "auto" {
			t.Errorf("provider = %v, want auto", body["provider"])
		}

		urls, ok := body["urls"].([]any)
		if !ok || len(urls) != 2 {
			t.Errorf("urls = %#v, want both URLs", body["urls"])
		}

		for _, want := range []string{
			"Title: Example",
			"Markdown:",
			"# Example",
			"Error: blocked",
			"Summary:",
			"stealthModeUsed",
		} {
			if !strings.Contains(out, want) {
				t.Errorf("output does not contain %q:\n%s", want, out)
			}
		}
	})

	t.Run("prints JSON", func(t *testing.T) {
		server, _ := testutil.CaptureServer(t, http.StatusOK, scrapeBody)
		deps := cli.Deps{Client: testutil.NewNanoClient(t, server.URL)}

		out, _, err := runCommand(
			t,
			NewScrapeCommand,
			deps,
			"https://example.com",
			"--json",
		)
		if err != nil {
			t.Fatalf("Execute() error: %v", err)
		}

		var decoded struct {
			Results []struct {
				URL     string `json:"url"`
				Success bool   `json:"success"`
				Title   string `json:"title"`
			} `json:"results"`
			Summary map[string]any `json:"summary"`
		}

		if err := json.Unmarshal([]byte(out), &decoded); err != nil {
			t.Fatalf("decode output %q: %v", out, err)
		}

		if len(decoded.Results) != 2 || decoded.Results[0].Title != "Example" {
			t.Errorf("results = %+v, want the scraped pages", decoded.Results)
		}

		if decoded.Summary["successCount"] != float64(1) {
			t.Errorf("summary = %#v, want the upstream stats", decoded.Summary)
		}
	})

	t.Run("prints the Firecrawl payload as JSON", func(t *testing.T) {
		const body = `{"success": true, "data": {"markdown": "# X"}}`

		server, requests := testutil.CaptureServer(t, http.StatusOK, body)
		deps := cli.Deps{Client: testutil.NewNanoClient(t, server.URL)}

		out, _, err := runCommand(
			t,
			NewScrapeCommand,
			deps,
			"https://example.com",
			"--firecrawl",
			"--only-main-content",
			"--format",
			"markdown",
		)
		if err != nil {
			t.Fatalf("Execute() error: %v", err)
		}

		request := testutil.NextRequest(t, requests)
		if request.Path != "/api/v1/firecrawl" {
			t.Errorf("path = %s, want /api/v1/firecrawl", request.Path)
		}

		requestBody := request.JSONBody(t)
		if requestBody["operation"] != "scrape" {
			t.Errorf("operation = %v, want scrape", requestBody["operation"])
		}

		if requestBody["onlyMainContent"] != true {
			t.Errorf("onlyMainContent = %v, want true", requestBody["onlyMainContent"])
		}

		if !strings.Contains(out, "# X") {
			t.Errorf("output = %q, want the Firecrawl payload", out)
		}
	})

	t.Run("requires exactly one Firecrawl URL", func(t *testing.T) {
		_, _, err := runCommand(
			t,
			NewScrapeCommand,
			cli.Deps{},
			"https://example.com",
			"https://example.org",
			"--firecrawl",
		)
		if err == nil || !strings.Contains(err.Error(), "exactly one") {
			t.Errorf("Execute() error = %v, want the URL count rejected", err)
		}
	})

	t.Run("rejects more than five URLs", func(t *testing.T) {
		_, _, err := runCommand(
			t,
			NewScrapeCommand,
			cli.Deps{},
			"1", "2", "3", "4", "5", "6",
		)
		if err == nil || !strings.Contains(err.Error(), "1 to 5") {
			t.Errorf("Execute() error = %v, want the URL cap named", err)
		}
	})

	t.Run("help lists every provider", func(t *testing.T) {
		out, _, err := runCommand(t, NewScrapeCommand, cli.Deps{}, "--help")
		if err != nil {
			t.Fatalf("Execute() error: %v", err)
		}

		for _, provider := range nanogpt.ScrapeProviders {
			if !strings.Contains(out, provider) {
				t.Errorf("help output does not mention provider %q:\n%s", provider, out)
			}
		}
	})
}
