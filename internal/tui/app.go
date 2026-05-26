package tui

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/atotto/clipboard"
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func initialModel(data interface{}, raw []byte) model {
	ta := textarea.New()
	ta.Placeholder = "."
	ta.Focus()
	ta.CharLimit = 1000
	ta.SetHeight(1)
	ta.Prompt = "> "
	ta.ShowLineNumbers = false

	// Search history input
	hta := textarea.New()
	hta.Placeholder = "Search history..."
	hta.SetHeight(1)
	hta.Prompt = "Search: "
	hta.ShowLineNumbers = false

	// Export input
	eta := textarea.New()
	eta.Placeholder = "output.json"
	eta.SetHeight(1)
	eta.Prompt = "Path: "
	eta.ShowLineNumbers = false
	eta.SetValue("result.json")

	_, res, err := evaluateJQ(".", data)
	rawRes := res
	if err != nil {
		res = "Error: " + err.Error()
	}
	highRes, hErr := highlightJSON(res)
	if hErr != nil {
		highRes = res
	}
	
	sourceStr, sErr := highlightJSON(string(raw))
	if sErr != nil {
		sourceStr = string(raw)
	}

	vp := viewport.New(0, 0)
	vp.SetContent(highRes)
	svp := viewport.New(0, 0)
	svp.SetContent(sourceStr)

	themeEnv := strings.ToLower(os.Getenv("JQI_THEME"))
	initialTheme := "aura"
	switch themeEnv {
	case "dracula", "nord", "catppuccin", "monokai", "tokyo":
		initialTheme = themeEnv
	}
	SetTheme(initialTheme)

	m := model{
		inputData:      data,
		availableKeys:  extractKeys(data),
		textarea:       ta,
		viewport:       vp,
		sourceViewport: svp,
		activePanel:    PanelQuery,
		statusMsg:      "Ready",
		history:        newHistoryManager(500),
		historySearchInput: hta,
		exportInput:    eta,
		lastRawResult:  rawRes,
		activeTheme:    initialTheme,
	}
	return m
}

func (m model) Init() tea.Cmd { return textarea.Blink }

func evaluateCmd(query string, data interface{}) tea.Cmd {
	return func() tea.Msg {
		start := time.Now()

		if query == "" {
			query = "."
		}
		if !strings.HasPrefix(query, ".") && !strings.HasPrefix(query, "[") {
			query = "." + query
		}

		queryForKeys := query
		if strings.HasSuffix(query, ".") && len(query) > 1 {
			queryForKeys = query[:len(query)-1]
		}

		raw, res, err := evaluateJQ(query, data)
		
		if err != nil && queryForKeys != query {
			parentRaw, _, pErr := evaluateJQ(queryForKeys, data)
			if pErr == nil {
				return evalResultMsg{err: err, rawData: parentRaw, result: res, rawResult: res, duration: time.Since(start)}
			}
		}

		if err != nil {
			return evalResultMsg{err: err, result: res, rawResult: res, duration: time.Since(start)}
		}

		saveQuery := query
		isUseful := false
		for _, v := range raw {
			if v != nil {
				isUseful = true
				break
			}
		}
		if !isUseful || len(raw) == 0 {
			saveQuery = ""
		}

		highRes, hErr := highlightJSON(res)
		duration := time.Since(start)
		if hErr != nil {
			return evalResultMsg{result: res, rawResult: res, rawData: raw, highlightErr: hErr, query: saveQuery, duration: duration}
		}
		return evalResultMsg{result: highRes, rawResult: res, rawData: raw, query: saveQuery, duration: duration}
	}
}

type debounceMsg struct {
	id int
}

