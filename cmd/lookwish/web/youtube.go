package web

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/wishmatic/lookwish/internal/cli"
	"github.com/wishmatic/lookwish/internal/nanogpt"
)

type youtubeOptions struct {
	json bool
}

type youtubeOutput struct {
	Transcripts []youtubeTranscriptOutput `json:"transcripts"`
	Summary     youtubeSummaryOutput      `json:"summary"`
}

type youtubeTranscriptOutput struct {
	URL        string `json:"url"`
	Success    bool   `json:"success"`
	Title      string `json:"title,omitempty"`
	Transcript string `json:"transcript,omitempty"`
	Error      string `json:"error,omitempty"`
}

type youtubeSummaryOutput struct {
	Requested    int     `json:"requested"`
	Processed    int     `json:"processed"`
	Successful   int     `json:"successful"`
	Failed       int     `json:"failed"`
	TotalCostUSD float64 `json:"total_cost_usd"`
}

func NewYouTubeCommand(deps cli.Deps) *cobra.Command {
	var opts youtubeOptions

	cmd := &cobra.Command{
		Use:     "youtube <url...>",
		Aliases: []string{"yt"},
		Short:   "Fetch the transcripts of YouTube videos",
		Args:    cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) > nanogpt.MaxTranscribeURLs {
				return fmt.Errorf(
					"web youtube takes 1 to %d URLs, got %d",
					nanogpt.MaxTranscribeURLs,
					len(args),
				)
			}

			client, err := cli.NanoClient(deps)
			if err != nil {
				return err
			}

			transcripts, err := client.TranscribeYouTube(cmd.Context(), args)
			if err != nil {
				return fmt.Errorf("web youtube: %w", err)
			}

			out := newYouTubeOutput(transcripts)

			return emit(deps, opts.json, out, func() (string, error) {
				return renderYouTube(out), nil
			})
		},
	}

	cmd.Flags().BoolVar(&opts.json, "json", false, "print JSON instead of text")

	return cmd
}

func newYouTubeOutput(transcripts *nanogpt.YouTubeTranscripts) youtubeOutput {
	items := make([]youtubeTranscriptOutput, 0, len(transcripts.Transcripts))

	for _, transcript := range transcripts.Transcripts {
		items = append(items, youtubeTranscriptOutput{
			URL:        transcript.URL,
			Success:    transcript.Success,
			Title:      transcript.Title,
			Transcript: transcript.Transcript,
			Error:      transcript.Error,
		})
	}

	summary := transcripts.Summary

	return youtubeOutput{
		Transcripts: items,
		Summary: youtubeSummaryOutput{
			Requested:    summary.Requested,
			Processed:    summary.Processed,
			Successful:   summary.Successful,
			Failed:       summary.Failed,
			TotalCostUSD: summary.TotalCost,
		},
	}
}

func renderYouTube(out youtubeOutput) string {
	var b strings.Builder

	for index, transcript := range out.Transcripts {
		if index > 0 {
			b.WriteString("\n")
		}

		fmt.Fprintf(&b, "URL: %s\n", transcript.URL)
		fmt.Fprintf(&b, "Success: %t\n", transcript.Success)

		if transcript.Title != "" {
			fmt.Fprintf(&b, "Title: %s\n", transcript.Title)
		}

		if transcript.Transcript != "" {
			fmt.Fprintf(&b, "Transcript:\n%s\n", transcript.Transcript)
		}

		if transcript.Error != "" {
			fmt.Fprintf(&b, "Error: %s\n", transcript.Error)
		}
	}

	fmt.Fprintf(
		&b,
		"Summary: requested=%d processed=%d successful=%d failed=%d cost=%s\n",
		out.Summary.Requested,
		out.Summary.Processed,
		out.Summary.Successful,
		out.Summary.Failed,
		cli.FormatUSD(out.Summary.TotalCostUSD),
	)

	return b.String()
}
