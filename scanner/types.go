package scanner

type Finding struct {
	Type     string `json:"type"`
	Provider string `json:"provider,omitempty"`
	File     string `json:"file"`
	Line     int    `json:"line,omitempty"`
	Match    string `json:"match,omitempty"`
	Severity string `json:"severity"`
}

type ScanResult struct {
	Findings []Finding `json:"findings"`
	RiskScore int      `json:"risk_score"`
}

