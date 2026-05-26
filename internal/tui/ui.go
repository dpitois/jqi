package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func drawScrollbar(height int, percent float64) string {
	if height <= 0 {
		return ""
	}
	thumbPos := int(percent * float64(height-1))
	var sb strings.Builder
	for i := 0; i < height; i++ {
		if i == thumbPos {
			sb.WriteString("┃")
		} else {
			sb.WriteString("│")
		}
		if i < height-1 {
			sb.WriteString("\n")
		}
	}
	return sb.String()
}

func panelView(title string, content string, width, height int, scrollPercent float64, focused bool) string {
	if width <= 0 || height <= 0 {
		return ""
	}

	color := borderColorDefault
	if focused {
		color = accentColor
	}

	headerText := title
	header := panelHeaderStyle.Render(headerText)
	if focused {
		header = panelHeaderStyle.Copy().Foreground(lipgloss.Color("255")).Background(accentColor).Render(headerText)
	}

	border := lipgloss.RoundedBorder()
	bs := lipgloss.NewStyle().Foreground(color)

	n := width - lipgloss.Width(header) - 4
	if n < 0 {
		n = 0
	}
	topLine := bs.Render(border.TopLeft) + bs.Render(" ") + header + bs.Render(" ") + bs.Render(strings.Repeat(border.Top, n)) + bs.Render(border.TopRight)

	// Inner height must be height - 2 (1 for topLine, 1 for bottom border)
	innerH := height - 2
	if innerH < 0 {
		innerH = 0
	}

	bodyStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder(), false, true, true, true).
		BorderForeground(color).
		Padding(0, 1).
		Width(width - 2).
		Height(innerH)

	mainBody := bodyStyle.Render(content)

	var res string
	if scrollPercent < 0 {
		res = topLine + "\n" + mainBody
	} else {
		sb := drawScrollbar(innerH, scrollPercent)
		sbStyle := lipgloss.NewStyle().Foreground(color).Height(innerH).MarginLeft(-2)
		combined := lipgloss.JoinHorizontal(lipgloss.Left, mainBody, sbStyle.Render(sb))
		res = topLine + "\n" + combined
	}

	return res
}

func (m model) historySearchView(width, height int) string {
	if width <= 0 || height <= 0 {
		return ""
	}

	searchView := m.historySearchInput.View()
	header := panelView("HISTORY SEARCH", searchView, width, 3, -1, true)
	
	listH := height - 3
	if listH < 3 { listH = 3 }
	
	leftW := width / 3
	rightW := width - leftW
	
	var listItems []string
	if len(m.filteredHistory) == 0 {
		listItems = append(listItems, lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Render("  No results"))
	} else {
		start := m.historySelection - (listH - 4)
		if start < 0 { start = 0 }
		
		for i := start; i < len(m.filteredHistory) && len(listItems) < (listH-2); i++ {
			query := strings.ReplaceAll(m.filteredHistory[i], "\n", " ↵ ")
			if len(query) > leftW-6 {
				query = query[:leftW-8] + "..."
			}
			
			if i == m.historySelection {
				listItems = append(listItems, selectedSuggestionStyle.Render("> "+query))
			} else {
				listItems = append(listItems, "  "+query)
			}
		}
	}
	
	listView := panelView("QUERIES", lipgloss.JoinVertical(lipgloss.Left, listItems...), leftW, listH, -1, false)
	
	var previewText string
	if m.historySelection >= 0 && m.historySelection < len(m.filteredHistory) {
		previewText = m.filteredHistory[m.historySelection]
	}
	previewView := panelView("PREVIEW", previewText, rightW, listH, -1, false)
	
	bottomView := lipgloss.JoinHorizontal(lipgloss.Top, listView, previewView)
	res := lipgloss.JoinVertical(lipgloss.Left, header, bottomView)
	
	lines := strings.Split(res, "\n")
	var opaqueLines []string
	for _, l := range lines {
		opaqueLines = append(opaqueLines, modalStyle.Width(width).Render(l))
	}
	return strings.Join(opaqueLines, "\n")
}

