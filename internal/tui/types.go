package tui

import (
	"time"

	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/viewport"
)

const (
	PanelQuery  = 0
	PanelSource = 1
	PanelResult = 2
)

type evalResultMsg struct {
	result       string
	rawResult    string
	rawData      []interface{}
	query        string
	err          error
	highlightErr error
	duration     time.Duration
}

type model struct {
	inputData       interface{}
	availableKeys   []string
	textarea        textarea.Model
	viewport        viewport.Model
	sourceViewport  viewport.Model
	suggestions     []string
	filteredSuggestions []string
	suggestionFilter string
	suggestionIndex int
	activePanel     int
	leaderActive    bool
	err             error
	copied          bool
	showHelp        bool
	ready           bool
	width           int
	height          int

	// Calculated dimensions
	mainWidth   int
	helpWidth   int
	queryHeight int
	middleHeight int
	footerHeight int
	sourceWidth  int
	resultWidth  int

	// Status and feedback
	statusMsg string
	evalTimer *time.Timer
	lastEvalID int
	lastEvalDuration time.Duration
	lastEvalHighlightErr error
	activeTheme string

	// History
	history *historyManager
	showHistory bool
	historySearchInput textarea.Model
	historySelection int
	filteredHistory []string

	// Export
	showExport  bool
	exportInput textarea.Model
	lastRawResult string
}
