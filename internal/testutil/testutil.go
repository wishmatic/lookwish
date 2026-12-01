package testutil

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/spf13/cobra"

	"github.com/wishmatic/lookwish/internal/nanogpt"
)

type Request struct {
	Method string
	Path   string
	Query  string
	Header http.Header
	Body   []byte
}

func CaptureServer(
	t *testing.T, status int, response string,
) (*httptest.Server, <-chan Request) {
	t.Helper()

	requests := make(chan Request, 16)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("read request body: %v", err)
			http.Error(w, "read body", http.StatusInternalServerError)

			return
		}

		requests <- Request{
			Method: r.Method,
			Path:   r.URL.Path,
			Query:  r.URL.RawQuery,
			Header: r.Header.Clone(),
			Body:   body,
		}

		w.WriteHeader(status)
		_, _ = w.Write([]byte(response))
	}))
	t.Cleanup(server.Close)

	return server, requests
}

func NextRequest(t *testing.T, requests <-chan Request) Request {
	t.Helper()

	select {
	case request := <-requests:
		return request
	default:
		t.Fatal("upstream received no request")

		return Request{}
	}
}

func (r Request) JSONBody(t *testing.T) map[string]any {
	t.Helper()

	var body map[string]any
	if err := json.Unmarshal(r.Body, &body); err != nil {
		t.Fatalf("decode request body %q: %v", r.Body, err)
	}

	return body
}

func NewNanoClient(t *testing.T, baseURL string) *nanogpt.Client {
	t.Helper()

	client, err := nanogpt.New(nanogpt.Config{APIKey: "test-key", BaseURL: baseURL})
	if err != nil {
		t.Fatalf("nanogpt.New() error: %v", err)
	}

	return client
}

func Run(t *testing.T, cmd *cobra.Command, args ...string) error {
	t.Helper()

	cmd.SetArgs(args)
	cmd.SilenceUsage = true
	cmd.SilenceErrors = true

	return cmd.Execute()
}
