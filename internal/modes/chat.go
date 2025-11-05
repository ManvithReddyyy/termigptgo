package modes

import (
	"bufio"
	"os"
	"strings"

	"termigpt/internal/api"
	"termigpt/internal/personality"
	"termigpt/internal/themes"

	"github.com/fatih/color"
)

func ChatMode(toJapan, toClouds bool, style string) {
	themes.Banner(toJapan, toClouds, style)
	personality.DisplayActive(style)
	persona := personality.GetPersonality(style)

	reader := bufio.NewReader(os.Stdin)
	context := ""

	color.HiCyan("💭 Chat Mode — [%s personality]\n", style)
	color.HiWhite("Type ':exit' to quit, ':clear' to reset.\n")

	for {
		color.HiWhite("you › ")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		if input == ":exit" {
			color.HiCyan("👋 Goodbye!\n")
			break
		}

		if input == ":clear" {
			context = ""
			color.Yellow("↺ Context cleared.\n")
			continue
		}

		context += "\nUser: " + input
		answer := api.QueryGemini(persona + context)

		color.HiBlue("💡 %s\n", answer)
		context += "\nAI: " + answer
	}
}
