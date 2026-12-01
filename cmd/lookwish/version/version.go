package version

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/wishmatic/lookwish/internal/cli"
	buildversion "github.com/wishmatic/lookwish/internal/version"
)

func NewCommand(deps cli.Deps) *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the lookwish version",
		Args:  cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			_, err := fmt.Fprintln(deps.Out, buildversion.String())

			return err
		},
	}
}
