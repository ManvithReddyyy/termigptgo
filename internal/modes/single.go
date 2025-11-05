package modes

import (
	"termigpt/internal/api"
	"termigpt/internal/personality"
	"termigpt/internal/themes"

	"github.com/fatih/color"
)

func SinglePrompt(prompt string, toJapan, toClouds bool, style string) {
	themes.Banner(toJapan, toClouds, style)

	personality.DisplayActive(style)
	persona := personality.GetPersonality(style)

	color.HiCyan("💬 Asking Gemini: %s\n", prompt)
	answer := api.QueryGemini(persona + "\n\nUser: " + prompt)

	color.HiWhite("───────────────────────────────")
	color.HiBlue("%s\n", answer)
	color.HiWhite("───────────────────────────────")
}
