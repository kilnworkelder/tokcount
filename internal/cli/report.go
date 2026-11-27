package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/kilnworkelder/tokcount"
)

type fileReport struct {
	Name         string   `json:"name"`
	Tokens       int      `json:"tokens"`
	Chars        int      `json:"chars"`
	Bytes        int      `json:"bytes"`
	InputCostUSD *float64 `json:"input_cost_usd,omitempty"`
}

type costReport struct {
	InputUSD     float64 `json:"input_usd"`
	OutputUSD    float64 `json:"output_usd"`
	TotalUSD     float64 `json:"total_usd"`
	OutputTokens int     `json:"output_tokens"`
}

type report struct {
	Model       string       `json:"model"`
	Encoding    string       `json:"encoding"`
	Approximate bool         `json:"approximate"`
	Files       []fileReport `json:"files"`
	TotalTokens int          `json:"total_tokens"`
	TotalChars  int          `json:"total_chars"`
	TotalBytes  int          `json:"total_bytes"`
	Cost        *costReport  `json:"cost,omitempty"`
}

func writeJSON(w io.Writer, c *tokcount.Counter, inputs []input, usages []tokcount.Usage, withCost bool) error {
	r := report{
		Model:       c.Model.ID,
		Encoding:    c.Encoding,
		Approximate: c.Approx,
		Files:       make([]fileReport, len(inputs)),
	}
	var costInput, costOutput, costTotal float64
	for i, u := range usages {
		fr := fileReport{
			Name:   inputs[i].name,
			Tokens: u.Tokens,
			Chars:  u.Chars,
			Bytes:  u.Bytes,
		}
		if withCost {
			v := u.InputCostUSD
			fr.InputCostUSD = &v
		}
		r.Files[i] = fr
		r.TotalTokens += u.Tokens
		r.TotalChars += u.Chars
		r.TotalBytes += u.Bytes
		costInput += u.InputCostUSD
		costOutput += u.OutputCostUSD
		costTotal += u.TotalCostUSD
	}
	if withCost {
		outputTokens := 0
		if len(usages) > 0 {
			outputTokens = usages[0].OutputTokens * len(usages)
		}
		r.Cost = &costReport{
			InputUSD:     costInput,
			OutputUSD:    costOutput,
			TotalUSD:     costTotal,
			OutputTokens: outputTokens,
		}
	}
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(r)
}

func writeHuman(w io.Writer, c *tokcount.Counter, inputs []input, usages []tokcount.Usage, withCost bool) error {
	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)

	if len(inputs) == 1 {
		u := usages[0]
		_, _ = fmt.Fprintf(tw, "%s: %s tokens, %s chars, %s bytes\n",
			inputs[0].name, commas(u.Tokens), commas(u.Chars), commas(u.Bytes))
		_, _ = fmt.Fprintf(tw, "model: %s (%s%s)\n", c.Model.ID, c.Encoding, approxSuffix(c.Approx))
		if withCost {
			_, _ = fmt.Fprintf(tw, "input cost: %s\n", money(u.InputCostUSD))
			if u.OutputTokens > 0 {
				_, _ = fmt.Fprintf(tw, "output cost (%s tokens): %s\n", commas(u.OutputTokens), money(u.OutputCostUSD))
			}
			_, _ = fmt.Fprintf(tw, "total cost: %s\n", money(u.TotalCostUSD))
		}
		return tw.Flush()
	}

	var total tokcount.Usage
	for _, u := range usages {
		total.Tokens += u.Tokens
		total.Chars += u.Chars
		total.Bytes += u.Bytes
		total.InputCostUSD += u.InputCostUSD
		total.OutputCostUSD += u.OutputCostUSD
		total.TotalCostUSD += u.TotalCostUSD
	}
	if withCost {
		_, _ = fmt.Fprintln(tw, "file\ttokens\tchars\tbytes\tinput cost")
	} else {
		_, _ = fmt.Fprintln(tw, "file\ttokens\tchars\tbytes")
	}
	for i, u := range usages {
		if withCost {
			_, _ = fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\n", inputs[i].name,
				commas(u.Tokens), commas(u.Chars), commas(u.Bytes), money(u.InputCostUSD))
		} else {
			_, _ = fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", inputs[i].name,
				commas(u.Tokens), commas(u.Chars), commas(u.Bytes))
		}
	}
	if withCost {
		_, _ = fmt.Fprintf(tw, "total\t%s\t%s\t%s\t%s\n",
			commas(total.Tokens), commas(total.Chars), commas(total.Bytes), money(total.InputCostUSD))
	} else {
		_, _ = fmt.Fprintf(tw, "total\t%s\t%s\t%s\n",
			commas(total.Tokens), commas(total.Chars), commas(total.Bytes))
	}
	if err := tw.Flush(); err != nil {
		return err
	}
	if withCost && total.OutputTokens > 0 {
		_, _ = fmt.Fprintf(w, "output cost (%s tokens): %s\n", commas(total.OutputTokens), money(total.OutputCostUSD))
		_, _ = fmt.Fprintf(w, "total with output: %s\n", money(total.TotalCostUSD))
	}
	return nil
}

// commas formats an integer with thousands separators.
func commas(n int) string {
	s := strconv.Itoa(n)
	neg := strings.HasPrefix(s, "-")
	if neg {
		s = s[1:]
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteByte(s[i])
	}
	if neg {
		return "-" + b.String()
	}
	return b.String()
}

// money renders USD amounts without noisy trailing zeros.
func money(v float64) string {
	if v == 0 {
		return "$0"
	}
	if v > 0 && v < 0.000001 {
		return "<$0.000001"
	}
	s := strconv.FormatFloat(v, 'f', 6, 64)
	s = strings.TrimRight(s, "0")
	s = strings.TrimRight(s, ".")
	return "$" + s
}
