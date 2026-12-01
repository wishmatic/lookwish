package auth

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/wishmatic/lookwish/internal/cli"
	"github.com/wishmatic/lookwish/internal/credential"
)

type storeOpener func() (credential.Store, error)

func NewStatusCommand(deps cli.Deps) *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Report whether a NanoGPT credential is stored",
		Args:  cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			return runStatus(deps, func() (credential.Store, error) {
				return cli.OpenCredentials(deps)
			})
		},
	}
}

func runStatus(deps cli.Deps, open storeOpener) error {
	status, err := fetchStatus(open)
	if err != nil {
		return err
	}

	_, err = fmt.Fprintln(deps.Out, status)

	return err
}

func fetchStatus(open storeOpener) (string, error) {
	store, err := open()
	if err != nil {
		return "", err
	}

	if _, err := store.Load(); err != nil {
		if errors.Is(err, credential.ErrNotFound) {
			return "not logged in", nil
		}

		return "", err
	}

	return "logged in", nil
}
