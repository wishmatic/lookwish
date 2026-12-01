package auth

import (
	"bytes"
	"strings"
	"testing"

	"github.com/wishmatic/lookwish/internal/cli"
	"github.com/wishmatic/lookwish/internal/credential"
)

type memoryStore struct {
	key     string
	deleted bool
}

func (s *memoryStore) Load() (string, error) {
	if s.key == "" {
		return "", credential.ErrNotFound
	}

	return s.key, nil
}

func (s *memoryStore) Save(key string) error {
	s.key = key

	return nil
}

func (s *memoryStore) Delete() error {
	s.key = ""
	s.deleted = true

	return nil
}

func runLogin(t *testing.T, deps cli.Deps, args ...string) (string, string, error) {
	t.Helper()

	out := &bytes.Buffer{}
	errOut := &bytes.Buffer{}
	deps.Out = out
	deps.Err = errOut

	cmd := NewLoginCommand(deps)
	cmd.SetOut(out)
	cmd.SetErr(errOut)
	cmd.SetArgs(args)
	cmd.SilenceUsage = true
	cmd.SilenceErrors = true

	err := cmd.Execute()

	return out.String(), errOut.String(), err
}

func TestNewLoginCommand(t *testing.T) {
	t.Run("shows help on --help", func(t *testing.T) {
		out, _, err := runLogin(t, cli.Deps{}, "--help")
		if err != nil {
			t.Fatalf("Execute() error: %v", err)
		}

		for _, want := range []string{"Usage:", "Stores the NanoGPT API key"} {
			if !strings.Contains(out, want) {
				t.Errorf("stdout does not contain %q:\n%s", want, out)
			}
		}
	})

	t.Run("rejects arguments", func(t *testing.T) {
		_, _, err := runLogin(t, cli.Deps{}, "nano")
		if err == nil {
			t.Error("Execute() error = nil, want the argument rejected")
		}
	})

	t.Run("stores a trimmed key", func(t *testing.T) {
		store := &memoryStore{}

		out, errOut, err := runLogin(
			t,
			cli.Deps{
				In:          strings.NewReader("  secret-key\n"),
				Credentials: store,
			},
		)
		if err != nil {
			t.Fatalf("Execute() error: %v", err)
		}

		if store.key != "secret-key" {
			t.Errorf("stored key = %q, want secret-key", store.key)
		}

		if !strings.Contains(out, "logged in") {
			t.Errorf("stdout = %q, want a login confirmation", out)
		}

		if strings.Contains(out+errOut, "secret-key") {
			t.Errorf("output leaked the API key: stdout %q, stderr %q", out, errOut)
		}

		if strings.Contains(errOut, "already stored") {
			t.Errorf("stderr = %q, want no replacement warning", errOut)
		}
	})

	t.Run("warns when a credential is already stored", func(t *testing.T) {
		store := &memoryStore{key: "old-key"}

		_, errOut, err := runLogin(
			t,
			cli.Deps{
				In:          strings.NewReader("new-key\n"),
				Credentials: store,
			},
		)
		if err != nil {
			t.Fatalf("Execute() error: %v", err)
		}

		if !strings.Contains(errOut, "already stored") {
			t.Errorf("stderr = %q, want the replacement warning", errOut)
		}

		if store.key != "new-key" {
			t.Errorf("stored key = %q, want the replacement key", store.key)
		}
	})

	t.Run("rejects bad keys", func(t *testing.T) {
		cases := map[string]struct {
			input string
			want  string
		}{
			"an empty key":     {input: "\n", want: "empty"},
			"a multi-line key": {input: "one\ntwo\n", want: "single line"},
		}

		for name, tt := range cases {
			t.Run(name, func(t *testing.T) {
				_, _, err := runLogin(
					t,
					cli.Deps{
						In:          strings.NewReader(tt.input),
						Credentials: &memoryStore{},
					},
				)
				if err == nil || !strings.Contains(err.Error(), tt.want) {
					t.Errorf("Execute() error = %v, want %q", err, tt.want)
				}
			})
		}
	})
}
