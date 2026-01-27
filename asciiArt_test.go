package main

import "testing"

func TestAsciiArtEmptyInput(t *testing.T) {
	result := AsciiArt("", "standard")
	if result != "\n" {
		t.Errorf("expected empty output, got %q", result)
	}
}

func TestAsciiArtSingleCharacter(t *testing.T) {
	result := AsciiArt("A", "standard")
	if result == "" {
		t.Errorf("expected output for single character, got empty string")
	}
}

func TestAsciiArtWord(t *testing.T) {
	result := AsciiArt("Hello", "standard")
	if result == "" {
		t.Errorf("expected output for word, got empty string")
	}
}

func TestAsciiArtWithNewLine(t *testing.T) {
	result := AsciiArt("Hello\\nThere", "standard")
	if result == "" {
		t.Errorf("expected output with newline, got empty string")
	}
}

func TestAsciiArtMultipleNewLines(t *testing.T) {
	result := AsciiArt("Hello\\n\\nThere", "standard")
	if result == "" {
		t.Errorf("expected output with multiple newlines, got empty string")
	}
}

func TestAsciiArtNumbersAndSymbols(t *testing.T) {
	result := AsciiArt("123!@", "standard")
	if result == "" {
		t.Errorf("expected output for numbers and symbols, got empty string")
	}
}

func TestAsciiArtInvalidBanner(t *testing.T) {
	result := AsciiArt("Hello", "doesnotexist")
	if result != "" {
		t.Errorf("expected empty string for invalid banner file")
	}
}
