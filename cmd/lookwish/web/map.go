package web

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/wishmatic/lookwish/internal/cli"
	"github.com/wishmatic/lookwish/internal/nanogpt"
)

type mapOptions struct {
	sitemap string
	limit   int
}

func NewMapCommand(deps cli.Deps) *cobra.Command {
	var opts mapOptions

	cmd := &cobra.Command{
		Use:   "map <url>",
		Short: "List the URLs Firecrawl can discover on a site",
		Long:  "List the URLs Firecrawl can discover on a site. Prints the Firecrawl response as JSON.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := cli.NanoClient(deps)
			if err != nil {
				return err
			}

			result, err := client.Firecrawl(cmd.Context(), nanogpt.FirecrawlRequest{
				Operation: nanogpt.OperationMap,
				URL:       args[0],
				Sitemap:   opts.sitemap,
				Limit:     opts.limit,
			})
			if err != nil {
				return fmt.Errorf("web map: %w", err)
			}

			return cli.WriteJSON(deps.Out, result)
		},
	}

	flags := cmd.Flags()
	flags.StringVar(
		&opts.sitemap,
		"sitemap",
		"",
		"include the sitemap, skip it, or use only the sitemap",
	)
	flags.IntVar(&opts.limit, "limit", 0, "maximum URLs to return")

	return cmd
}
