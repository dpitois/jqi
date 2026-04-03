package main

import (
	"os"
	"testing"
)

func TestReadInput(t *testing.T) {
	t.Run("read from file argument", func(t *testing.T) {
		content := []byte(`{"hello": "world"}`)
		tmpfile, err := os.CreateTemp("", "test*.json")
		if err != nil {
			t.Fatal(err)
		}
		defer os.Remove(tmpfile.Name())

		if _, err := tmpfile.Write(content); err != nil {
			t.Fatal(err)
		}
		if err := tmpfile.Close(); err != nil {
			t.Fatal(err)
		}

		// Use a dummy file for stdin that acts like a terminal (char device)
		// On most systems, /dev/null is a char device
		stdin, err := os.Open("/dev/null")
		if err != nil {
			t.Skip("Skipping stdin test: /dev/null not accessible")
		}
		defer stdin.Close()

		got, err := readInput(stdin, []string{"jqi", tmpfile.Name()})
		if err != nil {
			t.Errorf("readInput() error = %v", err)
			return
		}
		if string(got) != string(content) {
			t.Errorf("readInput() = %s, want %s", got, content)
		}
	})

	t.Run("no input provided", func(t *testing.T) {
		stdin, err := os.Open("/dev/null")
		if err != nil {
			t.Skip("Skipping test: /dev/null not accessible")
		}
		defer stdin.Close()

		_, err = readInput(stdin, []string{"jqi"})
		if err == nil {
			t.Error("readInput() expected error, got nil")
		}
	})
}
