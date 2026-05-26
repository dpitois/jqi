package tui

import (
	"sort"
	"strings"
)

// extractKeys extracts unique keys from the current result context.
// It is context-aware: it finds keys of the current object(s) or 
// elements of current array(s), but doesn't recurse deep into children.
func extractKeys(data interface{}) []string {
	keySet := make(map[string]struct{})
	
	switch v := data.(type) {
	case []interface{}:
		for _, item := range v {
			collectKeys(item, keySet)
		}
	default:
		collectKeys(v, keySet)
	}

	keys := make([]string, 0, len(keySet))
	for k := range keySet {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func collectKeys(data interface{}, keySet map[string]struct{}) {
	switch v := data.(type) {
	case map[string]interface{}:
		for k := range v {
			if len(k) > 0 {
				keySet[k] = struct{}{}
			}
		}
	case []interface{}:
		// If it's an array, we want the keys of its elements
		for _, item := range v {
			collectKeys(item, keySet)
		}
	}
}

// suggestKeys returns keys that contain the given prefix case-insensitively.
func suggestKeys(keys []string, prefix string) []string {
	if prefix == "" {
		return keys
	}
	var suggestions []string
	lowerPrefix := strings.ToLower(prefix)
	for _, k := range keys {
		if strings.Contains(strings.ToLower(k), lowerPrefix) {
			suggestions = append(suggestions, k)
		}
	}
	return suggestions
}

// getCompletionContext finds the last dot before the cursor and returns the prefix.
func getCompletionContext(text string, cursor int) (int, string) {
	if cursor == 0 {
		return -1, ""
	}

	// 1. Find the start of the current segment (prefix)
	// We go back as long as we have key characters.
	i := cursor - 1
	for i >= 0 && isKeyChar(text[i]) {
		i--
	}
	
	prefix := text[i+1 : cursor]
	
	// 2. Now we should be at a dot, or some whitespace/newline before a dot.
	// JQ allows whitespace between segments in some contexts, but let's at least
	// allow newlines and spaces to find the dot on a previous line.
	for i >= 0 && (text[i] == ' ' || text[i] == '\n' || text[i] == '\t') {
		i--
	}

	if i >= 0 && text[i] == '.' {
		return i, prefix
	}

	return -1, ""
}

func isKeyChar(r byte) bool {
	// Support alphanumeric, underscores, hyphens, and common JSON key symbols
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || r == '-' || r == '@' || r == '$'
}
