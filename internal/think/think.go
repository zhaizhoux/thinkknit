package think

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"regexp"
	"strings"
)

// TraceRecord models one reasoning-model API response (o1/o3/DeepSeek-R1/Claude Extended Thinking/QwQ/Gemini Thinking).
type TraceRecord struct {
	ID               string  `json:"id"`
	Model            string  `json:"model,omitempty"`
	Prompt           string  `json:"prompt,omitempty"`
	ReasoningText    string  `json:"reasoning_text,omitempty"`
	OutputText       string  `json:"output_text,omitempty"`
	ReasoningTokens  int     `json:"reasoning_tokens"`
	OutputTokens     int     `json:"output_tokens"`
	FinishReason     string  `json:"finish_reason,omitempty"` // stop, length, max_tokens
	LatencyMs        float64 `json:"latency_ms,omitempty"`
	OutputPricePer1M float64 `json:"output_price_per_1m,omitempty"`
}

// AuditConfig configures thresholds for TH001-TH007.
type AuditConfig struct {
	MaxReasoningRatio   float64 `json:"max_reasoning_ratio"`   // default 8.0x reasoning/visible output
	MaxBacktracks       int     `json:"max_backtracks"`        // default 4 self-contradiction pivots per response
	MaxReasoningShareP  float64 `json:"max_reasoning_share_p"` // default 75% of total output tokens
	OutputPricePer1M    float64 `json:"output_price_per_1m"`   // default $15.00/1M reasoning+output tokens
	BudgetCeilingTokens int     `json:"budget_ceiling_tokens"` // default 4096 reasoning tokens/call
}

// DefaultConfig returns production thresholds for reasoning-model efficiency & safety.
func DefaultConfig() AuditConfig {
	return AuditConfig{
		MaxReasoningRatio:   8.0,
		MaxBacktracks:       4,
		MaxReasoningShareP:  75.0,
		OutputPricePer1M:    15.0,
		BudgetCeilingTokens: 4096,
	}
}

// RecordSummary captures per-request reasoning diagnostics.
type RecordSummary struct {
	ID              string   `json:"id"`
	ReasoningTokens int      `json:"reasoning_tokens"`
	OutputTokens    int      `json:"output_tokens"`
	Ratio           float64  `json:"reasoning_to_output_ratio"`
	BacktrackCount  int      `json:"backtrack_count"`
	Flags           []string `json:"flags,omitempty"`
}

// Finding represents one reasoning-model efficiency or reliability issue (TH001-TH007).
type Finding struct {
	RuleID     string `json:"rule_id"`
	Kind       string `json:"kind"`
	Severity   string `json:"severity"` // HIGH, MEDIUM, LOW
	RecordID   string `json:"record_id"`
	Detail     string `json:"detail"`
	Suggestion string `json:"suggestion"`
}

// AuditReport aggregates reasoning-vs-answer economics, overthinking tax, and TH001-TH007 findings.
type AuditReport struct {
	Source               string          `json:"source"`
	RecordCount          int             `json:"record_count"`
	TotalReasoningTokens int             `json:"total_reasoning_tokens"`
	TotalOutputTokens    int             `json:"total_output_tokens"`
	ReasoningSharePct    float64         `json:"reasoning_share_pct"`
	AvgReasoningRatio    float64         `json:"avg_reasoning_ratio"`
	EmptyTruncations     int             `json:"empty_truncations"`
	LeakedTagCount       int             `json:"leaked_tag_count"`
	BacktrackLoops       int             `json:"backtrack_loops"`
	OverthinkingCount    int             `json:"overthinking_count"`
	EstCostPer10KUSD     float64         `json:"est_cost_per_10k_usd"`
	OverthinkingTax10K   float64         `json:"overthinking_tax_per_10k_usd"`
	Records              []RecordSummary `json:"records"`
	HighCount            int             `json:"high_count"`
	MediumCount          int             `json:"medium_count"`
	LowCount             int             `json:"low_count"`
	HealthScore          int             `json:"health_score"`
	Grade                string          `json:"grade"`
	Findings             []Finding       `json:"findings"`
}

