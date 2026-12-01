package auth

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/wishmatic/lookwish/internal/cli"
)

func NewLogoutCommand(deps cli.Deps) *cobra.Command {
	return &cobra.Command{
		Use:   "logout",
		Short: "Delete the stored NanoGPT credential",
		Args:  cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			return logout(deps)
		},
	}
}

func logout(deps cli.Deps) error {
	store, err := cli.OpenCredentials(deps)
	if err != nil {
		return err
	}

	if err := store.Delete(); err != nil {
		return fmt.Errorf("delete API key: %w", err)
	}

	fmt.Fprintln(deps.Out, "logged out")

	return nil
}
