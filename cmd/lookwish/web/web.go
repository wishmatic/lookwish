package web

import (
	"github.com/spf13/cobra"

	"github.com/wishmatic/lookwish/internal/cli"
)

func NewCommand(deps cli.Deps) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "web",
		Short: "Search, fetch, map, and crawl the web",
	}

	cmd.AddCommand(
		NewSearchCommand(deps),
		NewScrapeCommand(deps),
		NewMapCommand(deps),
		NewCrawlCommand(deps),
		NewYouTubeCommand(deps),
	)

	return cmd
}
