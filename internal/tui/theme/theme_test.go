package theme

import (
	"image/color"
	"testing"

	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/compat"
	"charm.land/log/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/require"

	"github.com/dlvhdr/gh-dash/v4/internal/config"
)

func init() {
	log.SetLevel(log.ErrorLevel)
}

func TestTheme(t *testing.T) {
	t.Run("Should use the configured colors", func(t *testing.T) {
		colors := config.ColorThemeConfig{
			Inline: config.ColorTheme{
				Text: config.ColorThemeText{
					Primary:   "#FF0000",
					Secondary: "",
					Inverted:  "",
					Faint:     "",
					Warning:   "",
					Success:   "",
					Error:     "",
				},
			},
		}
		thm := config.ThemeConfig{
			Colors: &colors,
		}
		cfg := config.Config{
			Theme: &thm,
		}

		parsed := ParseTheme(&cfg)
		primaryText := parsed.PrimaryText.(compat.AdaptiveColor)
		require.Equal(t, color.RGBA{R: 0xff, G: 0x0, B: 0x0, A: 0xff}, primaryText.Dark)
	})

	t.Run("Should use ANSI color indices", func(t *testing.T) {
		colors := config.ColorThemeConfig{
			Inline: config.ColorTheme{
				Text: config.ColorThemeText{
					Primary: "12",
				},
			},
		}
		thm := config.ThemeConfig{
			Colors: &colors,
		}
		cfg := config.Config{
			Theme: &thm,
		}

		parsed := ParseTheme(&cfg)
		primaryText := parsed.PrimaryText.(compat.AdaptiveColor)
		require.Equal(t, ansi.BasicColor(12), primaryText.Light)
		require.Equal(t, ansi.BasicColor(12), primaryText.Dark)
	})

	t.Run("Should use terminal reverse for selection when configured", func(t *testing.T) {
		colors := config.ColorThemeConfig{
			Inline: config.ColorTheme{
				Background: config.ColorThemeBackground{
					Selected: config.ColorTerminalReverse,
				},
			},
		}
		parsed := ParseTheme(&config.Config{
			Theme: &config.ThemeConfig{Colors: &colors},
		})

		require.True(t, parsed.ReverseSelection)
		require.True(t, parsed.SelectionStyle(lipgloss.NewStyle()).GetReverse())
	})

	t.Run("Should use terminal defaults when configured", func(t *testing.T) {
		defaults := *DefaultTheme
		colors := config.ColorThemeConfig{
			Inline: config.ColorTheme{
				Text: config.ColorThemeText{
					Primary: config.ColorTerminalDefault,
				},
				Background: config.ColorThemeBackground{
					Selected: config.ColorTerminalDefault,
				},
			},
		}
		cfg := config.Config{
			Theme: &config.ThemeConfig{Colors: &colors},
		}

		parsed := ParseTheme(&cfg)
		require.Equal(t, lipgloss.NoColor{}, parsed.PrimaryText)
		require.Equal(t, lipgloss.NoColor{}, parsed.SelectedBackground)
		require.Equal(t, "text", lipgloss.NewStyle().Foreground(parsed.PrimaryText).Render("text"))
		require.Equal(t, "text", lipgloss.NewStyle().Background(parsed.SelectedBackground).Render("text"))

		fallback := ParseTheme(&config.Config{
			Theme: &config.ThemeConfig{Colors: &config.ColorThemeConfig{}},
		})
		require.Equal(t, defaults.PrimaryText, fallback.PrimaryText)
		require.Equal(t, defaults.SelectedBackground, fallback.SelectedBackground)
	})
}
