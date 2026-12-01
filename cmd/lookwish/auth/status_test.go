package auth

import (
	"bytes"
	"strings"
	"testing"

	"github.com/wishmatic/lookwish/internal/cli"
	"github.com/wishmatic/lookwish/internal/credential"
)

func TestRunStatus(t *testing.T) {
	cases := map[string]struct {
		store *memoryStore
		want  string
	}{
		"a stored credential":  {store: &memoryStore{key: "secret"}, want: "logged in"},
		"no stored credential": {store: &memoryStore{}, want: "not logged in"},
	}

	for name, tt := range cases {
		t.Run(name, func(t *testing.T) {
			out := &bytes.Buffer{}
			deps := cli.Deps{Out: out}

			err := runStatus(deps, func() (credential.Store, error) {
				return tt.store, nil
			})
			if err != nil {
				t.Fatalf("runStatus() error: %v", err)
			}

			if got := strings.TrimSpace(out.String()); got != tt.want {
				t.Errorf("output = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestNewStatusCommand(t *testing.T) {
	t.Run("reports the stored login", func(t *testing.T) {
		out := &bytes.Buffer{}
		deps := cli.Deps{
			Out:         out,
			Err:         &bytes.Buffer{},
			Credentials: &memoryStore{key: "secret"},
		}

		cmd := NewStatusCommand(deps)
		cmd.SetOut(out)
		cmd.SetErr(deps.Err)
		cmd.SetArgs(nil)

		if err := cmd.Execute(); err != nil {
			t.Fatalf("Execute() error: %v", err)
		}

		if !strings.Contains(out.String(), "logged in") {
			t.Errorf("output = %q, want the stored login reported", out)
		}
	})
}
