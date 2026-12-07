package ui

var (
	// Source: https://github.com/morhetz/gruvbox#palette
	gruvboxDark = Theme{
		Name: "gruvbox-dark", Bg: "#282828", Panel: "#1D2021", Border: "#504945", Selection: "#3C3836",
		Text: "#EBDBB2", Muted: "#A89984", Accent: "#FE8019", Match: "#FABD2F",
		Live: "#B8BB26", Stale: "#D79921", Gone: "#A89984",
		AgentClaude: "#FE8019", AgentCodex: "#83A598", AgentCopilot: "#8EC07C", AgentGemini: "#D3869B", AgentGrok: "#B16286",
	}
	gruvboxLight = Theme{
		Name: "gruvbox-light", Bg: "#FBF1C7", Panel: "#F9F5D7", Border: "#D5C4A1", Selection: "#EBDBB2",
		Text: "#3C3836", Muted: "#665C54", Accent: "#AF3A03", Match: "#9D0006",
		Live: "#79740E", Stale: "#B57614", Gone: "#665C54",
		AgentClaude: "#AF3A03", AgentCodex: "#076678", AgentCopilot: "#427B58", AgentGemini: "#8F3F71", AgentGrok: "#B16286",
	}

	// Source: https://rosepinetheme.com/palette
	rosePine = Theme{
		Name: "rose-pine", Bg: "#191724", Panel: "#1F1D2E", Border: "#524F67", Selection: "#403D52",
		Text: "#E0DEF4", Muted: "#908CAA", Accent: "#C4A7E7", Match: "#F6C177",
		Live: "#9CCFD8", Stale: "#F6C177", Gone: "#908CAA",
		AgentClaude: "#EBBCBA", AgentCodex: "#9CCFD8", AgentCopilot: "#31748F", AgentGemini: "#EB6F92", AgentGrok: "#C4A7E7",
	}
	// Muted darkens subtle #797593 to pass 4.5:1. Only pine passes, so accent and match share it.
	rosePineDawn = Theme{
		Name: "rose-pine-dawn", Bg: "#FAF4ED", Panel: "#FFFAF3", Border: "#CECACD", Selection: "#DFDAD9",
		Text: "#575279", Muted: "#6E6A88", Accent: "#286983", Match: "#286983",
		Live: "#56949F", Stale: "#EA9D34", Gone: "#6E6A88",
		AgentClaude: "#D7827E", AgentCodex: "#286983", AgentCopilot: "#56949F", AgentGemini: "#B4637A", AgentGrok: "#907AA9",
	}

	// Source: https://ethanschoonover.com/solarized/#the-values
	solarizedDark = Theme{
		Name: "solarized-dark", Bg: "#002B36", Panel: "#073642", Border: "#586E75", Selection: "#073642",
		Text: "#93A1A1", Muted: "#839496", Accent: "#B58900", Match: "#2AA198",
		Live: "#859900", Stale: "#CB4B16", Gone: "#839496",
		AgentClaude: "#CB4B16", AgentCodex: "#268BD2", AgentCopilot: "#2AA198", AgentGemini: "#D33682", AgentGrok: "#6C71C4",
	}
	// Muted darkens base00 #657B83 to pass 4.5:1. No accent hue passes, so accent and match use base02 and base03.
	solarizedLight = Theme{
		Name: "solarized-light", Bg: "#FDF6E3", Panel: "#EEE8D5", Border: "#93A1A1", Selection: "#EEE8D5",
		Text: "#586E75", Muted: "#5E747B", Accent: "#073642", Match: "#002B36",
		Live: "#859900", Stale: "#B58900", Gone: "#5E747B",
		AgentClaude: "#CB4B16", AgentCodex: "#268BD2", AgentCopilot: "#2AA198", AgentGemini: "#D33682", AgentGrok: "#6C71C4",
	}
)
