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

const searchBody = `{
	"data": [{"title": "Go", "url": "https://go.dev", "content": "the language"}],
	"metadata": {
		"query": "go generics",
		"provider": "linkup",
		"operation": "search",
		"depth": "standard",
		"outputType": "searchResults",
		"timestamp": "2026-10-03T12:00:00Z",
		"cost": 0.005
	}
}`

func TestNewSearchCommand(t *testing.T) {
	t.Run("prints text", func(t *testing.T) {
		server, requests := testutil.CaptureServer(t, http.StatusOK, searchBody)
		deps := cli.Deps{Client: testutil.NewNanoClient(t, server.URL)}

		out, _, err := runCommand(t, NewSearchCommand, deps, "go", "generics")
		if err != nil {
			t.Fatalf("Execute() error: %v", err)
		}

		request := testutil.NextRequest(t, requests)
		if request.Path != "/api/web" {
			t.Errorf("path = %s, want /api/web", request.Path)
		}

		if got := request.Header.Get("x-api-key"); got != "test-key" {
			t.Errorf("x-api-key = %q, want test-key", got)
		}

		body := request.JSONBody(t)
		if body["query"] != "go generics" {
			t.Errorf("query = %v, want the joined arguments", body["query"])
		}

		for _, want := range []string{
			"Provider: linkup",
			"Cost: $0.005",
			"https://go.dev",
		} {
			if !strings.Contains(out, want) {
				t.Errorf("output does not contain %q:\n%s", want, out)
			}
		}
	})

	t.Run("prints JSON", func(t *testing.T) {
		server, _ := testutil.CaptureServer(t, http.StatusOK, searchBody)
		deps := cli.Deps{Client: testutil.NewNanoClient(t, server.URL)}

		out, _, err := runCommand(t, NewSearchCommand, deps, "go generics", "--json")
		if err != nil {
			t.Fatalf("Execute() error: %v", err)
		}

		var decoded struct {
			Query    string  `json:"query"`
			Provider string  `json:"provider"`
			CostUSD  float64 `json:"cost_usd"`
			Data     []struct {
				URL string `json:"url"`
			} `json:"data"`
		}

		if err := json.Unmarshal([]byte(out), &decoded); err != nil {
			t.Fatalf("decode output %q: %v", out, err)
		}

		if decoded.Provider != "linkup" || decoded.CostUSD != 0.005 {
			t.Errorf("decoded = %+v, want the metadata", decoded)
		}

		if len(decoded.Data) != 1 || decoded.Data[0].URL != "https://go.dev" {
			t.Errorf("data = %+v, want the search result", decoded.Data)
		}
	})

	t.Run("rejects a blank query", func(t *testing.T) {
		_, _, err := runCommand(t, NewSearchCommand, cli.Deps{}, " ")
		if err == nil || !strings.Contains(err.Error(), "empty") {
			t.Errorf("Execute() error = %v, want the blank query rejected", err)
		}
	})

	t.Run("help lists every provider", func(t *testing.T) {
		out, _, err := runCommand(t, NewSearchCommand, cli.Deps{}, "--help")
		if err != nil {
			t.Fatalf("Execute() error: %v", err)
		}

		for _, provider := range nanogpt.SearchProviders {
			if !strings.Contains(out, provider) {
				t.Errorf("help output does not mention provider %q:\n%s", provider, out)
			}
		}
	})
}
