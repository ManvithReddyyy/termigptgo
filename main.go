package main

import (
	"fmt"
	"os"
	"strings"

	"termigpt/internal/modes"
	"termigpt/internal/personality"
	"termigpt/internal/themes"
)

func main() {
	args := os.Args[1:]
	toJapan := false
	toClouds := false
	style := "default"

	filteredArgs := []string{}
	for _, arg := range args {
		switch {
		case arg == "--toJapan":
			toJapan = true
		case arg == "--toClouds":
			toClouds = true
		case strings.HasPrefix(arg, "--style="):
			style = strings.TrimPrefix(arg, "--style=")
		default:
			filteredArgs = append(filteredArgs, arg)
		}
	}
	args = filteredArgs

	// 🧠 Show active personality
	personality.DisplayActive(style)

	// 💬 Chat mode
	if len(args) > 0 && args[0] == "--chat" {
		modes.ChatMode(toJapan, toClouds, style)
		return
	}

	// ℹ️ Help / usage info
	if len(args) == 0 {
		themes.Banner(toJapan, toClouds, style)
		fmt.Println("Usage:")
		fmt.Println("  termigpt \"your question\" --style=hacker")
		fmt.Println("  termigpt --chat --toClouds --style=teacher")
		fmt.Println("  termigpt --chat --toJapan --style=motivational")
		return
	}

	// 🧩 Single prompt mode
	prompt := strings.Join(args, " ")
	modes.SinglePrompt(prompt, toJapan, toClouds, style)
}
