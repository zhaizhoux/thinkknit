# thinkknit

> **零依赖推理模型（`o1`/`o3`/`DeepSeek-R1`/`Claude Extended Thinking`/`QwQ`）过度思考、`<think>` 泄露与思维链死循环审计器（`TH001`–`TH007`）— 量化不可见思考 Token 溢价税并导出零 CDN SVG 仪表盘。**

生产环境接入推理模型后常出现三类隐蔽事故：烧光 6,000+ 思考 Token 撞 `length` 上限却输出 0 字答案、向用户端泄露原始 `<think>` 标签、以及简单分类任务陷入 `"Wait, actually..."` 循环回溯。`thinkknit` 离线毫秒级审计 JSONL 推理轨迹，精准定位过度思考成本税。

## 核心特性

- **7 项推理健康规则（`TH001`–`TH007`）**：拦截空答案截断、`<think>` 标签外泄、循环回溯/4-gram 重复死循环、超高思考/答案比、单次预算击穿与思考账单占比过高。
- **过度思考税量化**：精确核算每万次请求的隐形思考开销与可节省税额。
- **多形态报表**：支持 Table / JSON / PR Markdown 及 `--html report.html` 零外链 SVG 思考与可见输出堆叠图。
- **零外部依赖**：纯 Go 1.22+ 标准库实现，自带 `thinkknit demo` 离线对比演示。

## 快速开始

```bash
go install github.com/zhaizhoux/thinkknit/cmd/thinkknit@latest

# 运行内置离线演示（失控过度思考轨迹 vs 预算调优轨迹）
thinkknit demo

# 审计推理轨迹并导出 SVG 仪表盘
thinkknit audit examples/trace.jsonl --html think-report.html
```

## 开源协议

MIT License，详见 [LICENSE](LICENSE)。
