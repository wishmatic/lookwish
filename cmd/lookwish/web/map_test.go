package web

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/wishmatic/lookwish/internal/cli"
	"github.com/wishmatic/lookwish/internal/testutil"
)

const mapBody = `{"success": true, "links": ["https://example.com/a", "https://example.com/b"]}`

func TestNewMapCommand(t *testing.T) {
	t.Run("prints the payload", func(t *testing.T) {
		server, requests := testutil.CaptureServer(t, http.StatusOK, mapBody)
		deps := cli.Deps{Client: testutil.NewNanoClient(t, server.URL)}

		out, _, err := runCommand(
			t,
			NewMapCommand,
			deps,
			"https://example.com",
			"--sitemap",
			"include",
			"--limit",
			"5",
		)
		if err != nil {
			t.Fatalf("Execute() error: %v", err)
		}

		request := testutil.NextRequest(t, requests)
		if request.Path != "/api/v1/firecrawl" {
			t.Errorf("path = %s, want /api/v1/firecrawl", request.Path)
		}

		body := request.JSONBody(t)
		if body["operation"] != "map" {
			t.Errorf("operation = %v, want map", body["operation"])
		}

		if body["url"] != "https://example.com" {
			t.Errorf("url = %v, want the argument", body["url"])
		}

		if body["sitemap"] != "include" {
			t.Errorf("sitemap = %v, want include", body["sitemap"])
		}

		if body["limit"] != float64(5) {
			t.Errorf("limit = %v, want 5", body["limit"])
		}

		var decoded struct {
			Links []string `json:"links"`
		}

		if err := json.Unmarshal([]byte(out), &decoded); err != nil {
			t.Fatalf("decode output %q: %v", out, err)
		}

		if len(decoded.Links) != 2 || decoded.Links[0] != "https://example.com/a" {
			t.Errorf("links = %v, want the discovered URLs", decoded.Links)
		}
	})

	t.Run("requires exactly one URL", func(t *testing.T) {
		_, _, err := runCommand(t, NewMapCommand, cli.Deps{})
		if err == nil || !strings.Contains(err.Error(), "accepts 1 arg") {
			t.Errorf("Execute() error = %v, want the missing argument rejected", err)
		}
	})
}