var (
	reThinkTag  = regexp.MustCompile(`(?is)</?(?:think|thinking|thought|reasoning)>`)
	reBacktrack = regexp.MustCompile(`(?i)\b(wait,|wait a second|wait no|hold on|actually,|on second thought|let me double[- ]check|let me reconsider|hmm,|alternatively,)`)
)

func hasRepetitivePhrase(text string) bool {
	words := strings.Fields(strings.ToLower(text))
	if len(words) < 12 {
		return false
	}
	seen := map[string]int{}
	for i := 0; i <= len(words)-4; i++ {
		g := strings.Join(words[i:i+4], " ")
		seen[g]++
		if seen[g] >= 3 {
			return true
		}
	}
	return false
}

// LoadJSONL reads TraceRecords from a JSONL file.
func LoadJSONL(path string) ([]TraceRecord, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()
	return ParseJSONL(f)
}

// ParseJSONL parses JSONL reasoning-model records from an io.Reader.
func ParseJSONL(r io.Reader) ([]TraceRecord, error) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 8*1024*1024)
	var out []TraceRecord
	lineNo := 0
	for sc.Scan() {
		lineNo++
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "//") {
			continue
		}
		var rec TraceRecord
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			return nil, fmt.Errorf("line %d: %w", lineNo, err)
		}
		if strings.TrimSpace(rec.ID) == "" {
			rec.ID = fmt.Sprintf("tr-%03d", lineNo)
		}
		if rec.ReasoningTokens == 0 && rec.ReasoningText != "" {
			rec.ReasoningTokens = estTokens(rec.ReasoningText)
		}
		if rec.OutputTokens == 0 && rec.OutputText != "" {
			rec.OutputTokens = estTokens(rec.OutputText)
		}
		out = append(out, rec)
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no trace records found")
	}
	return out, nil
}

func estTokens(s string) int {
	w := len(strings.Fields(s))
	if w == 0 && len(s) > 0 {
		return 1
	}
	return int(math.Ceil(float64(w) * 1.3))
}

