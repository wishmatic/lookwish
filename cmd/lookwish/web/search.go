package web

import (
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/wishmatic/lookwish/internal/cli"
	"github.com/wishmatic/lookwish/internal/nanogpt"
)

type searchOptions struct {
	provider   string
	depth      string
	outputType string
	json       bool
}

type searchOutput struct {
	Query      string  `json:"query"`
	Provider   string  `json:"provider"`
	Operation  string  `json:"operation"`
	Depth      string  `json:"depth"`
	OutputType string  `json:"output_type"`
	Timestamp  string  `json:"timestamp"`
	CostUSD    float64 `json:"cost_usd"`
	Data       any     `json:"data"`
}

func NewSearchCommand(deps cli.Deps) *cobra.Command {
	var opts searchOptions

	cmd := &cobra.Command{
		Use:   "search <query...>",
		Short: "Search the web through NanoGPT's providers",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			query := strings.TrimSpace(strings.Join(args, " "))
			if query == "" {
				return errors.New("search query is empty")
			}

			client, err := cli.NanoClient(deps)
			if err != nil {
				return err
			}

			response, err := client.Search(cmd.Context(), nanogpt.SearchRequest{
				Query:      query,
				Provider:   opts.provider,
				Depth:      opts.depth,
				OutputType: opts.outputType,
			})
			if err != nil {
				return fmt.Errorf("web search: %w", err)
			}

			out := newSearchOutput(response)

			return emit(deps, opts.json, out, func() (string, error) {
				return renderSearch(out)
			})
		},
	}

	flags := cmd.Flags()
	flags.StringVar(
		&opts.provider,
		"provider",
		"",
		"search provider: "+strings.Join(nanogpt.SearchProviders, ", ")+
			"; defaults to "+nanogpt.SearchProviderDefault,
	)
	flags.StringVar(&opts.depth, "depth", "", "search depth, standard unless deepened")
	flags.StringVar(
		&opts.outputType,
		"output-type",
		"",
		"searchResults, sourcedAnswer, or structured",
	)
	flags.BoolVar(&opts.json, "json", false, "print JSON instead of text")

	return cmd
}

func newSearchOutput(response *nanogpt.SearchResponse) searchOutput {
	meta := response.Metadata

	return searchOutput{
		Query:      meta.Query,
		Provider:   meta.Provider,
		Operation:  meta.Operation,
		Depth:      meta.Depth,
		OutputType: meta.OutputType,
		Timestamp:  meta.Timestamp,
		CostUSD:    meta.CostUSD,
		Data:       response.Data,
	}
}

func renderSearch(out searchOutput) (string, error) {
	var b strings.Builder

	fmt.Fprintf(&b, "Query: %s\n", out.Query)
	fmt.Fprintf(&b, "Provider: %s\n", out.Provider)
	fmt.Fprintf(&b, "Operation: %s\n", out.Operation)
	fmt.Fprintf(&b, "Depth: %s\n", out.Depth)
	fmt.Fprintf(&b, "Output type: %s\n", out.OutputType)
	fmt.Fprintf(&b, "Timestamp: %s\n", out.Timestamp)
	fmt.Fprintf(&b, "Cost: %s\n", cli.FormatUSD(out.CostUSD))

	data, err := cli.JSONString(out.Data)
	if err != nil {
		return "", err
	}

	b.WriteString("Data:\n")
	b.WriteString(data)
	b.WriteString("\n")

	return b.String(), nil
}
