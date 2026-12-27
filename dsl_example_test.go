package main

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestDSLExampleUsesPlaceholderAPIKey(t *testing.T) {
	data, err := os.ReadFile("dsl.go")
	if err != nil {
		t.Fatal(err)
	}

	firstLine := strings.SplitN(string(data), "\n", 2)[0]
	if !strings.Contains(firstLine, "apikey: YOUR_API_KEY") {
		t.Fatal("dsl.go curl example should use the YOUR_API_KEY placeholder")
	}

	re := regexp.MustCompile(`(?i)apikey:\s*([A-Za-z0-9_\-]{16,})`)
	match := re.FindStringSubmatch(firstLine)
	if match != nil && match[1] != "YOUR_API_KEY" {
		t.Fatal("dsl.go curl example appears to contain a live API key")
	}
}
