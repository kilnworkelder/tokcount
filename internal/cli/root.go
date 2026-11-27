// Package cli wires the tokcount command to the library.
package cli

import (
	"fmt"
	"io"
	"os"

	"github.com/kilnworkelder/tokcount"
	"github.com/spf13/cobra"
)

// BuildInfo is injected at release time via -ldflags.
type BuildInfo struct {
	Version string
	Commit  string
	Date    string
}

var build = BuildInfo{Version: "dev", Commit: "none", Date: "unknown"}

// SetBuildInfo sets the values printed by the version command.
func SetBuildInfo(b BuildInfo) { build = b }

type options struct {
	model        string
	encoding     string
	text         string
	jsonOut      bool
	cost         bool
	outputTokens int
	inputPrice   float64
	outputPrice  float64
}

// Execute runs the CLI and returns a process exit code.
func Execute() int {
	if err := newRootCmd().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "tokcount:", err)
		return 1
	}
	return 0
}

func newRootCmd() *cobra.Command {
	var opts options
	cmd := &cobra.Command{
		Use:   "tokcount [file ...]",
		Short: "Offline token counts and cost estimates for LLMs",
		Long: "Count tokens without a network call. The tokenizer tables are embedded,\n" +
			"so the binary works offline and on any OS.\n\n" +
			"Input comes from files, from --text, or from stdin when no files are given.",
		Example: "  tokcount README.md\n" +
			"  cat prompt.txt | tokcount --model gpt-4o --cost --output-tokens 500\n" +
			"  tokcount --text \"hello world\" --json\n" +
			"  tokcount models",
		Args:          cobra.ArbitraryArgs,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return run(cmd, args, opts)
		},
	}
	f := cmd.Flags()
	f.StringVar(&opts.model, "model", tokcount.DefaultModel, "model id (see `tokcount models`)")
	f.StringVar(&opts.encoding, "encoding", "", "tokenizer encoding override (see `tokcount encodings`)")
	f.StringVar(&opts.text, "text", "", "count this literal string instead of files")
	f.BoolVar(&opts.jsonOut, "json", false, "emit JSON")
	f.BoolVar(&opts.cost, "cost", false, "include cost estimates")
	f.IntVar(&opts.outputTokens, "output-tokens", 0, "hypothetical completion length for cost estimates")
	f.Float64Var(&opts.inputPrice, "input-price", 0, "override input price in USD per 1M tokens")
	f.Float64Var(&opts.outputPrice, "output-price", 0, "override output price in USD per 1M tokens")

	cmd.AddCommand(newModelsCmd(), newEncodingsCmd(), newVersionCmd())
	return cmd
}

type input struct {
	name string
	data string
}

func run(cmd *cobra.Command, args []string, opts options) error {
	counter, err := tokcount.New(opts.model, opts.encoding)
	if err != nil {
		return err
	}

	costRequested := opts.cost || opts.outputTokens > 0
	var pricing *tokcount.Pricing
	if cmd.Flags().Changed("input-price") || cmd.Flags().Changed("output-price") {
		p := tokcount.Pricing{
			InputPerM:  counter.Model.InputPerM,
			OutputPerM: counter.Model.OutputPerM,
		}
		if cmd.Flags().Changed("input-price") {
			p.InputPerM = opts.inputPrice
		}
		if cmd.Flags().Changed("output-price") {
			p.OutputPerM = opts.outputPrice
		}
		pricing = &p
	}

	inputs, err := collectInputs(cmd, args, opts, cmd.Flags().Changed("text"))
	if err != nil {
		return err
	}
	usages := make([]tokcount.Usage, len(inputs))
	anyCost := false
	for i := range inputs {
		usages[i] = counter.Usage(inputs[i].data, opts.outputTokens, pricing)
		anyCost = anyCost || usages[i].CostKnown
	}
	if costRequested && !anyCost {
		return fmt.Errorf("no pricing for model %q: pass --input-price and --output-price", counter.Model.ID)
	}

	w := cmd.OutOrStdout()
	if opts.jsonOut {
		return writeJSON(w, counter, inputs, usages, costRequested)
	}
	return writeHuman(w, counter, inputs, usages, costRequested)
}

func collectInputs(cmd *cobra.Command, args []string, opts options, textSet bool) ([]input, error) {
	if textSet {
		if len(args) > 0 {
			return nil, fmt.Errorf("--text cannot be combined with files")
		}
		return []input{{name: "<text>", data: opts.text}}, nil
	}
	if len(args) > 0 {
		out := make([]input, 0, len(args))
		stdinUsed := false
		for _, path := range args {
			if path == "-" {
				if stdinUsed {
					return nil, fmt.Errorf("stdin (-) can only be read once")
				}
				stdinUsed = true
				data, err := io.ReadAll(cmd.InOrStdin())
				if err != nil {
					return nil, fmt.Errorf("read stdin: %w", err)
				}
				out = append(out, input{name: "<stdin>", data: string(data)})
				continue
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return nil, err
			}
			out = append(out, input{name: path, data: string(data)})
		}
		return out, nil
	}
	if cmd.InOrStdin() == os.Stdin && stdinIsTerminal() {
		return nil, fmt.Errorf("no input: pass files, --text, or pipe data on stdin")
	}
	data, err := io.ReadAll(cmd.InOrStdin())
	if err != nil {
		return nil, fmt.Errorf("read stdin: %w", err)
	}
	return []input{{name: "<stdin>", data: string(data)}}, nil
}

func stdinIsTerminal() bool {
	fi, err := os.Stdin.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice != 0
}

func approxSuffix(approx bool) string {
	if approx {
		return ", approximate"
	}
	return ""
}
