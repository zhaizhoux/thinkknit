package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/zhaizhoux/thinkknit/internal/think"
)

const version = "0.1.0"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		printUsage(stderr)
		return 2
	}
	switch args[0] {
	case "audit", "check":
		return runAudit(args[1:], stdout, stderr)
	case "demo":
		return runDemo(stdout, stderr)
	case "version", "--version", "-v":
		fmt.Fprintf(stdout, "thinkknit v%s\n", version)
		return 0
	case "help", "-h", "--help":
		printUsage(stdout)
		return 0
	default:
		fmt.Fprintf(stderr, "thinkknit: unknown subcommand %q\n\n", args[0])
		printUsage(stderr)
		return 2
	}
}

func printUsage(w io.Writer) {
	fmt.Fprint(w, `thinkknit — Zero-dep reasoning-model overthinking, <think> leak & CoT-loop auditor

Usage:
  thinkknit audit <traces.jsonl> [flags]
  thinkknit demo
  thinkknit version

Flags for audit:
  --format        table | json | md (default: table)
  --html          optional path to write a zero-CDN SVG reasoning breakdown dashboard
  --max-ratio     maximum reasoning/visible token ratio (default: 8.0)
  --budget-cap    per-call reasoning token budget ceiling (default: 4096)
  --price-per-1m  output/reasoning price per 1M tokens USD (default: 15.0)
  --fail-on       high | medium | low | none (default: high)
`)
}

func splitFlagsAndPositional(args []string, valueFlags map[string]bool) ([]string, []string) {
	var flags, pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			pos = append(pos, args[i+1:]...)
			break
		}
		if strings.HasPrefix(a, "-") && len(a) > 1 {
			flags = append(flags, a)
			if !strings.Contains(a, "=") && valueFlags[a] && i+1 < len(args) {
				i++
				flags = append(flags, args[i])
			}
		} else {
			pos = append(pos, a)
		}
	}
	return flags, pos
}

func runAudit(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("audit", flag.ContinueOnError)
	fs.SetOutput(stderr)
	format := fs.String("format", "table", "output format: table, json, or md")
	htmlPath := fs.String("html", "", "optional path to write zero-CDN SVG HTML dashboard")
	maxRatio := fs.Float64("max-ratio", 8.0, "max reasoning/visible token ratio")
	budgetCap := fs.Int("budget-cap", 4096, "per-call reasoning token budget ceiling")
	price := fs.Float64("price-per-1m", 15.0, "output token price per 1M USD")
	failOn := fs.String("fail-on", "high", "exit non-zero threshold: high, medium, low, or none")

	flagArgs, posArgs := splitFlagsAndPositional(args, map[string]bool{
		"--format": true, "-format": true,
		"--html": true, "-html": true,
		"--max-ratio": true, "-max-ratio": true,
		"--budget-cap": true, "-budget-cap": true,
		"--price-per-1m": true, "-price-per-1m": true,
		"--fail-on": true, "-fail-on": true,
	})
	if err := fs.Parse(flagArgs); err != nil {
		return 2
	}
	if len(posArgs) == 0 {
		fmt.Fprintln(stderr, "thinkknit: missing reasoning trace JSONL path")
		return 2
	}

	recs, err := think.LoadJSONL(posArgs[0])
	if err != nil {
		fmt.Fprintf(stderr, "thinkknit: %v\n", err)
		return 2
	}
	cfg := think.DefaultConfig()
	cfg.MaxReasoningRatio = *maxRatio
	cfg.BudgetCeilingTokens = *budgetCap
	cfg.OutputPricePer1M = *price
	rep := think.Audit(posArgs[0], recs, cfg)

	if *htmlPath != "" {
		if err := os.WriteFile(*htmlPath, []byte(think.FormatHTML(rep)), 0o644); err != nil {
			fmt.Fprintf(stderr, "thinkknit: write html %s: %v\n", *htmlPath, err)
			return 2
		}
	}

	switch strings.ToLower(*format) {
	case "table":
		fmt.Fprint(stdout, think.FormatTable(rep))
	case "md", "markdown":
		fmt.Fprint(stdout, think.FormatMarkdown(rep))
	case "json":
		b, err := think.FormatJSON(rep)
		if err != nil {
			fmt.Fprintf(stderr, "thinkknit: marshal json: %v\n", err)
			return 2
		}
		fmt.Fprintln(stdout, string(b))
	default:
		fmt.Fprintf(stderr, "thinkknit: unsupported format %q\n", *format)
		return 2
	}

	switch strings.ToLower(*failOn) {
	case "none":
		return 0
	case "high":
		if rep.HighCount > 0 {
			return 1
		}
	case "medium":
		if rep.HighCount > 0 || rep.MediumCount > 0 {
			return 1
		}
	case "low":
		if len(rep.Findings) > 0 {
			return 1
		}
	default:
		fmt.Fprintf(stderr, "thinkknit: unsupported --fail-on %q\n", *failOn)
		return 2
	}
	return 0
}

func runDemo(stdout, _ io.Writer) int {
	runaway, tuned := think.DemoDatasets()
	cfg := think.DefaultConfig()

	fmt.Fprintln(stdout, "=== 1) Auditing Runaway Overthinking Trace (`thinkknit audit`) ===")
	fmt.Fprintln(stdout, think.FormatTable(think.Audit("demo/runaway-reasoning.jsonl", runaway, cfg)))

	fmt.Fprintln(stdout, "=== 2) Auditing Budget-Tuned Reasoning Trace (`thinkknit audit`) ===")
	fmt.Fprint(stdout, think.FormatTable(think.Audit("demo/tuned-reasoning.jsonl", tuned, cfg)))
	return 0
}
