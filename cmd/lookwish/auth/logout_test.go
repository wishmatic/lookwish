package auth

import (
	"bytes"
	"strings"
	"testing"

	"github.com/wishmatic/lookwish/internal/cli"
)

func runLogout(t *testing.T, deps cli.Deps, args ...string) (string, error) {
	t.Helper()

	out := &bytes.Buffer{}
	deps.Out = out
	deps.Err = &bytes.Buffer{}

	cmd := NewLogoutCommand(deps)
	cmd.SetOut(out)
	cmd.SetErr(deps.Err)
	cmd.SetArgs(args)
	cmd.SilenceUsage = true
	cmd.SilenceErrors = true

	err := cmd.Execute()

	return out.String(), err
}

func TestNewLogoutCommand(t *testing.T) {
	t.Run("deletes the stored key", func(t *testing.T) {
		store := &memoryStore{key: "secret"}

		out, err := runLogout(t, cli.Deps{Credentials: store})
		if err != nil {
			t.Fatalf("Execute() error: %v", err)
		}

		if !store.deleted || store.key != "" {
			t.Errorf("store = %+v, want the key deleted", store)
		}

		if !strings.Contains(out, "logged out") {
			t.Errorf("stdout = %q, want a logout confirmation", out)
		}
	})

	t.Run("shows help on --help", func(t *testing.T) {
		out, err := runLogout(t, cli.Deps{}, "--help")
		if err != nil {
			t.Fatalf("Execute() error: %v", err)
		}

		if !strings.Contains(out, "Delete the stored NanoGPT credential") {
			t.Errorf("stdout = %q, want the logout description", out)
		}
	})

	t.Run("rejects arguments", func(t *testing.T) {
		_, err := runLogout(t, cli.Deps{}, "nano")
		if err == nil {
			t.Error("Execute() error = nil, want the argument rejected")
		}
	})
}
