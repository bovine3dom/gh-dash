package theme

import (
	"image/color"

	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/compat"
	"charm.land/log/v2"

	"github.com/dlvhdr/gh-dash/v4/internal/config"
	"github.com/dlvhdr/gh-dash/v4/internal/tui/constants"
)

type Theme struct {
	SelectedBackground      color.Color // config.Theme.Colors.Background.Selected
	ReverseSelection        bool        // config.Theme.Colors.Background.Selected == terminal-reverse
	PrimaryBorder           color.Color // config.Theme.Colors.Border.Primary
	FaintBorder             color.Color // config.Theme.Colors.Border.Faint
	SecondaryBorder         color.Color // config.Theme.Colors.Border.Secondary
	FaintText               color.Color // config.Theme.Colors.Text.Faint
	PrimaryText             color.Color // config.Theme.Colors.Text.Primary
	SecondaryText           color.Color // config.Theme.Colors.Text.Secondary
	InvertedText            color.Color // config.Theme.Colors.Text.Inverted
	SuccessText             color.Color // config.Theme.Colors.Text.Success
	WarningText             color.Color // config.Theme.Colors.Text.Warning
	ErrorText               color.Color // config.Theme.Colors.Text.Error
	ActorText               color.Color // config.Theme.Colors.Text.Actor
	NewContributorIconColor color.Color // config.Theme.Colors.Icon.NewContributor
	ContributorIconColor    color.Color // config.Theme.Colors.Icon.Contributor
	CollaboratorIconColor   color.Color // config.Theme.Colors.Icon.Collaborator
	MemberIconColor         color.Color // config.Theme.Colors.Icon.Member
	OwnerIconColor          color.Color // config.Theme.Colors.Icon.Owner
	UnknownRoleIconColor    color.Color // config.Theme.Colors.Icon.UnknownRole
	NewContributorIcon      string      // config.Theme.Icons.NewContributor
	ContributorIcon         string      // config.Theme.Icons.Contributor
	CollaboratorIcon        string      // config.Theme.Icons.Collaborator
	MemberIcon              string      // config.Theme.Icons.Member
	OwnerIcon               string      // config.Theme.Icons.Owner
	UnknownRoleIcon         string      // config.Theme.Icons.UnknownRole
}

var DefaultTheme = &Theme{
	PrimaryBorder: compat.AdaptiveColor{
		Light: lipgloss.ANSIColor(8),
		Dark:  lipgloss.ANSIColor(8),
	},
	SecondaryBorder: compat.AdaptiveColor{
		Light: lipgloss.ANSIColor(8),
		Dark:  lipgloss.ANSIColor(7),
	},
	SelectedBackground: compat.AdaptiveColor{
		Light: lipgloss.ANSIColor(7),
		Dark:  lipgloss.ANSIColor(236),
	},
	FaintBorder: compat.AdaptiveColor{
		Light: lipgloss.ANSIColor(254),
		Dark:  lipgloss.ANSIColor(234),
	},
	PrimaryText: compat.AdaptiveColor{
		Light: lipgloss.ANSIColor(0),
		Dark:  lipgloss.ANSIColor(15),
	},
	SecondaryText: compat.AdaptiveColor{
		Light: lipgloss.ANSIColor(244),
		Dark:  lipgloss.ANSIColor(251),
	},
	FaintText: compat.AdaptiveColor{
		Light: lipgloss.ANSIColor(7),
		Dark:  lipgloss.ANSIColor(245),
	},
	InvertedText: compat.AdaptiveColor{
		Light: lipgloss.ANSIColor(15),
		Dark:  lipgloss.ANSIColor(236),
	},
	SuccessText: compat.AdaptiveColor{
		Light: lipgloss.ANSIColor(10),
		Dark:  lipgloss.ANSIColor(10),
	},
	WarningText: compat.AdaptiveColor{
		Light: lipgloss.ANSIColor(11),
		Dark:  lipgloss.ANSIColor(11),
	},
	ErrorText: compat.AdaptiveColor{
		Light: lipgloss.ANSIColor(1),
		Dark:  lipgloss.ANSIColor(9),
	},
	ActorText: compat.AdaptiveColor{
		Light: lipgloss.ANSIColor(244),
		Dark:  lipgloss.ANSIColor(251),
	}, // Same as SecondaryText
	NewContributorIconColor: compat.AdaptiveColor{
		Light: lipgloss.ANSIColor(77),
		Dark:  lipgloss.ANSIColor(77),
	},
	ContributorIconColor: compat.AdaptiveColor{
		Light: lipgloss.ANSIColor(75),
		Dark:  lipgloss.ANSIColor(75),
	},
	CollaboratorIconColor: compat.AdaptiveColor{
		Light: lipgloss.ANSIColor(178),
		Dark:  lipgloss.ANSIColor(178),
	},
	MemberIconColor: compat.AdaptiveColor{
		Light: lipgloss.ANSIColor(178),
		Dark:  lipgloss.ANSIColor(178),
	},
	OwnerIconColor: compat.AdaptiveColor{
		Light: lipgloss.ANSIColor(178),
		Dark:  lipgloss.ANSIColor(178),
	},
	UnknownRoleIconColor: compat.AdaptiveColor{
		Light: lipgloss.ANSIColor(178),
		Dark:  lipgloss.ANSIColor(178),
	},
	NewContributorIcon: constants.NewContributorIcon,
	ContributorIcon:    constants.ContributorIcon,
	CollaboratorIcon:   constants.CollaboratorIcon,
	MemberIcon:         constants.MemberIcon,
	OwnerIcon:          constants.OwnerIcon,
	UnknownRoleIcon:    constants.UnknownRoleIcon,
}

