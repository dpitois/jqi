package tui

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

type historyEntry struct {
	Query string `json:"query"`
}

type historyManager struct {
	entries      []string
	index        int
	draft        string
	filePath     string
	maxEntries   int
}

func newHistoryManager(maxEntries int) *historyManager {
	var historyPath string
	
	// Priority 1: Check if history.jsonl exists in the Current Working Directory
	cwd, err := os.Getwd()
	if err == nil {
		localPath := filepath.Join(cwd, "history.jsonl")
		if _, err := os.Stat(localPath); err == nil {
			historyPath = localPath
		}
	}
	
	// Priority 2: Alongside the executable (if not in a temp go-build dir)
	if historyPath == "" {
		if exePath, err := os.Executable(); err == nil {
			exeDir := filepath.Dir(exePath)
			if !strings.Contains(exeDir, "go-build") && !strings.Contains(exeDir, "Temp") {
				testPath := filepath.Join(exeDir, "history.jsonl")
				f, err := os.OpenFile(testPath, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0644)
				if err == nil {
					f.Close()
					historyPath = testPath
				}
			}
		}
	}
	
	// Priority 3: User configuration directory (Fallback)
	if historyPath == "" {
		configDir, err := os.UserConfigDir()
		if err != nil {
			configDir = os.TempDir()
		}
		jqiDir := filepath.Join(configDir, "jqi")
		_ = os.MkdirAll(jqiDir, 0755)
		historyPath = filepath.Join(jqiDir, "history.jsonl")
	}
	
	hm := &historyManager{
		filePath:   historyPath,
		maxEntries: maxEntries,
		index:      0,
	}
	
	hm.load()
	return hm
}

func (hm *historyManager) load() {
	hm.entries = nil
	file, err := os.Open(hm.filePath)
	if err != nil {
		hm.index = 0
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		var entry historyEntry
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}
		if err := json.Unmarshal(line, &entry); err == nil {
			if entry.Query != "" {
				// Deduplicate during load (keep the last occurrence)
				hm.addEntryInMemory(entry.Query)
			}
		}
	}
	
	hm.index = len(hm.entries)
}

func (hm *historyManager) addEntryInMemory(query string) {
	// Find and remove if already exists
	for i, entry := range hm.entries {
		if entry == query {
			hm.entries = append(hm.entries[:i], hm.entries[i+1:]...)
			break
		}
	}
	
	hm.entries = append(hm.entries, query)
	if len(hm.entries) > hm.maxEntries {
		hm.entries = hm.entries[len(hm.entries)-hm.maxEntries:]
	}
}

func (hm *historyManager) save(query string) {
	if query == "" || query == "." {
		return
	}

	// Only update if it's not already the very last entry
	if len(hm.entries) > 0 && hm.entries[len(hm.entries)-1] == query {
		hm.index = len(hm.entries)
		return
	}

	hm.addEntryInMemory(query)
	hm.index = len(hm.entries)

	// Rewrite the entire file to maintain uniqueness and MRU order
	hm.rewriteFile()
}

func (hm *historyManager) rewriteFile() {
	file, err := os.Create(hm.filePath)
	if err != nil {
		return
	}
	defer file.Close()

	for _, entryQuery := range hm.entries {
		entry := historyEntry{Query: entryQuery}
		data, err := json.Marshal(entry)
		if err == nil {
			_, _ = file.Write(append(data, '\n'))
		}
	}
}

func (hm *historyManager) prev(currentDraft string) (string, bool) {
	if len(hm.entries) == 0 || hm.index <= 0 {
		return "", false
	}

	if hm.index == len(hm.entries) {
		hm.draft = currentDraft
	}

	hm.index--
	return hm.entries[hm.index], true
}

func (hm *historyManager) next() (string, bool) {
	if hm.index >= len(hm.entries) {
		return "", false
	}

	hm.index++
	if hm.index == len(hm.entries) {
		return hm.draft, true
	}

	return hm.entries[hm.index], true
}
