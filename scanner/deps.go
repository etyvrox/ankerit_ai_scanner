package scanner

import (
	"os"
	"strings"
)

var AIDeps = []string{
	"openai",
	"anthropic",
	"google-generativeai",
	"mistralai",
	"cohere",
	"transformers",
}

func ScanDeps(path string) []Finding {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	content := string(data)

	var findings []Finding
	for _, dep := range AIDeps {
		if strings.Contains(content, dep) {
			findings = append(findings, Finding{
				Type: "dependency",
				Provider: dep,
				File: path,
				Severity: "medium",
			})
		}
	}
	return findings
}

