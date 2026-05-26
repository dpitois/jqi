package tui

import (
	"reflect"
	"testing"
)

func TestExtractKeys(t *testing.T) {
	tests := []struct {
		name string
		data interface{}
		want []string
	}{
		{
			name: "nil input",
			data: nil,
			want: []string{},
		},
		{
			name: "empty object",
			data: map[string]interface{}{},
			want: []string{},
		},
		{
			name: "simple object",
			data: map[string]interface{}{"a": 1, "b": 2},
			want: []string{"a", "b"},
		},
		{
			name: "nested object (context-aware, no recursion)",
			data: map[string]interface{}{
				"a": map[string]interface{}{"c": 3},
				"b": 2,
			},
			want: []string{"a", "b"},
		},
		{
			name: "array of objects",
			data: []interface{}{
				map[string]interface{}{"id": 1, "name": "foo"},
				map[string]interface{}{"id": 2, "age": 30},
			},
			want: []string{"age", "id", "name"},
		},
		{
			name: "nested arrays with objects",
			data: []interface{}{
				[]interface{}{
					map[string]interface{}{"x": 1},
				},
				map[string]interface{}{"y": 2},
			},
			want: []string{"x", "y"},
		},
		{
			name: "mixed types in array",
			data: []interface{}{
				map[string]interface{}{"key1": "val"},
				"not-an-object",
				123,
			},
			want: []string{"key1"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := extractKeys(tt.data)
			// Ensure we don't fail on nil vs empty slice comparison
			if len(got) == 0 && len(tt.want) == 0 {
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("extractKeys() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSuggestKeys(t *testing.T) {
	keys := []string{"age", "id", "name", "nationality"}

	tests := []struct {
		name   string
		prefix string
		want   []string
	}{
		{
			name:   "exact match",
			prefix: "age",
			want:   []string{"age"},
		},
		{
			name:   "partial match prefix",
			prefix: "na",
			want:   []string{"name", "nationality"},
		},
		{
			name:   "substring match suffix",
			prefix: "ity",
			want:   []string{"nationality"},
		},
		{
			name:   "substring match middle",
			prefix: "ona",
			want:   []string{"nationality"},
		},
		{
			name:   "case insensitivity",
			prefix: "aGe",
			want:   []string{"age"},
		},
		{
			name:   "case insensitivity substring",
			prefix: "iTy",
			want:   []string{"nationality"},
		},
		{
			name:   "no match",
			prefix: "z",
			want:   nil,
		},
		{
			name:   "empty prefix matches all",
			prefix: "",
			want:   []string{"age", "id", "name", "nationality"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := suggestKeys(keys, tt.prefix)
			if len(got) == 0 && len(tt.want) == 0 {
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("suggestKeys() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetCompletionContext(t *testing.T) {
	tests := []struct {
		name       string
		text       string
		cursor     int
		wantDotIdx int
		wantPrefix string
	}{
		{
			name:       "simple dot",
			text:       ".u",
			cursor:     2,
			wantDotIdx: 0,
			wantPrefix: "u",
		},
		{
			name:       "dot in path",
			text:       ".users[0].n",
			cursor:     11,
			wantDotIdx: 9,
			wantPrefix: "n",
		},
		{
			name:       "cursor at dot",
			text:       ".users.",
			cursor:     7,
			wantDotIdx: 6,
			wantPrefix: "",
		},
		{
			name:       "no dot before cursor",
			text:       "users",
			cursor:     5,
			wantDotIdx: -1,
			wantPrefix: "",
		},
		{
			name:       "dot after brackets",
			text:       ".users[].na",
			cursor:     11,
			wantDotIdx: 8,
			wantPrefix: "na",
		},
		{
			name:       "invalid character in prefix breaks context",
			text:       ".users.na!",
			cursor:     10,
			wantDotIdx: -1,
			wantPrefix: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotDotIdx, gotPrefix := getCompletionContext(tt.text, tt.cursor)
			if gotDotIdx != tt.wantDotIdx || gotPrefix != tt.wantPrefix {
				t.Errorf("getCompletionContext() = (%v, %q), want (%v, %q)", 
					gotDotIdx, gotPrefix, tt.wantDotIdx, tt.wantPrefix)
			}
		})
	}
}

func TestFuzzyMatch(t *testing.T) {
	tests := []struct {
		name    string
		target  string
		pattern string
		want    bool
	}{
		{
			name:    "empty pattern",
			target:  ".users[0].id",
			pattern: "",
			want:    true,
		},
		{
			name:    "spaces only pattern",
			target:  ".users[0].id",
			pattern: "   ",
			want:    true,
		},
		{
			name:    "exact match",
			target:  ".users[0].id",
			pattern: ".users[0].id",
			want:    true,
		},
		{
			name:    "simple substring",
			target:  ".users[0].id",
			pattern: "users",
			want:    true,
		},
		{
			name:    "fuzzy match prefix",
			target:  ".users[0].id",
			pattern: "usr",
			want:    true,
		},
		{
			name:    "fuzzy match case insensitivity",
			target:  ".users[0].id",
			pattern: "UsR",
			want:    true,
		},
		{
			name:    "fuzzy match multi-word ordered",
			target:  ".users[0].id",
			pattern: "usr id",
			want:    true,
		},
		{
			name:    "fuzzy match multi-word unordered",
			target:  ".users[0].id",
			pattern: "id usr",
			want:    true,
		},
		{
			name:    "no match",
			target:  ".users[0].id",
			pattern: "nomatch",
			want:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := fuzzyMatch(tt.target, tt.pattern)
			if got != tt.want {
				t.Errorf("fuzzyMatch(%q, %q) = %v, want %v", tt.target, tt.pattern, got, tt.want)
			}
		})
	}
}
