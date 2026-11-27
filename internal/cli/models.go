package cli

import (
	"fmt"
	"strconv"
	"text/tabwriter"

	"github.com/kilnworkelder/tokcount"
	"github.com/spf13/cobra"
)

func newModelsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "models",
		Short: "List built-in models, encodings, and prices",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			tw := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 4, 2, ' ', 0)
			_, _ = fmt.Fprintln(tw, "model\tencoding\tinput $/1M\toutput $/1M\tnote")
			for _, m := range tokcount.Models() {
				note := m.Note
				if m.Approx {
					if note != "" {
						note = "approximate tokenizer; " + note
					} else {
						note = "approximate tokenizer"
					}
				}
				_, _ = fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\n",
					m.ID, m.Encoding, price(m.InputPerM), price(m.OutputPerM), note)
			}
			return tw.Flush()
		},
	}
}

func newEncodingsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "encodings",
		Short: "List embedded tokenizer encodings",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			tw := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 4, 2, ' ', 0)
			for _, e := range tokcount.Encodings() {
				_, _ = fmt.Fprintf(tw, "%s\t%s\n", e.Name, e.Description)
			}
			return tw.Flush()
		},
	}
}

func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print version information",
		Args:  cobra.NoArgs,
		Run: func(cmd *cobra.Command, _ []string) {
			_, _ = fmt.Fprintf(cmd.OutOrStdout(), "tokcount %s (commit %s, built %s)\n",
				build.Version, build.Commit, build.Date)
		},
	}
}

func price(v float64) string { return strconv.FormatFloat(v, 'f', 2, 64) }
