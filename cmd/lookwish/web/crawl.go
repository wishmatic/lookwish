package web

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/wishmatic/lookwish/internal/cli"
	"github.com/wishmatic/lookwish/internal/nanogpt"
)

type crawlOptions struct {
	formats           []string
	proxy             string
	sitemap           string
	limit             int
	maxDiscoveryDepth int
	waitForFinish     int
	maxReturnedPages  int
}

func NewCrawlCommand(deps cli.Deps) *cobra.Command {
	var opts crawlOptions

	cmd := &cobra.Command{
		Use:   "crawl <url>",
		Short: "Crawl a site and return the pages Firecrawl scraped",
		Long:  "Crawl a site and return the pages Firecrawl scraped. Prints the Firecrawl response as JSON.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := cli.NanoClient(deps)
			if err != nil {
				return err
			}

			result, err := client.Firecrawl(cmd.Context(), nanogpt.FirecrawlRequest{
				Operation:         nanogpt.OperationCrawl,
				URL:               args[0],
				Formats:           opts.formats,
				Proxy:             opts.proxy,
				OnlyMainContent:   cli.OptionalBool(cmd, "only-main-content"),
				OnlyCleanContent:  cli.OptionalBool(cmd, "only-clean-content"),
				Sitemap:           opts.sitemap,
				Limit:             opts.limit,
				CrawlEntireDomain: cli.OptionalBool(cmd, "crawl-entire-domain"),
				AllowSubdomains:   cli.OptionalBool(cmd, "allow-subdomains"),
				MaxDiscoveryDepth: opts.maxDiscoveryDepth,
				WaitForFinishSecs: opts.waitForFinish,
				MaxReturnedPages:  opts.maxReturnedPages,
			})
			if err != nil {
				return fmt.Errorf("web crawl: %w", err)
			}

			return cli.WriteJSON(deps.Out, result)
		},
	}

	flags := cmd.Flags()
	flags.StringArrayVar(&opts.formats, "format", nil, "output format, such as markdown or html")
	flags.StringVar(&opts.proxy, "proxy", "", "Firecrawl proxy tier, basic or stealth")
	flags.Bool("only-main-content", false, "drop navigation, footers, and other boilerplate")
	flags.Bool("only-clean-content", false, "run NanoGPT's extra cleanup pass")
	flags.StringVar(
		&opts.sitemap,
		"sitemap",
		"",
		"include the sitemap, skip it, or use only the sitemap",
	)
	flags.IntVar(&opts.limit, "limit", 0, "maximum pages to crawl")
	flags.Bool("crawl-entire-domain", false, "follow links across the whole domain")
	flags.Bool("allow-subdomains", false, "also crawl subdomains")
	flags.IntVar(&opts.maxDiscoveryDepth, "max-discovery-depth", 0, "how many link hops to follow")
	flags.IntVar(
		&opts.waitForFinish,
		"wait-for-finish",
		nanogpt.WaitForFinishDefault,
		"seconds to wait for the crawl",
	)
	flags.IntVar(
		&opts.maxReturnedPages,
		"max-returned-pages",
		nanogpt.MaxReturnedPagesDefault,
		"pages to return after the crawl settles",
	)

	return cmd
}
