package scanner

import (
	"math"
	"regexp"
)

var KeyPatterns = map[string]*regexp.Regexp{
	"OpenAI":     regexp.MustCompile(`sk-[A-Za-z0-9]{20,}`),
	"Anthropic": regexp.MustCompile(`anthropic-[A-Za-z0-9]{20,}`),
	"Google":    regexp.MustCompile(`AIza[0-9A-Za-z\-_]{35}`),
}

func ShannonEntropy(s string) float64 {
	m := map[rune]float64{}
	for _, c := range s {
		m[c]++
	}
	var entropy float64
	for _, v := range m {
		p := v / float64(len(s))
		entropy -= p * math.Log2(p)
	}
	return entropy
}

