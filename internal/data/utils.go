package data

import (
	"time"

	"charm.land/lipgloss/v2"

	"github.com/dlvhdr/gh-dash/v4/internal/tui/theme"
)

type RowData interface {
	GetRepoNameWithOwner() string
	GetTitle() string
	GetNumber() int
	GetUrl() string
	GetUpdatedAt() time.Time
}

func GetAuthorRoleIcon(role string, theme theme.Theme) string {
	// https://docs.github.com/en/graphql/reference/enums#commentauthorassociation
	switch role {
	case "FIRST_TIMER", "FIRST_TIME_CONTRIBUTOR", "NONE":
		return lipgloss.NewStyle().
			Foreground(theme.NewContributorIconColor).
			Render(theme.NewContributorIcon)
	case "COLLABORATOR":
		return lipgloss.NewStyle().
			Foreground(theme.CollaboratorIconColor).
			Render(theme.CollaboratorIcon)
	case "CONTRIBUTOR":
		return lipgloss.NewStyle().
			Foreground(theme.ContributorIconColor).
			Render(theme.ContributorIcon)
	case "MEMBER":
		return lipgloss.NewStyle().
			Foreground(theme.MemberIconColor).
			Render(theme.MemberIcon)
	case "OWNER":
		return lipgloss.NewStyle().
			Foreground(theme.OwnerIconColor).
			Render(theme.OwnerIcon)
	default:
		return lipgloss.NewStyle().
			Foreground(theme.UnknownRoleIconColor).
			Render(theme.UnknownRoleIcon)
	}
}
