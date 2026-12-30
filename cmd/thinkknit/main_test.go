package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zhaizhoux/thinkknit/internal/think"
)

func TestCLIDemoAuditFormatsAndHTML(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := run([]string{"version"}, &out, &errBuf); code != 0 || !strings.Contains(out.String(), "thinkknit v") {
		t.Fatalf("version failed: code=%d", code)
	}
	out.Reset()
	if code := run([]string{"--help"}, &out, &errBuf); code != 0 || !strings.Contains(out.String(), "thinkknit audit") {
		t.Fatalf("help failed: code=%d", code)
	}
	out.Reset()
	if code := run([]string{"demo"}, &out, &errBuf); code != 0 {
		t.Fatalf("demo failed: code=%d err=%q", code, errBuf.String())
	}
	for _, want := range []string{"TH001", "TH002", "TH003", "TH004", "TH005", "TH006", "100/100 (Grade A)"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("demo missing %q:\n%s", want, out.String())
		}
	}

	dir := t.TempDir()
	runaway, tuned := think.DemoDatasets()
	write := func(name string, rows []think.TraceRecord) string {
		p := filepath.Join(dir, name)
		var lines []string
		for _, r := range rows {
			b, _ := json.Marshal(r)
			lines = append(lines, string(b))
		}
		if err := os.WriteFile(p, []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	badP := write("bad.jsonl", runaway)
	goodP := write("good.jsonl", tuned)
	htmlP := filepath.Join(dir, "think.html")

	out.Reset()
	if code := run([]string{"audit", badP, "--html", htmlP, "--fail-on", "high"}, &out, &errBuf); code != 1 {
		t.Fatalf("expected exit 1 on runaway trace, got %d", code)
	}
	hb, err := os.ReadFile(htmlP)
	if err != nil || !strings.Contains(string(hb), "<svg") {
		t.Fatalf("expected SVG HTML dashboard, err=%v", err)
	}

	out.Reset()
	if code := run([]string{"audit", goodP, "--format", "json", "--fail-on", "low"}, &out, &errBuf); code != 0 || !strings.Contains(out.String(), `"health_score": 100`) {
		t.Fatalf("expected 100/100 json pass, code=%d out=%s", code, out.String())
	}
	out.Reset()
	if code := run([]string{"check", badP, "--format", "md", "--fail-on", "none"}, &out, &errBuf); code != 0 || !strings.Contains(out.String(), "## thinkknit Reasoning-Budget Report") {
		t.Fatalf("expected md pass, code=%d", code)
	}

	// Error codes
	if code := run(nil, &out, &errBuf); code != 2 {
		t.Fatalf("expected exit 2 on empty args, got %d", code)
	}
	if code := run([]string{"audit"}, &out, &errBuf); code != 2 {
		t.Fatalf("expected exit 2 on missing path, got %d", code)
	}
	if code := run([]string{"unknown"}, &out, &errBuf); code != 2 {
		t.Fatalf("expected exit 2 on unknown command, got %d", code)
	}
	if code := run([]string{"audit", goodP, "--format", "xml"}, &out, &errBuf); code != 2 {
		t.Fatalf("expected exit 2 on bad format, got %d", code)
	}
	if code := run([]string{"audit", goodP, "--fail-on", "bogus"}, &out, &errBuf); code != 2 {
		t.Fatalf("expected exit 2 on bad fail-on, got %d", code)
	}
}