// SelectionStyle applies the selected-row background or terminal reverse video.
func (t Theme) SelectionStyle(style lipgloss.Style) lipgloss.Style {
	if t.ReverseSelection {
		return style.Reverse(true)
	}
	return style.Background(t.SelectedBackground)
}

// SelectionBorderStyle applies the selected-row effect to a label and its side borders.
func (t Theme) SelectionBorderStyle(style lipgloss.Style) lipgloss.Style {
	if t.ReverseSelection {
		return style.Reverse(true)
	}
	return style.
		BorderLeftBackground(t.SelectedBackground).
		BorderRightBackground(t.SelectedBackground)
}

// DarkColor returns a theme color's dark-background value when it is adaptive.
func DarkColor(c color.Color) color.Color {
	if adaptive, ok := c.(compat.AdaptiveColor); ok {
		return adaptive.Dark
	}
	return c
}

func ParseTheme(cfg *config.Config) Theme {
	parsedTheme := *DefaultTheme
	shimColor := func(value config.Color, fallback color.Color) color.Color {
		if value == "" {
			return fallback
		}
		if value == config.ColorTerminalDefault || value == config.ColorTerminalReverse {
			return lipgloss.NoColor{}
		}
		return compat.AdaptiveColor{
			Light: lipgloss.Color(string(value)),
			Dark:  lipgloss.Color(string(value)),
		}
	}
	shimIcon := func(icon string, fallback string) string {
		if icon != "" {
			return icon
		}
		return fallback
	}

	if cfg.Theme != nil && cfg.Theme.Colors != nil {
		selectedBackground := cfg.Theme.Colors.Inline.Background.Selected
		parsedTheme.ReverseSelection = selectedBackground == config.ColorTerminalReverse
		parsedTheme.SelectedBackground = shimColor(
			selectedBackground,
			parsedTheme.SelectedBackground,
		)
		parsedTheme.PrimaryBorder = shimColor(
			cfg.Theme.Colors.Inline.Border.Primary,
			parsedTheme.PrimaryBorder,
		)
		parsedTheme.FaintBorder = shimColor(
			cfg.Theme.Colors.Inline.Border.Faint,
			parsedTheme.FaintBorder,
		)
		parsedTheme.SecondaryBorder = shimColor(
			cfg.Theme.Colors.Inline.Border.Secondary,
			parsedTheme.SecondaryBorder,
		)
		parsedTheme.FaintText = shimColor(
			cfg.Theme.Colors.Inline.Text.Faint,
			parsedTheme.FaintText,
		)
		parsedTheme.PrimaryText = shimColor(
			cfg.Theme.Colors.Inline.Text.Primary,
			parsedTheme.PrimaryText,
		)
		parsedTheme.SecondaryText = shimColor(
			cfg.Theme.Colors.Inline.Text.Secondary,
			parsedTheme.SecondaryText,
		)
		parsedTheme.InvertedText = shimColor(
			cfg.Theme.Colors.Inline.Text.Inverted,
			parsedTheme.InvertedText,
		)
		parsedTheme.SuccessText = shimColor(
			cfg.Theme.Colors.Inline.Text.Success,
			parsedTheme.SuccessText,
		)
		parsedTheme.WarningText = shimColor(
			cfg.Theme.Colors.Inline.Text.Warning,
			parsedTheme.WarningText,
		)
		log.Debug("error text",
			"cfg",
			cfg.Theme.Colors.Inline.Text.Error,
			"default",
			parsedTheme.ErrorText,
		)
		parsedTheme.ErrorText = shimColor(
			cfg.Theme.Colors.Inline.Text.Error,
			parsedTheme.ErrorText,
		)
		parsedTheme.ActorText = shimColor(
			cfg.Theme.Colors.Inline.Text.Actor,
			parsedTheme.ActorText,
		)
		parsedTheme.NewContributorIconColor = shimColor(
			cfg.Theme.Colors.Inline.Icon.NewContributor,
			parsedTheme.NewContributorIconColor,
		)
		parsedTheme.ContributorIconColor = shimColor(
			cfg.Theme.Colors.Inline.Icon.Contributor,
			parsedTheme.ContributorIconColor,
		)
		parsedTheme.CollaboratorIconColor = shimColor(
			cfg.Theme.Colors.Inline.Icon.Collaborator,
			parsedTheme.CollaboratorIconColor,
		)
		parsedTheme.MemberIconColor = shimColor(
			cfg.Theme.Colors.Inline.Icon.Member,
			parsedTheme.MemberIconColor,
		)
		parsedTheme.OwnerIconColor = shimColor(
			cfg.Theme.Colors.Inline.Icon.Owner,
			parsedTheme.OwnerIconColor,
		)
	}

	if cfg.ShowAuthorIcons && cfg.Theme != nil && cfg.Theme.Icons != nil {
		parsedTheme.NewContributorIcon = shimIcon(
			cfg.Theme.Icons.Inline.NewContributor,
			parsedTheme.NewContributorIcon,
		)
		parsedTheme.ContributorIcon = shimIcon(
			cfg.Theme.Icons.Inline.Contributor,
			parsedTheme.ContributorIcon,
		)
		parsedTheme.CollaboratorIcon = shimIcon(
			cfg.Theme.Icons.Inline.Collaborator,
			parsedTheme.CollaboratorIcon,
		)
		parsedTheme.MemberIcon = shimIcon(
			cfg.Theme.Icons.Inline.Member,
			parsedTheme.MemberIcon,
		)
		parsedTheme.OwnerIcon = shimIcon(
			cfg.Theme.Icons.Inline.Owner,
			parsedTheme.OwnerIcon,
		)
		parsedTheme.UnknownRoleIcon = shimIcon(
			cfg.Theme.Icons.Inline.UnknownRole,
			parsedTheme.UnknownRoleIcon,
		)
	}

	return parsedTheme
}
