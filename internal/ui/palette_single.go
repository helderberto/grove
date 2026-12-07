package ui

var (
	// Source: https://www.nordtheme.com/docs/colors-and-palettes
	// Muted lightens nord3 #4C566A to pass 4.5:1.
	nord = Theme{
		Name: "nord", Bg: "#2E3440", Panel: "#3B4252", Border: "#4C566A", Selection: "#434C5E",
		Text: "#D8DEE9", Muted: "#97A0B3", Accent: "#88C0D0", Match: "#EBCB8B",
		Live: "#A3BE8C", Stale: "#D08770", Gone: "#97A0B3",
		AgentClaude: "#D08770", AgentCodex: "#81A1C1", AgentCopilot: "#8FBCBB", AgentGemini: "#B48EAD", AgentGrok: "#5E81AC",
	}

	// Source: https://spec.draculatheme.com
	// Muted lightens comment #6272A4 to pass 4.5:1.
	dracula = Theme{
		Name: "dracula", Bg: "#282A36", Panel: "#21222C", Border: "#6272A4", Selection: "#44475A",
		Text: "#F8F8F2", Muted: "#8A97C4", Accent: "#BD93F9", Match: "#F1FA8C",
		Live: "#50FA7B", Stale: "#FFB86C", Gone: "#8A97C4",
		AgentClaude: "#FFB86C", AgentCodex: "#8BE9FD", AgentCopilot: "#50FA7B", AgentGemini: "#FF79C6", AgentGrok: "#BD93F9",
	}

	// Source: https://github.com/folke/tokyonight.nvim/blob/main/extras/lua/tokyonight_night.lua
	// Muted lightens dark5 #737AA2 to pass 4.5:1.
	tokyoNight = Theme{
		Name: "tokyo-night", Bg: "#1A1B26", Panel: "#16161E", Border: "#414868", Selection: "#283457",
		Text: "#C0CAF5", Muted: "#7F86AE", Accent: "#7AA2F7", Match: "#E0AF68",
		Live: "#9ECE6A", Stale: "#FF9E64", Gone: "#7F86AE",
		AgentClaude: "#FF9E64", AgentCodex: "#7AA2F7", AgentCopilot: "#73DACA", AgentGemini: "#BB9AF7", AgentGrok: "#7DCFFF",
	}

	// Source: https://github.com/sainnhe/everforest/blob/master/palette.md
	everforestDark = Theme{
		Name: "everforest-dark", Bg: "#2D353B", Panel: "#232A2E", Border: "#475258", Selection: "#543A48",
		Text: "#D3C6AA", Muted: "#9DA9A0", Accent: "#A7C080", Match: "#DBBC7F",
		Live: "#83C092", Stale: "#E69875", Gone: "#9DA9A0",
		AgentClaude: "#E69875", AgentCodex: "#7FBBB3", AgentCopilot: "#83C092", AgentGemini: "#D699B6", AgentGrok: "#E67E80",
	}

	// Source: https://github.com/rebelot/kanagawa.nvim/blob/master/lua/kanagawa/colors.lua
	// Muted lightens fujiGray #727169 to pass 4.5:1.
	kanagawa = Theme{
		Name: "kanagawa", Bg: "#1F1F28", Panel: "#16161D", Border: "#54546D", Selection: "#223249",
		Text: "#DCD7BA", Muted: "#8E8D84", Accent: "#7E9CD8", Match: "#E6C384",
		Live: "#98BB6C", Stale: "#FF9E3B", Gone: "#8E8D84",
		AgentClaude: "#FFA066", AgentCodex: "#7FB4CA", AgentCopilot: "#7AA89F", AgentGemini: "#D27E99", AgentGrok: "#957FB8",
	}

	// Source: https://github.com/atom/atom/blob/master/packages/one-dark-syntax/styles/colors.less
	// Muted lightens mono-2 #828997 to pass 4.5:1.
	oneDark = Theme{
		Name: "one-dark", Bg: "#282C34", Panel: "#21252B", Border: "#4B5263", Selection: "#3E4451",
		Text: "#ABB2BF", Muted: "#9198A6", Accent: "#61AFEF", Match: "#E5C07B",
		Live: "#98C379", Stale: "#D19A66", Gone: "#9198A6",
		AgentClaude: "#D19A66", AgentCodex: "#61AFEF", AgentCopilot: "#56B6C2", AgentGemini: "#C678DD", AgentGrok: "#E06C75",
	}
)
