package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/wishmatic/lookwish/internal/cli"
)

func runRoot(t *testing.T, deps cli.Deps, args ...string) (string, string, error) {
	t.Helper()

	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)

	out := &bytes.Buffer{}
	errOut := &bytes.Buffer{}
	deps.Out = out
	deps.Err = errOut

	root := newRoot(deps)
	root.SetArgs(args)

	err := root.Execute()

	return out.String(), errOut.String(), err
}

func TestNewRoot(t *testing.T) {
	t.Run("lists the commands", func(t *testing.T) {
		out, _, err := runRoot(t, cli.Deps{}, "help")
		if err != nil {
			t.Fatalf("Execute() error: %v", err)
		}

		for _, command := range []string{"auth", "web", "version", "help"} {
			if !strings.Contains(out, command) {
				t.Errorf("help output does not mention %q:\n%s", command, out)
			}
		}

		for _, removed := range []string{"  serve ", "  mcp ", "  gen "} {
			if strings.Contains(out, removed) {
				t.Errorf("help output still mentions removed command %q:\n%s", removed, out)
			}
		}
	})

	t.Run("shows a subcommand usage", func(t *testing.T) {
		out, _, err := runRoot(t, cli.Deps{}, "help", "auth", "login")
		if err != nil {
			t.Fatalf("Execute() error: %v", err)
		}

		if !strings.Contains(out, "lookwish auth login") {
			t.Errorf("help output = %q, want the login usage", out)
		}
	})

	t.Run("orders the root commands", func(t *testing.T) {
		out, _, err := runRoot(t, cli.Deps{}, "help")
		if err != nil {
			t.Fatalf("Execute() error: %v", err)
		}

		positions := map[string]int{
			"help":    strings.Index(out, "\n  help "),
			"auth":    strings.Index(out, "\n  auth "),
			"web":     strings.Index(out, "\n  web "),
			"version": strings.Index(out, "\n  version "),
		}

		for name, position := range positions {
			if position < 0 {
				t.Fatalf("help output is missing %q:\n%s", name, out)
			}
		}

		if positions["help"] > positions["auth"] {
			t.Errorf("help is not the first command:\n%s", out)
		}

		if positions["web"] > positions["version"] {
			t.Errorf("web is not above version:\n%s", out)
		}
	})
}