func debounceCmd(id int, duration time.Duration) tea.Cmd {
	return tea.Tick(duration, func(t time.Time) tea.Msg {
		return debounceMsg{id: id}
	})
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var (
		taCmd  tea.Cmd
		vpCmd  tea.Cmd
		svpCmd tea.Cmd
		htaCmd tea.Cmd
		etaCmd tea.Cmd
	)
	m.copied = false
	m.statusMsg = ""

	switch msg := msg.(type) {
	case debounceMsg:
		if msg.id == m.lastEvalID {
			return m, evaluateCmd(m.textarea.Value(), m.inputData)
		}
		return m, nil

	case evalResultMsg:
		if msg.err != nil {
			m.err = msg.err
			if msg.rawData != nil {
				m.availableKeys = extractKeys(msg.rawData)
			}
		} else {
			m.viewport.SetContent(msg.result)
			m.lastRawResult = msg.rawResult
			m.availableKeys = extractKeys(msg.rawData)
			m.err = nil
			m.lastEvalDuration = msg.duration
			m.lastEvalHighlightErr = msg.highlightErr
			
			if msg.highlightErr != nil {
				m.statusMsg = fmt.Sprintf("Highlighting failed: %v", msg.highlightErr)
			} else {
				m.statusMsg = "Query executed successfully"
			}
			
			if msg.query != "" {
				m.history.save(msg.query)
			}
		}
		return m, nil

	case tea.KeyMsg:
		if msg.String() == "ctrl+b" {
			m.leaderActive = true
			return m, nil
		}

		if m.leaderActive {
			m.leaderActive = false
			switch msg.String() {
			case "1":
				m.activePanel = PanelQuery
				m.textarea.Focus()
				return m, nil
			case "2":
				m.activePanel = PanelSource
				m.textarea.Blur()
				m.suggestions = nil
				return m, nil
			case "3":
				m.activePanel = PanelResult
				m.textarea.Blur()
				m.suggestions = nil
				return m, nil
			case "?":
				m.showHelp = !m.showHelp
				return m, m.handleResize(m.width, m.height)
			case "r":
				m.showHistory = !m.showHistory
				if m.showHistory {
					m.showExport = false
					m.historySearchInput.Focus()
					m.historySearchInput.SetValue("")
					m.filteredHistory = m.history.entries
					m.historySelection = len(m.filteredHistory) - 1
				} else {
					m.textarea.Focus()
				}
				return m, nil
			case "s":
				m.showExport = !m.showExport
				if m.showExport {
					m.showHistory = false
					m.exportInput.Focus()
				} else {
					m.textarea.Focus()
				}
				return m, nil
			case "y":
				_, res, err := evaluateJQ(m.textarea.Value(), m.inputData)
				if err == nil {
					_ = clipboard.WriteAll(res)
					m.copied = true
				}
				return m, nil
			case "t":
				var nextTheme string
				switch m.activeTheme {
				case "aura", "":
					nextTheme = "dracula"
				case "dracula":
					nextTheme = "nord"
				case "nord":
					nextTheme = "catppuccin"
				case "catppuccin":
					nextTheme = "monokai"
				case "monokai":
					nextTheme = "tokyo"
				case "tokyo":
					nextTheme = "aura"
				}
				m.activeTheme = nextTheme
				friendlyName := SetTheme(nextTheme)
				m.statusMsg = fmt.Sprintf("✓ Theme switched to %s", friendlyName)
				return m, nil
			case "q":
				return m, tea.Quit
			}
		}

		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "esc":
			if m.showHelp {
				m.showHelp = false
				return m, m.handleResize(m.width, m.height)
			}
			if m.showHistory || m.showExport {
				m.showHistory = false
				m.showExport = false
				m.textarea.Focus()
				return m, nil
			}
			m.suggestions = nil
			m.filteredSuggestions = nil
			return m, nil
		case "ctrl+j", "ctrl+enter":
			return m, evaluateCmd(m.textarea.Value(), m.inputData)
		}

		if m.showExport {
			switch msg.String() {
			case "enter":
				path := strings.TrimSpace(m.exportInput.Value())
				if path != "" {
					err := os.WriteFile(path, []byte(m.lastRawResult), 0644)
					if err != nil {
						m.err = err
					} else {
						m.statusMsg = fmt.Sprintf("Result saved to %s", path)
					}
				}
				m.showExport = false
				m.textarea.Focus()
				return m, nil
			default:
				m.exportInput, etaCmd = m.exportInput.Update(msg)
				return m, etaCmd
			}
		}

		if m.showHistory {
			switch msg.String() {
			case "up":
				if m.historySelection > 0 {
					m.historySelection--
				}
				return m, nil
			case "down":
				if m.historySelection < len(m.filteredHistory)-1 {
					m.historySelection++
				}
				return m, nil
			case "enter":
				if m.historySelection >= 0 && m.historySelection < len(m.filteredHistory) {
					m.textarea.SetValue(m.filteredHistory[m.historySelection])
					m.textarea.SetCursor(len(m.filteredHistory[m.historySelection]))
					m.showHistory = false
					m.textarea.Focus()
					_ = m.handleResize(m.width, m.height)
					m.lastEvalID++
					return m, tea.Batch(evaluateCmd(m.textarea.Value(), m.inputData))
				}
				m.showHistory = false
				m.textarea.Focus()
				return m, nil
			default:
				m.historySearchInput, htaCmd = m.historySearchInput.Update(msg)
				m.refreshHistorySearch()
				return m, htaCmd
			}
		}

		if m.activePanel == PanelQuery {
			if len(m.suggestions) > 0 {
				switch msg.String() {
				case "tab":
					if len(m.filteredSuggestions) > 0 {
						m.suggestionIndex = (m.suggestionIndex + 1) % len(m.filteredSuggestions)
					}
					return m, nil
				case "shift+tab":
					if len(m.filteredSuggestions) > 0 {
						m.suggestionIndex = (m.suggestionIndex - 1 + len(m.filteredSuggestions)) % len(m.filteredSuggestions)
					}
					return m, nil
				case "enter":
					if len(m.filteredSuggestions) > 0 {
						text := m.textarea.Value()
						cursor := m.cursorPosition()
						dotIdx, _ := getCompletionContext(text, cursor)
						suggestion := m.filteredSuggestions[m.suggestionIndex]
						newText := text[:dotIdx+1] + suggestion + text[cursor:]
						m.textarea.SetValue(newText)
						m.textarea.SetCursor(dotIdx + 1 + len(suggestion))
						m.suggestions = nil
						m.filteredSuggestions = nil
						m.lastEvalID++
						_ = m.handleResize(m.width, m.height)
						return m, evaluateCmd(m.textarea.Value(), m.inputData)
					}
					m.suggestions = nil
					m.filteredSuggestions = nil
				case "esc":
					m.suggestions = nil
					m.filteredSuggestions = nil
					return m, nil
				}
			} else if msg.String() == "tab" {
				if m.middleHeight < 4 || m.height < 10 {
					return m, nil
				}
				text := m.textarea.Value()
				cursor := m.cursorPosition()
				_, prefix := getCompletionContext(text, cursor)
				sugs := suggestKeys(m.availableKeys, prefix)
				if len(sugs) > 0 {
					m.suggestions = sugs
					m.filteredSuggestions = sugs
					m.suggestionFilter = prefix
					m.suggestionIndex = 0
					return m, nil
				}
			}

			key := msg.String()
			isModifier := len(key) > 1 && !strings.HasPrefix(key, "ctrl+") && key != "backspace" && key != "enter"
			
			maxH := int(float64(m.height) * 0.3)
			if maxH < 3 { maxH = 3 }
			m.textarea.SetHeight(maxH - 2)

			m.textarea, taCmd = m.textarea.Update(msg)
			
			if len(m.suggestions) > 0 {
				m.refreshSuggestions()
			}

			_ = m.handleResize(m.width, m.height)

			if !isModifier && key != "up" && key != "down" && key != "left" && key != "right" {
				m.lastEvalID++
				return m, tea.Batch(taCmd, debounceCmd(m.lastEvalID, 300*time.Millisecond))
			}
			return m, taCmd
		}

		switch m.activePanel {
		case PanelSource:
			m.sourceViewport, svpCmd = m.sourceViewport.Update(msg)
		case PanelResult:
			m.viewport, vpCmd = m.viewport.Update(msg)
		}
		return m, tea.Batch(svpCmd, vpCmd)

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, m.handleResize(msg.Width, msg.Height)
	}

	m.textarea, taCmd = m.textarea.Update(msg)
	m.viewport, vpCmd = m.viewport.Update(msg)
	m.sourceViewport, svpCmd = m.sourceViewport.Update(msg)
	m.historySearchInput, htaCmd = m.historySearchInput.Update(msg)
	m.exportInput, etaCmd = m.exportInput.Update(msg)
	return m, tea.Batch(taCmd, vpCmd, svpCmd, htaCmd, etaCmd)
}

