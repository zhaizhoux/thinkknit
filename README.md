# thinkknit

> **Zero-dependency reasoning-model (`o1`/`o3`/`DeepSeek-R1`/`Claude Extended Thinking`/`QwQ`) overthinking, `<think>` leak & CoT-loop auditor (`TH001`–`TH007`) — quantifies invisible reasoning token spend, catches 0-output truncations and backtracking loops, and exports zero-CDN SVG token dashboards.**

Deploying reasoning models into production introduces silent failure modes and massive token bills: paying for **6,144 reasoning tokens** only to hit `finish_reason="length"` with **0 visible answer tokens**, leaking raw `<think>...</think>` scratchpads to users, or burning **99% of output spend** on `"Wait, let me double-check..."` loops for trivial classification tasks. `thinkknit` audits JSONL reasoning traces offline in milliseconds and outputs Table, JSON, PR Markdown, and zero-CDN inline SVG dashboards.

---

## Why `thinkknit`?

| Reasoning-Model Failure Mode | Standard Token Dashboards | `thinkknit` |
|---|---|---|
| `finish_reason="length"` with 0 visible answer tokens | Looks like a normal high-token request | **`TH001` flags empty reasoning truncations immediately** |
| Raw `<think>...</think>` tags leaked in user output | Embarrassing UX bug on open-weight models | **`TH002` catches leaked scratchpad tags** |
| Circular `"Wait, actually, let me double-check..."` loops | Burns 10x latency & bill silently | **`TH003` detects backtracking & 4-gram repetition loops** |
| Spending 3,200 thinking tokens for an 18-token JSON answer | Invisible overthinking tax on monthly bill | **`TH004`–`TH006` quantify exact `$ / 10k` overthinking tax + SVG dashboard** |

---

## Quick Start

### Install

```bash
go install github.com/zhaizhoux/thinkknit/cmd/thinkknit@latest
```

### Run Offline Demo

```bash
thinkknit demo
```

Real captured output:

```text
=== 1) Auditing Runaway Overthinking Trace (`thinkknit audit`) ===
thinkknit — Zero-Dep Reasoning-Model Overthinking & CoT-Loop Auditor
=====================================================================
Trace        : demo/runaway-reasoning.jsonl (4 calls | 13594 reasoning tok / 87 visible tok)
Economics    : ReasoningShare=99.4% | AvgRatio=1615.7x | Cost/10k=$513.04 (Tax=$253.28)
Anomalies    : EmptyTrunc=1 | LeakedTags=1 | BacktrackLoops=2 | Overthink=3
Health Score : 0/100 (Grade F) | HIGH=4 MEDIUM=5 LOW=0

Findings
---------------------------------------------------------------------
  [HIGH  ] TH001 REASONING_TRUNCATION_EMPTY rec=req-1
          Hit finish_reason="length" after spending 6144 reasoning tokens with 0 visible answer tokens.
          Fix: Raise max_completion_tokens or cap thinking.budget_tokens so final answer space is always reserved.
  [HIGH  ] TH003 COT_BACKTRACKING_LOOP      rec=req-1
          Reasoning trace contains 5 circular backtracking pivots ('Wait,'/'Actually,'/'Let me double-check').
          Fix: Lower reasoning_effort (e.g. medium/low), add temperature/repetition guardrails, or constrain CoT steps.
  [HIGH  ] TH002 LEAKED_THINK_TAGS          rec=req-2
          User-facing output_text leaks raw scratchpad tags ("<think>").
          Fix: Parse/strip `<think>...</think>` blocks on the server before streaming to end users.
  [MEDIUM] TH004 OVERTHINKING_RATIO_BLOAT   rec=req-2
          Spent 2400 reasoning tokens to produce only 24 visible tokens (100.0x > 8.0x ceiling).
          Fix: Route simple classification/extraction prompts to a non-reasoning model or set `reasoning_effort: low`.
  [HIGH  ] TH003 COT_BACKTRACKING_LOOP      rec=req-3
          Reasoning trace contains 6 circular backtracking pivots ('Wait,'/'Actually,'/'Let me double-check').
          Fix: Lower reasoning_effort (e.g. medium/low), add temperature/repetition guardrails, or constrain CoT steps.
  [MEDIUM] TH004 OVERTHINKING_RATIO_BLOAT   rec=req-3
          Spent 3200 reasoning tokens to produce only 18 visible tokens (177.8x > 8.0x ceiling).
          Fix: Route simple classification/extraction prompts to a non-reasoning model or set `reasoning_effort: low`.
  [MEDIUM] TH004 OVERTHINKING_RATIO_BLOAT   rec=req-4
          Spent 1850 reasoning tokens to produce only 45 visible tokens (41.1x > 8.0x ceiling).
          Fix: Route simple classification/extraction prompts to a non-reasoning model or set `reasoning_effort: low`.
  [MEDIUM] TH005 UNCAPPED_THINKING_SPIKE    rec=__budget__
          1/4 call(s) exceeded 4096 reasoning-token budget ceiling.
          Fix: Configure explicit `thinking.budget_tokens` or `max_completion_tokens` per route.
  [MEDIUM] TH006 REASONING_COST_DOMINANCE   rec=__overall__
          Invisible reasoning tokens consume 99.4% of total output billing (>$253.28 overthinking tax / 10k reqs).
          Fix: Use adaptive reasoning tiers (low/none for easy queries, high only for multi-step coding/math).

=== 2) Auditing Budget-Tuned Reasoning Trace (`thinkknit audit`) ===
thinkknit — Zero-Dep Reasoning-Model Overthinking & CoT-Loop Auditor
=====================================================================
Trace        : demo/tuned-reasoning.jsonl (4 calls | 1110 reasoning tok / 640 visible tok)
Economics    : ReasoningShare=63.4% | AvgRatio=1.7x | Cost/10k=$65.63 (Tax=$0.00)
Anomalies    : EmptyTrunc=0 | LeakedTags=0 | BacktrackLoops=0 | Overthink=0
Health Score : 100/100 (Grade A) | HIGH=0 MEDIUM=0 LOW=0

PASS — reasoning budgets, answer ratios, tag hygiene, and CoT stability are healthy.
```

---

## CLI Usage

```bash
# Audit reasoning-model JSONL traces and gate CI on HIGH anomalies
thinkknit audit examples/trace.jsonl --max-ratio 8.0 --budget-cap 4096

# Export zero-CDN SVG token breakdown dashboard + PR Markdown report
thinkknit audit examples/trace.jsonl --format md --html think-report.html --fail-on none
```

### Audit Rules (`TH001`–`TH007`)

| Rule ID | Severity | Check |
|---|---|---|
| `TH001` | `HIGH` | Reasoning truncation (`finish_reason=length/max_tokens`) with 0 visible answer tokens |
| `TH002` | `HIGH` | Raw `<think>` / `<thinking>` scratchpad tags leaked into user-facing `output_text` |
| `TH003` | `HIGH` | Circular CoT backtracking (`Wait,`/`Actually,`/`Let me double-check`) or 4-gram repetition loops |
| `TH004` | `MEDIUM` | Extreme reasoning-to-visible ratio exceeding `--max-ratio` (default `8.0x`) |
| `TH005` | `MEDIUM` | Uncapped single-call reasoning tokens exceeding `--budget-cap` (default `4096`) |
| `TH006` | `MEDIUM` | Invisible reasoning tokens consume `>75%` of total output billing |
| `TH007` | `LOW` | Trace contains fewer than 4 records |

---

## License

MIT License — see [LICENSE](LICENSE).
