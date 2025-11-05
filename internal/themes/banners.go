package themes

import "github.com/fatih/color"

func Banner(toJapan, toClouds bool, style string) {
	if toClouds {
		color.HiCyan(`
╭──────────────────────────────────────────────╮
│  ☁️  TermiGPT — Dreamy Pastel Cloud CLI ☁️  │
│  💙 Light. Calm. Serene. Powered by Gemini. │
╰──────────────────────────────────────────────╯
`)
		return
	}

	if toJapan {
		color.Magenta(`
╭──────────────────────────────────────────────╮
│  🗾 ネオ東京 — TermiGPT                     │
│  ✨ 日本のAIターミナル  |  “NeoTokyo CLI”    │
╰──────────────────────────────────────────────╯
`)
		return
	}

	switch style {
	case "hacker":
		color.Green(`
╭──────────────────────────────╮
│  ⚙️ TermiGPT — Hacker Mode │
╰──────────────────────────────╯`)
	case "teacher":
		color.Yellow(`
╭──────────────────────────────╮
│  🍎 TermiGPT — Teacher Mode │
╰──────────────────────────────╯`)
	case "motivational":
		color.HiMagenta(`
╭──────────────────────────────╮
│  💪 TermiGPT — Coach Mode │
╰──────────────────────────────╯`)
	case "sarcastic":
		color.HiRed(`
╭──────────────────────────────╮
│  😏 TermiGPT — Sarcastic Mode │
╰──────────────────────────────╯`)
	default:
		color.Cyan(`
╭──────────────────────────────╮
│  🤖 TermiGPT — Gemini CLI │
╰──────────────────────────────╯`)
	}
}
