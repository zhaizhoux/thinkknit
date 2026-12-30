package think

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAuditRunawayAndTunedTraces(t *testing.T) {
	runaway, tuned := DemoDatasets()
	cfg := DefaultConfig()

	// 1) Runaway reasoning trace triggers TH001-TH006
	repBad := Audit("demo/runaway.jsonl", runaway, cfg)
	got := map[string]bool{}
	for _, f := range repBad.Findings {
		got[f.RuleID] = true
	}
	for _, want := range []string{"TH001", "TH002", "TH003", "TH004", "TH005", "TH006"} {
		if !got[want] {
			t.Errorf("expected rule %s to trigger, findings=%+v", want, repBad.Findings)
		}
	}
	if repBad.Grade != "F" || repBad.EmptyTruncations != 1 || repBad.LeakedTagCount != 1 {
		t.Errorf("unexpected runaway summary: grade=%s trunc=%d leak=%d", repBad.Grade, repBad.EmptyTruncations, repBad.LeakedTagCount)
	}
	if !strings.Contains(FormatTable(repBad), "TH001") || !strings.Contains(FormatMarkdown(repBad), "`TH002`") {
		t.Errorf("missing expected output markers")
	}
	htmlOut := FormatHTML(repBad)
	if !strings.Contains(htmlOut, "<svg") || strings.Contains(htmlOut, "http://") || strings.Contains(htmlOut, "https://") {
		t.Errorf("HTML must include zero-CDN inline SVG")
	}

	// 2) Tuned trace passes 100/100 Grade A
	repGood := Audit("demo/tuned.jsonl", tuned, cfg)
	if len(repGood.Findings) != 0 || repGood.HealthScore != 100 || repGood.Grade != "A" {
		t.Fatalf("expected 100/100 Grade A, got score=%d findings=%+v", repGood.HealthScore, repGood.Findings)
	}
	if !strings.Contains(FormatTable(repGood), "PASS") || !strings.Contains(FormatMarkdown(repGood), "**PASS**") || !strings.Contains(FormatHTML(repGood), "PASS") {
		t.Errorf("expected PASS across renderers")
	}

	// 3) Small trace triggers TH007
	repSmall := Audit("tiny.jsonl", tuned[:2], AuditConfig{})
	foundTH007 := false
	for _, f := range repSmall.Findings {
		if f.RuleID == "TH007" {
			foundTH007 = true
		}
	}
	if !foundTH007 {
		t.Errorf("expected TH007 on 2-record trace")
	}
}

func TestLoadJSONLAndErrors(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "trace.jsonl")
	raw := "# comment\n{\"reasoning_text\":\"step one then two\",\"output_text\":\"Done.\"}\n"
	if err := os.WriteFile(p, []byte(raw), 0o644); err != nil {
		t.Fatal(err)
	}
	recs, err := LoadJSONL(p)
	if err != nil || len(recs) != 1 || recs[0].ReasoningTokens == 0 || recs[0].OutputTokens == 0 {
		t.Fatalf("LoadJSONL unexpected: %+v err=%v", recs, err)
	}
	if js, err := FormatJSON(recs); err != nil || !strings.Contains(string(js), "Done.") {
		t.Errorf("FormatJSON error: %v", err)
	}
	if _, err := LoadJSONL("/nonexistent/trace.jsonl"); err == nil {
		t.Error("expected missing file error")
	}
	if _, err := ParseJSONL(strings.NewReader("  \n")); err == nil {
		t.Error("expected empty error")
	}
	if _, err := ParseJSONL(strings.NewReader("{bad\n")); err == nil {
		t.Error("expected parse error")
	}
}
