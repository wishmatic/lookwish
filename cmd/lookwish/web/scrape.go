package web

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/wishmatic/lookwish/internal/cli"
	"github.com/wishmatic/lookwish/internal/nanogpt"
)

type scrapeOptions struct {
	firecrawl bool
	provider  string
	stealth   bool
	formats   []string
	proxy     string
	json      bool
}

type scrapeOutput struct {
	Results []scrapeResultOutput `json:"results"`
	Summary any                  `json:"summary"`
}

type scrapeResultOutput struct {
	URL      string `json:"url"`
	Success  bool   `json:"success"`
	Title    string `json:"title,omitempty"`
	Content  string `json:"content,omitempty"`
	Markdown string `json:"markdown,omitempty"`
	Error    string `json:"error,omitempty"`
}

func NewScrapeCommand(deps cli.Deps) *cobra.Command {
	var opts scrapeOptions

	cmd := &cobra.Command{
		Use:   "scrape <url...>",
		Short: "Fetch the readable text of web pages",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if opts.firecrawl {
				return runFirecrawlScrape(deps, cmd, args, opts)
			}

			return runScrape(deps, cmd, args, opts)
		},
	}

	flags := cmd.Flags()
	flags.BoolVar(&opts.firecrawl, "firecrawl", false, "scrape one page through Firecrawl")
	flags.StringVar(
		&opts.provider,
		"provider",
		"",
		"auto or linkup; linkup does not support stealth mode",
	)
	flags.BoolVar(
		&opts.stealth,
		"stealth",
		false,
		"route through a stealth proxy at 5x ($0.0075 vs $0.0015) per URL; reserves $0.375 up front, refunded after",
	)
	flags.StringArrayVar(
		&opts.formats,
		"format",
		nil,
		"Firecrawl output format, such as markdown or html",
	)
	flags.StringVar(&opts.proxy, "proxy", "", "Firecrawl proxy tier, basic or stealth")
	flags.Bool("only-main-content", false, "drop navigation, footers, and other boilerplate")
	flags.Bool("only-clean-content", false, "run NanoGPT's extra cleanup pass")
	flags.BoolVar(&opts.json, "json", false, "print JSON instead of text")

	return cmd
}

func runScrape(
	deps cli.Deps, cmd *cobra.Command, urls []string, opts scrapeOptions,
) error {
	if len(urls) > nanogpt.MaxScrapeURLs {
		return fmt.Errorf("web scrape takes 1 to %d URLs, got %d", nanogpt.MaxScrapeURLs, len(urls))
	}

	client, err := cli.NanoClient(deps)
	if err != nil {
		return err
	}

	response, err := client.Scrape(cmd.Context(), nanogpt.ScrapeRequest{
		URLs:        urls,
		Provider:    opts.provider,
		StealthMode: opts.stealth,
	})
	if err != nil {
		return fmt.Errorf("web scrape: %w", err)
	}

	out := newScrapeOutput(response)

	return emit(deps, opts.json, out, func() (string, error) {
		return renderScrape(out)
	})
}

func runFirecrawlScrape(
	deps cli.Deps, cmd *cobra.Command, urls []string, opts scrapeOptions,
) error {
	if len(urls) != 1 {
		return fmt.Errorf("firecrawl scrape takes exactly one URL, got %d", len(urls))
	}

	client, err := cli.NanoClient(deps)
	if err != nil {
		return err
	}

	result, err := client.Firecrawl(cmd.Context(), nanogpt.FirecrawlRequest{
		Operation:        nanogpt.OperationScrape,
		URL:              urls[0],
		Formats:          opts.formats,
		Proxy:            opts.proxy,
		OnlyMainContent:  cli.OptionalBool(cmd, "only-main-content"),
		OnlyCleanContent: cli.OptionalBool(cmd, "only-clean-content"),
	})
	if err != nil {
		return fmt.Errorf("web scrape --firecrawl: %w", err)
	}

	return cli.WriteJSON(deps.Out, result)
}

func newScrapeOutput(response *nanogpt.ScrapeResponse) scrapeOutput {
	results := make([]scrapeResultOutput, 0, len(response.Results))

	for _, result := range response.Results {
		results = append(results, scrapeResultOutput{
			URL:      result.URL,
			Success:  result.Success,
			Title:    result.Title,
			Content:  result.Content,
			Markdown: result.Markdown,
			Error:    result.Error,
		})
	}

	return scrapeOutput{Results: results, Summary: response.Summary}
}

func renderScrape(out scrapeOutput) (string, error) {
	var b strings.Builder

	for index, result := range out.Results {
		if index > 0 {
			b.WriteString("\n")
		}

		fmt.Fprintf(&b, "URL: %s\n", result.URL)
		fmt.Fprintf(&b, "Success: %t\n", result.Success)

		if result.Title != "" {
			fmt.Fprintf(&b, "Title: %s\n", result.Title)
		}

		body := result.Markdown
		label := "Markdown"

		if strings.TrimSpace(body) == "" {
			body = result.Content
			label = "Content"
		}

		if strings.TrimSpace(body) != "" {
			fmt.Fprintf(&b, "%s:\n%s\n", label, body)
		}

		if result.Error != "" {
			fmt.Fprintf(&b, "Error: %s\n", result.Error)
		}
	}

	summary, err := cli.JSONString(out.Summary)
	if err != nil {
		return "", err
	}

	fmt.Fprintf(&b, "Summary:\n%s\n", summary)

	return b.String(), nil
}