func (m *model) refreshHistorySearch() {
	filter := m.historySearchInput.Value()
	if strings.TrimSpace(filter) == "" {
		m.filteredHistory = m.history.entries
	} else {
		var filtered []string
		for _, entry := range m.history.entries {
			if fuzzyMatch(entry, filter) {
				filtered = append(filtered, entry)
			}
		}
		m.filteredHistory = filtered
	}
	m.historySelection = len(m.filteredHistory) - 1
}

func fuzzyMatch(target, pattern string) bool {
	target = strings.ToLower(target)
	pattern = strings.ToLower(pattern)
	
	words := strings.Fields(pattern)
	if len(words) == 0 {
		return true
	}
	
	for _, word := range words {
		if !containsInOrder(target, word) {
			return false
		}
	}
	return true
}

func containsInOrder(target, word string) bool {
	tIdx, wIdx := 0, 0
	for tIdx < len(target) && wIdx < len(word) {
		if target[tIdx] == word[wIdx] {
			wIdx++
		}
		tIdx++
	}
	return wIdx == len(word)
}

func (m *model) refreshSuggestions() {
	text := m.textarea.Value()
	cursor := m.cursorPosition()
	dotIdx, prefix := getCompletionContext(text, cursor)
	
	if dotIdx == -1 {
		m.suggestions = nil
		m.filteredSuggestions = nil
		return
	}
	
	if prefix == "" && len(m.suggestions) > 0 {
		m.suggestionFilter = ""
		m.filteredSuggestions = m.suggestions
		return
	}
	
	m.suggestionFilter = prefix
	filter := strings.ToLower(prefix)
	var filtered []string
	for _, s := range m.suggestions {
		if strings.Contains(strings.ToLower(s), filter) {
			filtered = append(filtered, s)
		}
	}
	m.filteredSuggestions = filtered
	if m.suggestionIndex >= len(m.filteredSuggestions) {
		m.suggestionIndex = 0
	}
}

