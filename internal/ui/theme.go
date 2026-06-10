package ui

import "github.com/charmbracelet/lipgloss"

// Theme defines all colors for a complete UI theme.
// The entire interface (header, panels, list selection, action bar, logs,
// status messages, borders, etc.) derives exclusively from these values.
// This guarantees perfect adaptation when the user cycles themes.
type Theme struct {
	Name string

	// Accents (mascot-inspired where possible)
	Primary lipgloss.Color // main accent (used for keys, title, selection accent)
	Accent  lipgloss.Color // secondary
	Pink    lipgloss.Color
	Cyan    lipgloss.Color
	Green   lipgloss.Color
	Red     lipgloss.Color

	// Backgrounds - these are the key for "more color" and adaptation
	BgDark     lipgloss.Color // overall dark background
	BgPanel    lipgloss.Color // panels, details, logs area
	BgHeader   lipgloss.Color // top header bar
	BgAction   lipgloss.Color // bottom action bar

	// Selection
	SelectedBg lipgloss.Color // background of the currently selected row

	// Borders & text
	Border lipgloss.Color
	Text   lipgloss.Color // primary text
	Muted  lipgloss.Color // secondary / help text
}

// Predefined themes. All adapt the whole interface (backgrounds, selection, text, accents).
var (
	ThemeAxon = Theme{
		Name:       "Axon",
		Primary:    "#00D4FF",
		Accent:     "#00B8D4",
		Pink:       "#FF9EB5",
		Cyan:       "#00D4FF",
		Green:      "#04B575",
		Red:        "#FF5F5F",
		BgDark:     "#0F0F14",
		BgPanel:    "#1A1A20",
		BgHeader:   "#121216",
		BgAction:   "#121216",
		SelectedBg: "#1F2A2E",
		Border:     "#404040",
		Text:       "#EEEEEE",
		Muted:      "#888888",
	}

	ThemeMidnight = Theme{
		Name:       "Midnight",
		Primary:    "#7C9EFF",
		Accent:     "#5C7CFF",
		Pink:       "#C58CFF",
		Cyan:       "#7C9EFF",
		Green:      "#5EE2A0",
		Red:        "#FF6B6B",
		BgDark:     "#0A0A12",
		BgPanel:    "#14141E",
		BgHeader:   "#0F0F18",
		BgAction:   "#0F0F18",
		SelectedBg: "#1C2438",
		Border:     "#3A3A4A",
		Text:       "#E0E0F0",
		Muted:      "#777788",
	}

	ThemeHighContrast = Theme{
		Name:       "High Contrast",
		Primary:    "#00FFFF",
		Accent:     "#FFFFFF",
		Pink:       "#FF88FF",
		Cyan:       "#00FFFF",
		Green:      "#00FF88",
		Red:        "#FF4444",
		BgDark:     "#000000",
		BgPanel:    "#111111",
		BgHeader:   "#000000",
		BgAction:   "#000000",
		SelectedBg: "#222222",
		Border:     "#FFFFFF",
		Text:       "#FFFFFF",
		Muted:      "#AAAAAA",
	}

	// New richer themes
	ThemeDracula = Theme{
		Name:       "Dracula",
		Primary:    "#BD93F9",
		Accent:     "#FF79C6",
		Pink:       "#FF79C6",
		Cyan:       "#8BE9FD",
		Green:      "#50FA7B",
		Red:        "#FF5555",
		BgDark:     "#282A36",
		BgPanel:    "#343746",
		BgHeader:   "#21222C",
		BgAction:   "#21222C",
		SelectedBg: "#44475A",
		Border:     "#6272A4",
		Text:       "#F8F8F2",
		Muted:      "#6272A4",
	}

	ThemeSolarized = Theme{
		Name:       "Solarized",
		Primary:    "#268BD2",
		Accent:     "#2AA198",
		Pink:       "#D33682",
		Cyan:       "#2AA198",
		Green:      "#859900",
		Red:        "#DC322F",
		BgDark:     "#002B36",
		BgPanel:    "#073642",
		BgHeader:   "#001F27",
		BgAction:   "#001F27",
		SelectedBg: "#094352",
		Border:     "#586E75",
		Text:       "#FDF6E3",
		Muted:      "#839496",
	}

	ThemeNeon = Theme{
		Name:       "Neon",
		Primary:    "#00F5FF",
		Accent:     "#FF00AA",
		Pink:       "#FF00AA",
		Cyan:       "#00F5FF",
		Green:      "#39FF14",
		Red:        "#FF2E63",
		BgDark:     "#0D0D0D",
		BgPanel:    "#1A0033",
		BgHeader:   "#0A001A",
		BgAction:   "#0A001A",
		SelectedBg: "#330066",
		Border:     "#6600CC",
		Text:       "#E0E0FF",
		Muted:      "#AA88FF",
	}

	ThemeGruvbox = Theme{
		Name:       "Gruvbox",
		Primary:    "#83A598",
		Accent:     "#D3869B",
		Pink:       "#D3869B",
		Cyan:       "#8EC07C",
		Green:      "#B8BB26",
		Red:        "#FB4934",
		BgDark:     "#282828",
		BgPanel:    "#3C3836",
		BgHeader:   "#1D2021",
		BgAction:   "#1D2021",
		SelectedBg: "#504945",
		Border:     "#7C6F64",
		Text:       "#EBDBB2",
		Muted:      "#A89984",
	}

	ThemeCatppuccin = Theme{
		Name:       "Catppuccin",
		Primary:    "#89B4FA",
		Accent:     "#F5C2E7",
		Pink:       "#F5C2E7",
		Cyan:       "#74C7EC",
		Green:      "#A6E3A1",
		Red:        "#F38BA8",
		BgDark:     "#1E1E2E",
		BgPanel:    "#313244",
		BgHeader:   "#181825",
		BgAction:   "#181825",
		SelectedBg: "#45475A",
		Border:     "#585B70",
		Text:       "#CDD6F4",
		Muted:      "#A6ADC8",
	}

	ThemeNord = Theme{
		Name:       "Nord",
		Primary:    "#88C0D0",
		Accent:     "#B48EAD",
		Pink:       "#B48EAD",
		Cyan:       "#8FBCBB",
		Green:      "#A3BE8C",
		Red:        "#BF616A",
		BgDark:     "#2E3440",
		BgPanel:    "#3B4252",
		BgHeader:   "#242933",
		BgAction:   "#242933",
		SelectedBg: "#434C5E",
		Border:     "#4C566A",
		Text:       "#ECEFF4",
		Muted:      "#81A1C1",
	}

	ThemeTokyoNight = Theme{
		Name:       "Tokyo Night",
		Primary:    "#7AA2F7",
		Accent:     "#BB9AF7",
		Pink:       "#BB9AF7",
		Cyan:       "#7DCFFF",
		Green:      "#9ECE6A",
		Red:        "#F7768E",
		BgDark:     "#1A1B26",
		BgPanel:    "#24283B",
		BgHeader:   "#16161E",
		BgAction:   "#16161E",
		SelectedBg: "#343B58",
		Border:     "#414868",
		Text:       "#C0CAF5",
		Muted:      "#565F89",
	}

	ThemeRosePine = Theme{
		Name:       "Rose Pine",
		Primary:    "#9CCFD8",
		Accent:     "#C4A7E7",
		Pink:       "#C4A7E7",
		Cyan:       "#9CCFD8",
		Green:      "#9CCFD8",
		Red:        "#EB6F92",
		BgDark:     "#191724",
		BgPanel:    "#26233A",
		BgHeader:   "#13111E",
		BgAction:   "#13111E",
		SelectedBg: "#393552",
		Border:     "#524F67",
		Text:       "#E0DEF4",
		Muted:      "#908CAA",
	}

	ThemeEverforest = Theme{
		Name:       "Everforest",
		Primary:    "#7FBBB3",
		Accent:     "#D699B6",
		Pink:       "#D699B6",
		Cyan:       "#83C092",
		Green:      "#A7C080",
		Red:        "#E67E80",
		BgDark:     "#2D353B",
		BgPanel:    "#343F44",
		BgHeader:   "#232A2E",
		BgAction:   "#232A2E",
		SelectedBg: "#475258",
		Border:     "#4F5B58",
		Text:       "#D3C6AA",
		Muted:      "#859289",
	}

	ThemeOneDark = Theme{
		Name:       "One Dark",
		Primary:    "#61AFEF",
		Accent:     "#C678DD",
		Pink:       "#C678DD",
		Cyan:       "#56B6C2",
		Green:      "#98C379",
		Red:        "#E06C75",
		BgDark:     "#282C34",
		BgPanel:    "#3E4451",
		BgHeader:   "#21252B",
		BgAction:   "#21252B",
		SelectedBg: "#4B5263",
		Border:     "#5C6370",
		Text:       "#ABB2BF",
		Muted:      "#5C6370",
	}

	ThemeMonokai = Theme{
		Name:       "Monokai",
		Primary:    "#66D9EF",
		Accent:     "#F92672",
		Pink:       "#F92672",
		Cyan:       "#66D9EF",
		Green:      "#A6E22E",
		Red:        "#F92672",
		BgDark:     "#272822",
		BgPanel:    "#3E3D32",
		BgHeader:   "#1E1F1C",
		BgAction:   "#1E1F1C",
		SelectedBg: "#49483E",
		Border:     "#75715E",
		Text:       "#F8F8F2",
		Muted:      "#75715E",
	}
)

var allThemes = []Theme{
	ThemeAxon,
	ThemeMidnight,
	ThemeHighContrast,
	ThemeDracula,
	ThemeSolarized,
	ThemeNeon,
	ThemeGruvbox,
	ThemeCatppuccin,
	ThemeNord,
	ThemeTokyoNight,
	ThemeRosePine,
	ThemeEverforest,
	ThemeOneDark,
	ThemeMonokai,
}

// getThemeByName returns the theme or falls back to Axon.
func getThemeByName(name string) Theme {
	for _, t := range allThemes {
		if t.Name == name {
			return t
		}
	}
	return ThemeAxon
}

// nextTheme cycles to the next theme.
func nextTheme(current Theme) Theme {
	for i, t := range allThemes {
		if t.Name == current.Name {
			return allThemes[(i+1)%len(allThemes)]
		}
	}
	return ThemeAxon
}
