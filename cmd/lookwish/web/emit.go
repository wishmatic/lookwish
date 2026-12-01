package web

import (
	"fmt"

	"github.com/wishmatic/lookwish/internal/cli"
)

func emit(deps cli.Deps, asJSON bool, value any, render func() (string, error)) error {
	if asJSON {
		return cli.WriteJSON(deps.Out, value)
	}

	text, err := render()
	if err != nil {
		return err
	}

	_, err = fmt.Fprint(deps.Out, text)

	return err
}
