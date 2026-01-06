package scanner

import "regexp"

var AIProviders = map[string][]*regexp.Regexp{
	"OpenAI": {
		regexp.MustCompile(`api\.openai\.com`),
		regexp.MustCompile(`openai\.OpenAI`),
	},
	"Anthropic": {
		regexp.MustCompile(`api\.anthropic\.com`),
	},
	"Google Gemini": {
		regexp.MustCompile(`generativelanguage\.googleapis\.com`),
	},
	"Azure OpenAI": {
		regexp.MustCompile(`\.openai\.azure\.com`),
	},
	"Mistral": {
		regexp.MustCompile(`api\.mistral\.ai`),
	},
	"Cohere": {
		regexp.MustCompile(`api\.cohere\.ai`),
	},
	"HuggingFace": {
		regexp.MustCompile(`api\.huggingface\.co`),
	},
}

