package auth

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/wishmatic/lookwish/internal/cli"
	"github.com/wishmatic/lookwish/internal/credential"
)

const maxAPIKeyBytes = 4096

func NewLoginCommand(deps cli.Deps) *cobra.Command {
	return &cobra.Command{
		Use:   "login",
		Short: "Store the NanoGPT API key",
		Long:  "Stores the NanoGPT API key in the OS keyring/pass/or a file.",
		Args:  cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			return loginProvider(deps)
		},
	}
}

func loginProvider(deps cli.Deps) error {
	warnAboutStorage(deps)

	store, err := cli.OpenCredentials(deps)
	if err != nil {
		return err
	}

	warnAboutStored(deps, store)

	key, err := readAPIKey(deps)
	if err != nil {
		return err
	}

	if err := store.Save(key); err != nil {
		return fmt.Errorf("store API key: %w", err)
	}

	fmt.Fprintln(deps.Out, "logged in")

	return nil
}

func warnAboutStored(deps cli.Deps, store credential.Store) {
	if _, err := store.Load(); err != nil {
		return
	}

	fmt.Fprintln(
		deps.Err,
		"warning: a NanoGPT credential is already stored; it will be replaced",
	)
}

func warnAboutStorage(deps cli.Deps) {
	if deps.Credentials != nil {
		return
	}

	if warning := credential.StorageWarning(); warning != "" {
		fmt.Fprintln(deps.Err, warning)
	}
}

func readAPIKey(deps cli.Deps) (string, error) {
	if file, ok := deps.In.(*os.File); ok && term.IsTerminal(int(file.Fd())) {
		return readAPIKeyFromTerminal(deps, file)
	}

	return readAPIKeyFromReader(deps.In)
}

func readAPIKeyFromTerminal(deps cli.Deps, file *os.File) (string, error) {
	fmt.Fprint(deps.Err, keyPrompt())

	key, err := term.ReadPassword(int(file.Fd()))
	fmt.Fprintln(deps.Err)

	if err != nil {
		return "", fmt.Errorf("read API key: %w", err)
	}

	return normalizeAPIKey(key)
}

func readAPIKeyFromReader(r io.Reader) (string, error) {
	data, err := io.ReadAll(io.LimitReader(r, maxAPIKeyBytes+1))
	if err != nil {
		return "", fmt.Errorf("read API key: %w", err)
	}

	if len(data) > maxAPIKeyBytes {
		return "", fmt.Errorf("API key is longer than %d bytes", maxAPIKeyBytes)
	}

	return normalizeAPIKey(data)
}

func normalizeAPIKey(data []byte) (string, error) {
	key := strings.TrimSpace(string(data))
	if key == "" {
		return "", credential.ErrEmptyKey
	}

	if strings.ContainsAny(key, "\r\n") {
		return "", errors.New("API key must be a single line")
	}

	return key, nil
}

func keyPrompt() string {
	return "NanoGPT API key: "
}