func (m model) cursorPosition() int {
	lines := strings.Split(m.textarea.Value(), "\n")
	currentLine := m.textarea.Line()
	pos := 0
	for i := 0; i < currentLine && i < len(lines); i++ {
		pos += len(lines[i]) + 1
	}
	pos += m.textarea.LineInfo().CharOffset
	return pos
}

func (m model) textareaHeight() int {
	textWidth := m.textarea.Width()
	if textWidth <= 0 {
		return 1
	}
	val := m.textarea.Value()
	if val == "" {
		return 1
	}
	wrapped := lipgloss.NewStyle().Width(textWidth).Render(val)
	count := strings.Count(wrapped, "\n") + 1
	return count
}

func (m *model) handleResize(width, height int) tea.Cmd {
	m.ready = true
	m.width = width
	m.height = height
	w := width
	if w > 0 {
		w--
	}
	m.helpWidth = 0
	m.mainWidth = w
	if m.showHelp {
		m.helpWidth = 32
		if w < 75 {
			m.helpWidth = 26
			if w < 60 {
				m.helpWidth = 0
				m.showHelp = false
			}
		}
		m.mainWidth = w - m.helpWidth
	}
	m.sourceWidth = m.mainWidth / 2
	m.resultWidth = m.mainWidth - m.sourceWidth
	m.textarea.SetWidth(m.mainWidth - 4)
	m.historySearchInput.SetWidth(m.mainWidth - 4)
	m.exportInput.SetWidth(m.mainWidth - 4)
	effectiveLines := m.textareaHeight()
	maxQueryH := int(float64(height) * 0.3)
	if maxQueryH < 3 {
		maxQueryH = 3
	}
	m.queryHeight = effectiveLines + 2
	if m.queryHeight > maxQueryH {
		m.queryHeight = maxQueryH
	}
	if m.queryHeight < 3 {
		m.queryHeight = 3
	}
	newTaH := m.queryHeight - 2
	if m.textarea.Height() != newTaH {
		m.textarea.SetHeight(newTaH)
	}
	m.footerHeight = 1
	m.middleHeight = height - m.queryHeight - m.footerHeight
	if m.middleHeight < 4 || height < 10 {
		m.suggestions = nil
		m.filteredSuggestions = nil
	}
	m.sourceViewport.Width = m.sourceWidth - 4
	m.sourceViewport.Height = m.middleHeight - 2
	m.viewport.Width = m.resultWidth - 4
	m.viewport.Height = m.middleHeight - 2
	return nil
}