func (m model) exportView(width, height int) string {
	if width <= 0 || height <= 0 {
		return ""
	}

	pWidth := width / 2
	if pWidth < 40 { pWidth = width }
	pHeight := 10
	
	instruction := lipgloss.NewStyle().
		Foreground(lipgloss.Color("240")).
		Italic(true).
		Render(" Enter filename to save the RESULT panel content:")
	
	content := lipgloss.JoinVertical(lipgloss.Left,
		"\n",
		instruction,
		"\n\n",
		m.exportInput.View(),
		"\n",
		lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Render(" Press ENTER to save, ESC to cancel"),
	)

	inner := panelView("EXPORT TO FILE", content, pWidth, pHeight, -1, true)
	
	lines := strings.Split(inner, "\n")
	var opaqueLines []string
	// Ensure each line is opaque over the full width to prevent background leakage
	bgStyle := lipgloss.NewStyle().Background(lipgloss.Color("235"))
	for _, l := range lines {
		opaqueLines = append(opaqueLines, bgStyle.Width(pWidth).Render(l))
	}
	return strings.Join(opaqueLines, "\n")
}

func (m model) suggestionsView() string {
	if len(m.suggestions) == 0 {
		return ""
	}
	
	maxW := m.mainWidth - 8 // Account for border (2), padding (4), and prefix (2)
	if maxW < 10 {
		maxW = 10
	}

	filterHeader := ""
	if m.suggestionFilter != "" {
		displayFilter := m.suggestionFilter
		if len(displayFilter) > maxW {
			displayFilter = displayFilter[:maxW-3] + "..."
		}
		filterHeader = lipgloss.NewStyle().
			Foreground(lipgloss.Color("240")).
			Italic(true).
			Render(" filter: "+displayFilter) + "\n"
	}

	if len(m.filteredSuggestions) == 0 {
		return filterHeader + lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Render("  no matches")
	}

	const maxVisible = 5
	start := 0
	if m.suggestionIndex >= maxVisible {
		start = m.suggestionIndex - maxVisible + 1
	}
	end := start + maxVisible
	if end > len(m.filteredSuggestions) {
		end = len(m.filteredSuggestions)
		start = end - maxVisible
		if start < 0 {
			start = 0
		}
	}
	var sugs []string
	for i := start; i < end; i++ {
		s := m.filteredSuggestions[i]
		displayStr := s
		if len(displayStr) > maxW {
			displayStr = displayStr[:maxW-3] + "..."
		}
		if i == m.suggestionIndex {
			sugs = append(sugs, selectedSuggestionStyle.Render("> "+displayStr))
		} else {
			sugs = append(sugs, suggestionStyle.Render("  "+displayStr))
		}
	}
	
	return filterHeader + lipgloss.JoinVertical(lipgloss.Left, sugs...)
}

func (m model) footerView(width int) string {
	leaderStr := ""
	if m.leaderActive {
		leaderStr = lipgloss.NewStyle().Foreground(accentColor).Bold(true).Render(" WAIT... ")
	}

	helpStr := "^B 1:Query 2:Source 3:Result | ^B ?:help | ^B R:History | ^B S:Save | ^B Y:copy | ^B T:theme | ^B Q:quit"
	if width < 80 {
		helpStr = "^B 1:Q 2:S 3:R | ?:h | R:hist | S:sv | Y:y | T:th | Q:q"
	}
	help := footerModifierStyle.Render(helpStr)

	var info string
	if m.err != nil {
		info = errorStyle.Render("Error: " + m.err.Error())
	} else if m.copied {
		info = successStyle.Render("Copied to clipboard!")
	} else if m.statusMsg != "" {
		info = successStyle.Render(m.statusMsg)
	} else {
		panels := []string{"[Q]", "[S]", "[R]"}
		panels[m.activePanel] = lipgloss.NewStyle().Foreground(accentColor).Render(panels[m.activePanel])
		info = infoStyle(strings.Join(panels, " "))
	}
	res := lipgloss.JoinHorizontal(lipgloss.Bottom, leaderStr, info, " ", help)
	return lipgloss.NewStyle().Width(width).MaxWidth(width).Render(res)
}

