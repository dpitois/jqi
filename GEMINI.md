# jqi - Gemini Instructional Context

This file provides context and instructions for the `jqi` project, an interactive TUI for `jq` built with Go.

## Project Overview

`jqi` (jq-interactive) is a lightweight tool that allows users to build and preview `jq` queries in real-time. It leverages the [Bubble Tea](https://github.com/charmbracelet/bubbletea) framework for its TUI and [gojq](https://github.com/itchyny/gojq) for query evaluation.

### Architecture

- **`main.go`**: Core TUI logic and application lifecycle.
- **`types.go`**: Model and message definitions.
- **`ui.go`**: Specialized rendering functions (`panelView`, `footerView`, `patchANSI`).
- **`styles.go`**: Centralized Lipgloss styles and constants.
- **`eval.go`**: Integration with `gojq` for query execution.
- **`history.go`**: JSON-L persistent storage and MRU management.
- **`complete.go`**: Logic for context-aware key extraction.
- **`render.go`**: JSON syntax highlighting using Chroma.

## Building and Running

### Prerequisites
- Go 1.24 or later.

### Key Commands

- **Run development version**:
  ```bash
  go run ./cmd/jqi <data.json>
  # or
  cat <data.json> | go run ./cmd/jqi
  ```

- **Build binary**:
  ```bash
  go build -o jqi ./cmd/jqi
  ```

- **Run tests**:
  ```bash
  go test ./...
  ```

## Development Conventions

### Tests & Validation
- **Mandatory Execution**: You MUST always run `go test ./...` before committing changes or finalizing a feature to ensure no regressions were introduced.

### TUI Layout & Navigation
- **3-Panel Layout**: Query (dynamic height), Source (scrollable), Result (scrollable).
- **Leader Key Navigation**: `CTRL+B` followed by:
  - `1` (Query), `2` (Source), `3` (Result) for focus.
  - `?` (Help), `r` (History), `s` (Export), `y` (Copy), `q` (Quit).
- **Auto-Evaluation**: Live debounced execution (300ms) after typing.
- **Manual Execution**: `CTRL+ENTER` or `CTRL+J` forced evaluation.
- **History Search**: Full-screen modal (R) with fuzzy filtering and multiline preview.
- **Result Export**: Modal (S) to save raw JSON result to a specified file.
- **Suggestions**: Context-aware floating menu (`TAB` cycles forward, `Shift+TAB` cycles backward) with nested path fallback, case-insensitive substring contains matching, and ellipsis truncation to enforce parent panel boundaries.
- **Diagnostics**: Query execution time is persistently displayed in the `RESULT` panel border title (e.g. `RESULT - 450µs`), preventing status line flashing.
- **Scrollbars**: Vertical indicators (`┃`/`│`) manually drawn in previews.

### Coding Standards
- **Style**: Standard Go formatting (`go fmt`).
- **Typing**: Strict avoidance of `any` where possible; use `interface{}` for generic JSON data processing as per `gojq` patterns.
- **Error Handling**: Bubble Tea command-based error propagation (`evalResultMsg`). Graceful fallback to unhighlighted raw JSON in viewports when syntax highlighting (`highlightJSON`) fails, presenting a warning message in the status bar instead of a critical JQ failure.
- **Initialization Lifecycle**: Enforce strict ready-guard controls; `View()` rendering is deferred until the first actual terminal `WindowSizeMsg` event is received in `Update()` to prevent start-up flickering.

### UI & Aesthetics
- **Lipgloss**: Used for all styling and border management.
- **Overlays**: Suggestion menu, History search, and Export menus are rendered as opaque line-by-line patches over the background panels to prevent ANSI tearing. The suggestion menu restricts its width dynamically to `m.mainWidth - 8` (enforcing horizontal panel limits) and auto-dismisses on low screen height (`m.middleHeight < 4` or `height < 10`).
- **Help Panel**: Clean, perfectly aligned dual-column keyboard shortcut help panel. Resizes dynamically (32 columns standard, 26 on narrow screens, and automatically hides if terminal width is less than 60 columns).
- **Scrollbars**: Vertical indicators (`┃`/`│`) are manually drawn in preview panels.

### Dependencies
- **UI**: `github.com/charmbracelet/bubbletea`, `github.com/charmbracelet/lipgloss`, `github.com/charmbracelet/bubbles`.
- **Logic**: `github.com/itchyny/gojq` (JQ implementation), `github.com/atotto/clipboard` (Clipboard support), `github.com/alecthomas/chroma/v2` (Highlighting).
