package auth

import (
	"github.com/spf13/cobra"

	"github.com/wishmatic/lookwish/internal/cli"
)

func NewCommand(deps cli.Deps) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "auth",
		Short: "Store, delete, and inspect credentials",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return cmd.Help()
		},
	}

	cmd.AddCommand(
		NewLoginCommand(deps),
		NewLogoutCommand(deps),
		NewStatusCommand(deps),
	)

	return cmd
}
