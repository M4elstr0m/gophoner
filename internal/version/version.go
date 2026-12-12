package version

import (
	"runtime/debug"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

const (
	AUTHOR   = "M4elstr0m"
	APP_NAME = "gophoner"
)

var (
	APP_NAME_STYLED string = lipgloss.NewStyle().Bold(true).Render(APP_NAME)
	AUTHOR_STYLED   string = lipgloss.NewStyle().Bold(true).Render(AUTHOR)

	Version string = "v?.?.?"
	Commit  string = "none"
	Date    string = "unknown"
)

func init() {
	if Version != "v?.?.?" {
		return
	}
	info, ok := debug.ReadBuildInfo()
	if !ok || info.Main.Version == "" || info.Main.Version == "(devel)" {
		return
	}
	Version = strings.TrimPrefix(info.Main.Version, "v")
}
