package think

import (
	"encoding/json"
	"fmt"
	"html"
	"strings"
)

// FormatTable renders a crisp terminal reasoning-model efficiency & loop audit summary.
func FormatTable(r *AuditReport) string {
	var b strings.Builder
	fmt.Fprintf(&b, "thinkknit — Zero-Dep Reasoning-Model Overthinking & CoT-Loop Auditor\n")
	fmt.Fprintf(&b, "=====================================================================\n")
	fmt.Fprintf(&b, "Trace        : %s (%d calls | %d reasoning tok / %d visible tok)\n",
		r.Source, r.RecordCount, r.TotalReasoningTokens, r.TotalOutputTokens)
	fmt.Fprintf(&b, "Economics    : ReasoningShare=%.1f%% | AvgRatio=%.1fx | Cost/10k=$%.2f (Tax=$%.2f)\n",
		r.ReasoningSharePct, r.AvgReasoningRatio, r.EstCostPer10KUSD, r.OverthinkingTax10K)
	fmt.Fprintf(&b, "Anomalies    : EmptyTrunc=%d | LeakedTags=%d | BacktrackLoops=%d | Overthink=%d\n",
		r.EmptyTruncations, r.LeakedTagCount, r.BacktrackLoops, r.OverthinkingCount)
	fmt.Fprintf(&b, "Health Score : %d/100 (Grade %s) | HIGH=%d MEDIUM=%d LOW=%d\n",
		r.HealthScore, r.Grade, r.HighCount, r.MediumCount, r.LowCount)

	if len(r.Findings) == 0 {
		b.WriteString("\nPASS — reasoning budgets, answer ratios, tag hygiene, and CoT stability are healthy.\n")
		return b.String()
	}

	b.WriteString("\nFindings\n---------------------------------------------------------------------\n")
	for _, f := range r.Findings {
		fmt.Fprintf(&b, "  [%-6s] %-5s %-26s rec=%s\n", f.Severity, f.RuleID, f.Kind, f.RecordID)
		fmt.Fprintf(&b, "          %s\n", f.Detail)
		fmt.Fprintf(&b, "          Fix: %s\n", f.Suggestion)
	}
	return b.String()
}

// FormatMarkdown renders a GitHub PR Markdown reasoning-efficiency report.
func FormatMarkdown(r *AuditReport) string {
	var b strings.Builder
	fmt.Fprintf(&b, "## thinkknit Reasoning-Budget Report — `%s`\n\n", r.Source)
	fmt.Fprintf(&b, "**Health Score:** `%d/100 (Grade %s)` | **Reasoning Share:** `%.1f%%` | **Overthinking Tax:** `$%.2f / 10k reqs`\n\n",
		r.HealthScore, r.Grade, r.ReasoningSharePct, r.OverthinkingTax10K)
	if len(r.Findings) == 0 {
		b.WriteString("> **PASS** — Reasoning token budgets are well-calibrated.\n")
		return b.String()
	}
	b.WriteString("| Rule | Severity | Record | Detail |\n|---|---|---|---|\n")
	for _, f := range r.Findings {
		fmt.Fprintf(&b, "| `%s` | **%s** | `%s` | %s |\n", f.RuleID, f.Severity, f.RecordID, f.Detail)
	}
	return b.String()
}