func (m model) View() string {
	if !m.ready {
		return "\n  Initializing..."
	}
	topPanel := panelView("QUERY", m.textarea.View(), m.mainWidth, m.queryHeight, -1, m.activePanel == PanelQuery)
	footer := m.footerView(m.mainWidth)

	sourcePanel := panelView("SOURCE", m.sourceViewport.View(), m.sourceWidth, m.middleHeight, m.sourceViewport.ScrollPercent(), m.activePanel == PanelSource)
	resultTitle := "RESULT"
	if m.lastEvalDuration > 0 {
		dur := m.lastEvalDuration.Round(time.Microsecond)
		if m.lastEvalHighlightErr != nil {
			resultTitle = fmt.Sprintf("RESULT - %v (no color)", dur)
		} else {
			resultTitle = fmt.Sprintf("RESULT - %v", dur)
		}
	}
	resultPanel := panelView(resultTitle, m.viewport.View(), m.resultWidth, m.middleHeight, m.viewport.ScrollPercent(), m.activePanel == PanelResult)
	middleView := lipgloss.JoinHorizontal(lipgloss.Top, sourcePanel, resultPanel)

	mainContent := lipgloss.JoinVertical(lipgloss.Left, topPanel, middleView, footer)
	
	if m.showHelp {
		helpView := panelView("HELP", m.helpViewContent(), m.helpWidth, m.height, -1, false)
		mainContent = lipgloss.JoinHorizontal(lipgloss.Top, mainContent, helpView)
	}

	// 1. History Overlay
	if m.showHistory {
		histView := m.historySearchView(m.mainWidth, m.middleHeight)
		histLines := strings.Split(histView, "\n")
		baseLines := strings.Split(mainContent, "\n")
		
		startLine := m.queryHeight
		for i, line := range histLines {
			if startLine+i < len(baseLines) {
				// Fill the full modal width to ensure it is opaque over background content
				baseLines[startLine+i] = patchANSI(baseLines[startLine+i], line, 0)
			}
		}
		mainContent = strings.Join(baseLines, "\n")
	}

	// 2. Export Overlay
	if m.showExport {
		exportView := m.exportView(m.mainWidth, m.middleHeight)
		expLines := strings.Split(exportView, "\n")
		baseLines := strings.Split(mainContent, "\n")
		
		startLine := m.queryHeight + (m.middleHeight-len(expLines))/2
		if startLine < m.queryHeight { startLine = m.queryHeight }
		
		startX := (m.mainWidth - lipgloss.Width(expLines[0])) / 2
		if startX < 0 { startX = 0 }

		for i, line := range expLines {
			if startLine+i < len(baseLines) {
				baseLines[startLine+i] = patchANSI(baseLines[startLine+i], line, startX)
			}
		}
		mainContent = strings.Join(baseLines, "\n")
	}

	// 3. Suggestions Overlay
	if len(m.suggestions) > 0 && m.middleHeight >= 4 && m.height >= 10 {
		sugView := m.suggestionsView()
		menuStyle := lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(accentColor).
			Background(lipgloss.Color("235"))
		renderedMenu := menuStyle.Render(sugView)
		menuLines := strings.Split(renderedMenu, "\n")
		baseLines := strings.Split(mainContent, "\n")
		startLine := m.queryHeight - 1
		startX := 2
		for i, menuLine := range menuLines {
			idx := startLine + i
			if idx < len(baseLines) {
				baseLines[idx] = patchANSI(baseLines[idx], menuLine, startX)
			}
		}
		mainContent = strings.Join(baseLines, "\n")
	}

	finalLines := strings.Split(mainContent, "\n")
	if len(finalLines) > m.height {
		finalLines = finalLines[:m.height]
	}
	return strings.Join(finalLines, "\n")
}

// Run initializes and starts the TUI application with the given input JSON.
func Run(input []byte) error {
	data, err := parseJSON(input)
	if err != nil {
		return fmt.Errorf("error parsing JSON: %w", err)
	}
	p := tea.NewProgram(initialModel(data, input), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		return err
	}
	return nil
}
