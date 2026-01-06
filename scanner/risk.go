package scanner

func CalculateRisk(findings []Finding) int {
	score := 0
	for _, f := range findings {
		switch f.Severity {
		case "critical":
			score += 50
		case "high":
			score += 20
		case "medium":
			score += 10
		}
	}
	return score
}

