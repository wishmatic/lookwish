package main

import (
	"cmp"
	"fmt"
	"os"
	"slices"

	"github.com/spf13/cobra"

	"github.com/wishmatic/lookwish/cmd/lookwish/auth"
	"github.com/wishmatic/lookwish/cmd/lookwish/version"
	"github.com/wishmatic/lookwish/cmd/lookwish/web"
	"github.com/wishmatic/lookwish/internal/cli"
)

var rootOrder = []string{"help", "auth", "web", "version"}

func main() {
	if err := newRoot(cli.DefaultDeps()).Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func newRoot(deps cli.Deps) *cobra.Command {
	deps = cli.WithDefaults(deps)

	root := &cobra.Command{
		Use:           "lookwish",
		Short:         "Search, read, map, and crawl the web from the command line",
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	root.SetIn(deps.In)
	root.SetOut(deps.Out)
	root.SetErr(deps.Err)

	root.CompletionOptions.DisableDefaultCmd = true

	root.AddCommand(
		auth.NewCommand(deps),
		web.NewCommand(deps),
		version.NewCommand(deps),
	)

	help := root.HelpFunc()

	root.SetHelpFunc(func(cmd *cobra.Command, args []string) {
		if cmd == root {
			orderRootCommands(root)
		}

		help(cmd, args)
	})

	cli.NormalizeFlagDefaults(root)

	return root
}

func orderRootCommands(root *cobra.Command) {
	commands := root.Commands()

	slices.SortStableFunc(commands, func(a, b *cobra.Command) int {
		return cmp.Compare(rootRank(a.Name()), rootRank(b.Name()))
	})
}

func rootRank(name string) int {
	if index := slices.Index(rootOrder, name); index != -1 {
		return index
	}

	return len(rootOrder)
}
