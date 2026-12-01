package web

import (
	"bytes"
	"testing"

	"github.com/spf13/cobra"

	"github.com/wishmatic/lookwish/internal/cli"
)

func runCommand(
	t *testing.T,
	build func(cli.Deps) *cobra.Command,
	deps cli.Deps,
	args ...string,
) (string, string, error) {
	t.Helper()

	out := &bytes.Buffer{}
	errOut := &bytes.Buffer{}
	deps.Out = out
	deps.Err = errOut

	cmd := build(deps)
	cmd.SetOut(out)
	cmd.SetErr(errOut)
	cmd.SetArgs(args)
	cmd.SilenceUsage = true
	cmd.SilenceErrors = true

	err := cmd.Execute()

	return out.String(), errOut.String(), err
}