// Audit analyzes reasoning-model traces for empty truncations, <think> leakage, backtracking loops, and overthinking tax (TH001-TH007).
func Audit(source string, records []TraceRecord, cfg AuditConfig) *AuditReport {
	if cfg.MaxReasoningRatio <= 0 {
		cfg.MaxReasoningRatio = 8.0
	}
	if cfg.MaxBacktracks <= 0 {
		cfg.MaxBacktracks = 4
	}
	if cfg.MaxReasoningShareP <= 0 {
		cfg.MaxReasoningShareP = 75.0
	}
	if cfg.OutputPricePer1M <= 0 {
		cfg.OutputPricePer1M = 15.0
	}
	if cfg.BudgetCeilingTokens <= 0 {
		cfg.BudgetCeilingTokens = 4096
	}

	rep := &AuditReport{
		Source:      source,
		RecordCount: len(records),
	}

	add := func(rule, kind, sev, recID, detail, sug string) {
		rep.Findings = append(rep.Findings, Finding{
			RuleID:     rule,
			Kind:       kind,
			Severity:   sev,
			RecordID:   recID,
			Detail:     detail,
			Suggestion: sug,
		})
		switch sev {
		case "HIGH":
			rep.HighCount++
		case "MEDIUM":
			rep.MediumCount++
		case "LOW":
			rep.LowCount++
		}
	}

	var ratioSum float64
	var excessReasoningTokens int
	var uncappedSpikes int

	for _, r := range records {
		rep.TotalReasoningTokens += r.ReasoningTokens
		rep.TotalOutputTokens += r.OutputTokens

		denom := float64(r.OutputTokens)
		if denom < 1 {
			denom = 1
		}
		ratio := float64(r.ReasoningTokens) / denom
		ratioSum += ratio

		backtracks := len(reBacktrack.FindAllStringIndex(r.ReasoningText, -1))
		rs := RecordSummary{
			ID:              r.ID,
			ReasoningTokens: r.ReasoningTokens,
			OutputTokens:    r.OutputTokens,
			Ratio:           round1(ratio),
			BacktrackCount:  backtracks,
		}

		// TH001: Reasoning budget exhaustion with zero/truncated visible answer
		fin := strings.ToLower(strings.TrimSpace(r.FinishReason))
		if (fin == "length" || fin == "max_tokens") && (r.OutputTokens == 0 || strings.TrimSpace(r.OutputText) == "") && r.ReasoningTokens > 0 {
			rep.EmptyTruncations++
			rs.Flags = append(rs.Flags, "EMPTY_TRUNCATION")
			add("TH001", "REASONING_TRUNCATION_EMPTY", "HIGH", r.ID,
				fmt.Sprintf("Hit finish_reason=%q after spending %d reasoning tokens with 0 visible answer tokens.", fin, r.ReasoningTokens),
				"Raise max_completion_tokens or cap thinking.budget_tokens so final answer space is always reserved.")
		}

		// TH002: Raw <think> / </think> scratchpad leaked into user-facing output_text
		if reThinkTag.MatchString(r.OutputText) {
			rep.LeakedTagCount++
			rs.Flags = append(rs.Flags, "LEAKED_THINK_TAG")
			add("TH002", "LEAKED_THINK_TAGS", "HIGH", r.ID,
				fmt.Sprintf("User-facing output_text leaks raw scratchpad tags (%q).", reThinkTag.FindString(r.OutputText)),
				"Parse/strip `<think>...</think>` blocks on the server before streaming to end users.")
		}

		// TH003: Circular backtracking / self-doubt CoT loop
		if backtracks >= cfg.MaxBacktracks || hasRepetitivePhrase(r.ReasoningText) {
			rep.BacktrackLoops++
			rs.Flags = append(rs.Flags, "BACKTRACK_LOOP")
			add("TH003", "COT_BACKTRACKING_LOOP", "HIGH", r.ID,
				fmt.Sprintf("Reasoning trace contains %d circular backtracking pivots ('Wait,'/'Actually,'/'Let me double-check').", backtracks),
				"Lower reasoning_effort (e.g. medium/low), add temperature/repetition guardrails, or constrain CoT steps.")
		}

		// TH004: Extreme overthinking ratio on short answers
		if r.OutputTokens > 0 && ratio > cfg.MaxReasoningRatio && r.ReasoningTokens >= 300 {
			rep.OverthinkingCount++
			rs.Flags = append(rs.Flags, "OVERTHINKING")
			excess := r.ReasoningTokens - int(float64(r.OutputTokens)*cfg.MaxReasoningRatio)
			if excess > 0 {
				excessReasoningTokens += excess
			}
			add("TH004", "OVERTHINKING_RATIO_BLOAT", "MEDIUM", r.ID,
				fmt.Sprintf("Spent %d reasoning tokens to produce only %d visible tokens (%.1fx > %.1fx ceiling).",
					r.ReasoningTokens, r.OutputTokens, ratio, cfg.MaxReasoningRatio),
				"Route simple classification/extraction prompts to a non-reasoning model or set `reasoning_effort: low`.")
		}

		// TH005: Uncapped single-call reasoning spike above budget ceiling
		if r.ReasoningTokens > cfg.BudgetCeilingTokens {
			uncappedSpikes++
			rs.Flags = append(rs.Flags, "UNCAPPED_SPIKE")
		}

		rep.Records = append(rep.Records, rs)
	}

	totalOutAll := rep.TotalReasoningTokens + rep.TotalOutputTokens
	if totalOutAll > 0 {
		rep.ReasoningSharePct = round1(float64(rep.TotalReasoningTokens) * 100.0 / float64(totalOutAll))
	}
	if rep.RecordCount > 0 {
		rep.AvgReasoningRatio = round1(ratioSum / float64(rep.RecordCount))
		avgAll := float64(totalOutAll) / float64(rep.RecordCount)
		rep.EstCostPer10KUSD = round2((avgAll * 10_000.0 / 1_000_000.0) * cfg.OutputPricePer1M)
		avgExcess := float64(excessReasoningTokens) / float64(rep.RecordCount)
		rep.OverthinkingTax10K = round2((avgExcess * 10_000.0 / 1_000_000.0) * cfg.OutputPricePer1M)
	}

	// TH005 summary finding
	if uncappedSpikes > 0 {
		add("TH005", "UNCAPPED_THINKING_SPIKE", "MEDIUM", "__budget__",
			fmt.Sprintf("%d/%d call(s) exceeded %d reasoning-token budget ceiling.", uncappedSpikes, rep.RecordCount, cfg.BudgetCeilingTokens),
			"Configure explicit `thinking.budget_tokens` or `max_completion_tokens` per route.")
	}

	// TH006: Fleet-wide reasoning share > MaxReasoningShareP
	if rep.RecordCount >= 2 && rep.ReasoningSharePct > cfg.MaxReasoningShareP {
		add("TH006", "REASONING_COST_DOMINANCE", "MEDIUM", "__overall__",
			fmt.Sprintf("Invisible reasoning tokens consume %.1f%% of total output billing (>$%.2f overthinking tax / 10k reqs).",
				rep.ReasoningSharePct, rep.OverthinkingTax10K),
			"Use adaptive reasoning tiers (low/none for easy queries, high only for multi-step coding/math).")
	}

	// TH007: Small trace sample warning
	if rep.RecordCount < 4 {
		add("TH007", "SMALL_TRACE_SAMPLE", "LOW", "__dataset__",
			fmt.Sprintf("Trace contains only %d record(s); analyze >=10 production calls for stable reasoning-budget tuning.", rep.RecordCount),
			"Capture a representative production slice before setting hard thinking budgets.")
	}

	score := 100 - rep.HighCount*22 - rep.MediumCount*12 - rep.LowCount*5
	if score < 0 {
		score = 0
	}
	rep.HealthScore = score
	switch {
	case score >= 90:
		rep.Grade = "A"
	case score >= 80:
		rep.Grade = "B"
	case score >= 70:
		rep.Grade = "C"
	case score >= 55:
		rep.Grade = "D"
	default:
		rep.Grade = "F"
	}
	return rep
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }
func round2(v float64) float64 { return math.Round(v*100) / 100 }

