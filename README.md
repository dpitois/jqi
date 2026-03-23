# jqi

An interactive, lightweight TUI (Terminal User Interface) for `jq`, built with Go.

`jqi` (jq-interactive) allows you to build and preview `jq` queries in real-time against JSON data. It features property autocompletion and instant feedback, making complex `jq` filters easier to craft.

## Features

- **Real-time Preview:** See the results of your `jq` query as you type.
- **Autocompletion:** Smart suggestions for JSON keys (context-aware).
- **Lightweight:** Single binary with minimal memory footprint (Pure Go implementation).
- **Flexibility:** Accepts input from files or `stdin`.

## Roadmap

- [ ] **Phase 1: Foundation** - Basic TUI with real-time `gojq` evaluation.
- [ ] **Phase 2: Autocompletion** - Dynamic key suggestions based on JSON structure.
- [ ] **Phase 3: UX Polish** - Result scrolling, copy-to-clipboard, and syntax highlighting.
- [ ] **Phase 4: Advanced Features** - Query history and configuration options.

## Development Setup

### Prerequisites

- [Go](https://go.dev/doc/install) 1.24 or later.
- `jq` (optional, for comparison).

### Installation

```bash
git clone https://github.com/user/jqi.git
cd jqi
go mod download
go run main.go
```
