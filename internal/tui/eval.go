package tui

import (
	"encoding/json"
	"strings"

	"github.com/itchyny/gojq"
)

// evaluateJQ parses the query and executes it against the input data.
// It returns the raw results, a formatted JSON string, or an error.
func evaluateJQ(queryStr string, input interface{}) ([]interface{}, string, error) {
	if queryStr == "" {
		queryStr = "."
	}

	query, err := gojq.Parse(queryStr)
	if err != nil {
		return nil, "", err
	}

	iter := query.Run(input)
	var rawResults []interface{}
	var results []string

	for {
		v, ok := iter.Next()
		if !ok {
			break
		}
		if err, ok := v.(error); ok {
			return nil, "", err
		}

		rawResults = append(rawResults, v)
		res, err := json.MarshalIndent(v, "", "  ")
		if err != nil {
			return nil, "", err
		}
		results = append(results, string(res))
	}

	return rawResults, strings.Join(results, "\n"), nil
}

// parseJSON attempts to parse the input bytes into a Go interface.
func parseJSON(input []byte) (interface{}, error) {
	var data interface{}
	if err := json.Unmarshal(input, &data); err != nil {
		return nil, err
	}
	return data, nil
}
