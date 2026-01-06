package scanner

import (
	"bufio"
	"os"
	"path/filepath"
)

var Extensions = map[string]bool{
	".go": true, ".py": true, ".js": true, ".ts": true,
	".json": true, ".yml": true, ".yaml": true,
	".env": true,
}

func Run(root string) ScanResult {
	var findings []Finding

	filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if info == nil || info.IsDir() {
			return nil
		}

		if Extensions[filepath.Ext(path)] {
			findings = append(findings, ScanFile(path)...)
		}

		switch filepath.Base(path) {
		case "package.json", "requirements.txt", "go.mod":
			findings = append(findings, ScanDeps(path)...)
		}
		return nil
	})

	score := CalculateRisk(findings)
	return ScanResult{Findings: findings, RiskScore: score}
}

func ScanFile(path string) []Finding {
	file, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer file.Close()

	var findings []Finding
	scanner := bufio.NewScanner(file)

	line := 0
	for scanner.Scan() {
		line++
		text := scanner.Text()

		for provider, patterns := range AIProviders {
			for _, p := range patterns {
				if p.MatchString(text) {
					findings = append(findings, Finding{
						Type: "endpoint",
						Provider: provider,
						File: path,
						Line: line,
						Match: text,
						Severity: "high",
					})
				}
			}
		}

		for prov, re := range KeyPatterns {
			if re.MatchString(text) && ShannonEntropy(text) > 4.5 {
				findings = append(findings, Finding{
					Type: "secret",
					Provider: prov,
					File: path,
					Line: line,
					Severity: "critical",
				})
			}
		}
	}
	return findings
}

