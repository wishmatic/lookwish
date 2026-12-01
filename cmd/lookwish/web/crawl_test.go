package web

import (
	"net/http"
	"strings"
	"testing"

	"github.com/wishmatic/lookwish/internal/cli"
	"github.com/wishmatic/lookwish/internal/testutil"
)

const crawlBody = `{"success": true, "data": [{"markdown": "# A"}]}`

func TestNewCrawlCommand(t *testing.T) {
	t.Run("sends the flags", func(t *testing.T) {
		server, requests := testutil.CaptureServer(t, http.StatusOK, crawlBody)
		deps := cli.Deps{Client: testutil.NewNanoClient(t, server.URL)}

		out, _, err := runCommand(
			t,
			NewCrawlCommand,
			deps,
			"https://example.com",
			"--format", "markdown",
			"--proxy", "basic",
			"--only-main-content",
			"--only-clean-content",
			"--sitemap", "include",
			"--limit", "10",
			"--crawl-entire-domain",
			"--allow-subdomains",
			"--max-discovery-depth", "2",
			"--wait-for-finish", "45",
			"--max-returned-pages", "5",
		)
		if err != nil {
			t.Fatalf("Execute() error: %v", err)
		}

		request := testutil.NextRequest(t, requests)
		if request.Path != "/api/v1/firecrawl" {
			t.Errorf("path = %s, want /api/v1/firecrawl", request.Path)
		}

		body := request.JSONBody(t)

		want := map[string]any{
			"operation":         "crawl",
			"url":               "https://example.com",
			"proxy":             "basic",
			"onlyMainContent":   true,
			"onlyCleanContent":  true,
			"sitemap":           "include",
			"limit":             float64(10),
			"crawlEntireDomain": true,
			"allowSubdomains":   true,
			"maxDiscoveryDepth": float64(2),
			"waitForFinishSecs": float64(45),
			"maxReturnedPages":  float64(5),
		}

		for key, value := range want {
			if body[key] != value {
				t.Errorf("body[%q] = %v, want %v", key, body[key], value)
			}
		}

		formats, ok := body["formats"].([]any)
		if !ok || len(formats) != 1 || formats[0] != "markdown" {
			t.Errorf("formats = %#v, want [markdown]", body["formats"])
		}

		if !strings.Contains(out, "# A") {
			t.Errorf("output = %q, want the crawled page", out)
		}
	})

	t.Run("sends the defaults", func(t *testing.T) {
		server, requests := testutil.CaptureServer(t, http.StatusOK, crawlBody)
		deps := cli.Deps{Client: testutil.NewNanoClient(t, server.URL)}

		if _, _, err := runCommand(
			t,
			NewCrawlCommand,
			deps,
			"https://example.com",
		); err != nil {
			t.Fatalf("Execute() error: %v", err)
		}

		body := testutil.NextRequest(t, requests).JSONBody(t)

		if body["waitForFinishSecs"] != float64(120) {
			t.Errorf("waitForFinishSecs = %v, want 120", body["waitForFinishSecs"])
		}

		if body["maxReturnedPages"] != float64(25) {
			t.Errorf("maxReturnedPages = %v, want 25", body["maxReturnedPages"])
		}

		for _, unset := range []string{
			"onlyMainContent",
			"onlyCleanContent",
			"crawlEntireDomain",
			"allowSubdomains",
			"formats",
			"proxy",
			"sitemap",
			"limit",
			"maxDiscoveryDepth",
		} {
			if value, ok := body[unset]; ok {
				t.Errorf("body[%q] = %v, want it omitted", unset, value)
			}
		}
	})
}
