package scanner

import "regexp"

var GenericHTTPPatterns = []*regexp.Regexp{
	regexp.MustCompile(`http\.Client`),
	regexp.MustCompile(`requests\.`),
	regexp.MustCompile(`axios\.`),
	regexp.MustCompile(`fetch\(`),
}

