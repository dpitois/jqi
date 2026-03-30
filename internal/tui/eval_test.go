package tui

import (
	"testing"
)

func TestParseJSON(t *testing.T) {
	t.Run("valid JSON", func(t *testing.T) {
		input := []byte(`{"a": 1, "b": [2, 3]}`)
		_, err := parseJSON(input)
		if err != nil {
			t.Errorf("parseJSON() unexpected error: %v", err)
		}
	})

	t.Run("invalid JSON", func(t *testing.T) {
		input := []byte(`{"a": 1, "b": [2, 3`)
		_, err := parseJSON(input)
		if err == nil {
			t.Error("parseJSON() expected error for invalid JSON, got nil")
		}
	})
}

func TestEvaluateJQ(t *testing.T) {
	inputStr := `{
  "REFERENTIELS": {
    "Referentiel": {
      "Parametre": [
        {
          "CdParametre": "P1",
          "NomParametre": "Param 1"
        },
        {
          "CdParametre": "P2",
          "NomParametre": "Param 2"
        }
      ]
    }
  },
  "users": [
    {
      "id": 1,
      "name": "Alice"
    },
    {
      "id": 2,
      "name": "Bob"
    }
  ]
}`
	data, _ := parseJSON([]byte(inputStr))

	tests := []struct {
		name    string
		query   string
		want    string
		wantErr bool
	}{
		{
			name:  "multiline query with pipes",
			query: ".REFERENTIELS |\n.Referentiel |\n.Parametre[] |\n{CdParametre, NomParametre}",
			want: `{` + "\n" + `  "CdParametre": "P1",` + "\n" + `  "NomParametre": "Param 1"` + "\n" + `}` + "\n" + `{` + "\n" + `  "CdParametre": "P2",` + "\n" + `  "NomParametre": "Param 2"` + "\n" + `}`,
		},
		{
			name:  "identity query",
			query: ".",
			want:  inputStr,
		},
		{
			name:  "filter keys",
			query: ".users[].name",
			want:  `"Alice"` + "\n" + `"Bob"`,
		},
		{
			name:  "empty query defaults to .",
			query: "",
			want:  inputStr,
		},
		{
			name:    "invalid query",
			query:   ".users[",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, got, err := evaluateJQ(tt.query, data)
			if (err != nil) != tt.wantErr {
				t.Errorf("evaluateJQ() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("%s: evaluateJQ() = %s, want %s", tt.name, got, tt.want)
			}
		})
	}
}