func patchANSI(base, overlay string, x int) string {
	type char struct {
		val  rune
		ansi string
	}
	
	toCells := func(s string) []char {
		var cells []char
		var currentANSI string
		inANSI := false
		for _, r := range s {
			if r == '\x1b' {
				inANSI = true
				currentANSI += string(r)
				continue
			}
			if inANSI {
				currentANSI += string(r)
				if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
					inANSI = false
				}
				continue
			}
			cells = append(cells, char{val: r, ansi: currentANSI})
			currentANSI = ""
		}
		return cells
	}

	baseCells := toCells(base)
	overlayCells := toCells(overlay)
	
	resCells := make([]char, len(baseCells))
	copy(resCells, baseCells)
	
	for i, oc := range overlayCells {
		idx := x + i
		if idx < len(resCells) {
			resCells[idx] = oc
		} else if idx >= len(resCells) {
			resCells = append(resCells, oc)
		}
	}
	
	// Force ANSI reset immediately after the overlay to prevent background color leakage
	endIdx := x + len(overlayCells)
	if endIdx < len(resCells) {
		resCells[endIdx].ansi = "\x1b[0m" + resCells[endIdx].ansi
	}
	
	var sb strings.Builder
	for _, c := range resCells {
		sb.WriteString(c.ansi)
		sb.WriteRune(c.val)
	}
	sb.WriteString("\x1b[0m")
	return sb.String()
}

func (m model) helpViewContent() string {
	titleStyle := lipgloss.NewStyle().Foreground(accentColor).Bold(true)
	keyStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("253")).Bold(true)
	descStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
	tipStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("242")).Italic(true)

	row := func(key, desc string) string {
		padding := 12 - len(key)
		if padding < 0 {
			padding = 0
		}
		paddedKey := key + strings.Repeat(" ", padding)
		return fmt.Sprintf(" %s %s\n", keyStyle.Render(paddedKey), descStyle.Render(desc))
	}

	var sb strings.Builder

	sb.WriteString("\n ")
	sb.WriteString(titleStyle.Render("JQ BASICS"))
	sb.WriteString("\n\n")
	sb.WriteString(row(".", "Identity"))
	sb.WriteString(row(".foo", "Access prop"))
	sb.WriteString(row(".foo.bar", "Nested"))
	sb.WriteString(row(".[]", "Iterate"))
	sb.WriteString(row(".[0]", "Element"))
	sb.WriteString(row(".[] | .foo", "Map"))
	sb.WriteString(row("select(...)", "Filter"))
	sb.WriteString(row("{a: .foo}", "Object"))
	sb.WriteString(row("length", "Length"))
	sb.WriteString(row("keys", "Keys"))
	sb.WriteString("\n ")

	sb.WriteString(tipStyle.Render("Note: Use | to chain"))
	sb.WriteString("\n ")
	sb.WriteString(tipStyle.Render("multiline segments."))
	sb.WriteString("\n\n\n ")

	sb.WriteString(titleStyle.Render("SHORTCUTS (^B leader)"))
	sb.WriteString("\n\n")
	sb.WriteString(row("1/2/3", "Switch Panel"))
	sb.WriteString(row("?", "Toggle Help"))
	sb.WriteString(row("R", "History Search"))
	sb.WriteString(row("S", "Export Result"))
	sb.WriteString(row("Y", "Copy Result"))
	sb.WriteString(row("T", "Cycle Themes"))
	sb.WriteString(row("Q", "Quit App"))
	sb.WriteString("\n\n ")

	sb.WriteString(titleStyle.Render("EDITOR KEYS"))
	sb.WriteString("\n\n")
	sb.WriteString(row("TAB", "Suggestions"))
	sb.WriteString(row("Shift+TAB", "Prev Suggest"))
	sb.WriteString(row("Ctrl+J /", "Manual Exec"))
	sb.WriteString(row("Ctrl+Enter", "Manual Exec"))
	sb.WriteString(row("ESC", "Close Overlays"))
	sb.WriteString(row("UP/DOWN", "Multiline Nav"))
	sb.WriteString("\n ")

	sb.WriteString(tipStyle.Render("Tip: Queries auto-exec"))
	sb.WriteString("\n ")
	sb.WriteString(tipStyle.Render("after 300ms pause."))
	sb.WriteString("\n")

	return sb.String()
}
