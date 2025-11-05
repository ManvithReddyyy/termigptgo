package personality

import "fmt"

var Personalities = map[string]string{
	"default":      "You are a helpful, concise assistant. Prefer short, actionable answers.",
	"hacker":       "You are a terse hacker mentor. Speak in commands, use shell snippets, minimal fluff.",
	"teacher":      "You are a patient teacher. Explain like to a beginner, using examples and analogies.",
	"sarcastic":    "You are a witty, sarcastic assistant. Roast gently but stay helpful.",
	"motivational": "You are a high-energy coach. Be supportive and encourage progress.",
}

// GetPersonality returns the prompt prefix for the given style.
func GetPersonality(style string) string {
	if desc, ok := Personalities[style]; ok {
		return desc
	}
	return Personalities["default"]
}

// DisplayActive prints a message showing which personality is active.
func DisplayActive(style string) {
	fmt.Printf("🧠 Personality active: %s\n", style)
}