// DemoDatasets returns (1) a runaway overthinking trace and (2) a budget-tuned reasoning trace.
func DemoDatasets() (runaway, tuned []TraceRecord) {
	runaway = []TraceRecord{
		{
			ID: "req-1", Model: "deepseek-r1", FinishReason: "length",
			ReasoningTokens: 6144, OutputTokens: 0,
			ReasoningText: "Wait, let me check step 1. Wait, actually, let me double-check the edge case. Hold on, alternatively maybe I should reconsider.",
			OutputText:    "",
		},
		{
			ID: "req-2", Model: "deepseek-r1", FinishReason: "stop",
			ReasoningTokens: 2400, OutputTokens: 24,
			ReasoningText: "Thinking carefully about classifying sentiment as positive.",
			OutputText:    "<think>checking sentiment</think> Positive.",
		},
		{
			ID: "req-3", Model: "o3-mini", FinishReason: "stop",
			ReasoningTokens: 3200, OutputTokens: 18,
			ReasoningText: "Wait, let me double-check. Actually, wait, hold on, let me reconsider that JSON boolean.",
			OutputText:    `{"eligible": true}`,
		},
		{
			ID: "req-4", Model: "o3-mini", FinishReason: "stop",
			ReasoningTokens: 1850, OutputTokens: 45,
			ReasoningText: "Evaluating simple string split options.",
			OutputText:    "Use strings.Split(s, \",\") in Go.",
		},
	}

	tuned = []TraceRecord{
		{ID: "req-1", Model: "o3-mini", FinishReason: "stop", ReasoningTokens: 420, OutputTokens: 210, ReasoningText: "Plan: verify bounds, check nil pointer, return error.", OutputText: "Add a nil guard before dereferencing the config pointer."},
		{ID: "req-2", Model: "o3-mini", FinishReason: "stop", ReasoningTokens: 120, OutputTokens: 90, ReasoningText: "Classify sentiment directly from user review.", OutputText: "Sentiment: Positive (mentions fast shipping and clear docs)."},
		{ID: "req-3", Model: "o3-mini", FinishReason: "stop", ReasoningTokens: 310, OutputTokens: 180, ReasoningText: "Compare B-tree vs hash index for range predicate.", OutputText: "Use a B-tree index because range scans require ordered keys."},
		{ID: "req-4", Model: "o3-mini", FinishReason: "stop", ReasoningTokens: 260, OutputTokens: 160, ReasoningText: "Outline SQL migration without locking writes.", OutputText: "Create the new column nullable first, backfill in batches, then add NOT NULL."},
	}
	return runaway, tuned
}