// FormatHTML renders a zero-CDN inline SVG reasoning-vs-visible token breakdown dashboard.
func FormatHTML(r *AuditReport) string {
	var b strings.Builder
	b.WriteString(`<!doctype html><html lang="en"><head><meta charset="utf-8"><title>thinkknit Reasoning Dashboard</title><style>`)
	b.WriteString(`body{font-family:system-ui,-apple-system,sans-serif;background:#0f172a;color:#e2e8f0;margin:0;padding:24px}`)
	b.WriteString(`.wrap{max-width:960px;margin:0 auto}.cards{display:grid;grid-template-columns:repeat(4,1fr);gap:12px;margin:16px 0}`)
	b.WriteString(`.card{background:#1e293b;border-radius:10px;padding:14px;border:1px solid #334155}.k{font-size:12px;color:#94a3b8;text-transform:uppercase}.v{font-size:22px;font-weight:700;margin-top:4px}`)
	b.WriteString(`.panel{background:#1e293b;border-radius:10px;padding:16px;margin-top:16px;border:1px solid #334155}table{width:100%;border-collapse:collapse;font-size:13px}th,td{padding:8px;border-bottom:1px solid #334155;text-align:left}`)
	b.WriteString(`</style></head><body><div class="wrap">`)
	fmt.Fprintf(&b, `<h1>thinkknit Reasoning Dashboard — %s</h1>`, html.EscapeString(r.Source))
	b.WriteString(`<div class="cards">`)
	fmt.Fprintf(&b, `<div class="card"><div class="k">Health Score</div><div class="v">%d/100 (%s)</div></div>`, r.HealthScore, html.EscapeString(r.Grade))
	fmt.Fprintf(&b, `<div class="card"><div class="k">Reasoning Share</div><div class="v">%.1f%%</div></div>`, r.ReasoningSharePct)
	fmt.Fprintf(&b, `<div class="card"><div class="k">Avg Ratio</div><div class="v">%.1fx</div></div>`, r.AvgReasoningRatio)
	fmt.Fprintf(&b, `<div class="card"><div class="k">Overthink Tax/10k</div><div class="v">$%.2f</div></div>`, r.OverthinkingTax10K)
	b.WriteString(`</div>`)

	maxTot := 1
	for _, rec := range r.Records {
		if t := rec.ReasoningTokens + rec.OutputTokens; t > maxTot {
			maxTot = t
		}
	}
	barH := 30
	svgH := len(r.Records)*barH + 40
	if svgH < 80 {
		svgH = 80
	}
	b.WriteString(`<div class="panel"><h2>Per-Request Reasoning (Amber) vs Visible Output (Green) Tokens (Zero-CDN SVG)</h2>`)
	fmt.Fprintf(&b, `<svg viewBox="0 0 760 %d" width="100%%" role="img" aria-label="Reasoning token breakdown">`, svgH)
	for i, rec := range r.Records {
		y := 16 + i*barH
		rW := int(float64(rec.ReasoningTokens) / float64(maxTot) * 420.0)
		oW := int(float64(rec.OutputTokens) / float64(maxTot) * 420.0)
		fmt.Fprintf(&b, `<text x="8" y="%d" fill="#cbd5e1" font-size="12">%s</text>`, y+14, html.EscapeString(rec.ID))
		fmt.Fprintf(&b, `<rect x="95" y="%d" width="420" height="16" rx="4" fill="#0f172a"/>`, y)
		if rW > 0 {
			fmt.Fprintf(&b, `<rect x="95" y="%d" width="%d" height="16" rx="4" fill="#f59e0b"/>`, y, rW)
		}
		if oW > 0 {
			fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="16" rx="4" fill="#22c55e"/>`, 95+rW, y, oW)
		}
		fmt.Fprintf(&b, `<text x="528" y="%d" fill="#e2e8f0" font-size="12">%d think / %d out (%.1fx)</text>`,
			y+14, rec.ReasoningTokens, rec.OutputTokens, rec.Ratio)
	}
	b.WriteString(`</svg></div>`)

	b.WriteString(`<div class="panel"><h2>Findings</h2>`)
	if len(r.Findings) == 0 {
		b.WriteString(`<p>PASS — Reasoning token budgets are healthy.</p>`)
	} else {
		b.WriteString(`<table><thead><tr><th>Rule</th><th>Severity</th><th>Record</th><th>Detail</th></tr></thead><tbody>`)
		for _, f := range r.Findings {
			fmt.Fprintf(&b, `<tr><td><code>%s</code></td><td><strong>%s</strong></td><td><code>%s</code></td><td>%s</td></tr>`,
				html.EscapeString(f.RuleID), html.EscapeString(f.Severity), html.EscapeString(f.RecordID), html.EscapeString(f.Detail))
		}
		b.WriteString(`</tbody></table>`)
	}
	b.WriteString(`</div></div></body></html>`)
	return b.String()
}

// FormatJSON marshals any struct to indented JSON.
func FormatJSON(v any) ([]byte, error) {
	return json.MarshalIndent(v, "", "  ")
}
