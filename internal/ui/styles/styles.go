package styles

import (
	"github.com/charmbracelet/lipgloss"
	"github.com/zanguish/govm/internal/state"
)

type State = state.State

const (
	StateLoading     = state.Loading
	StateIdle        = state.Idle
	StateCommand     = state.Command
	StateExecute     = state.Execute
	StateDownloading = state.Downloading
	StateInstalling  = state.Installing
	StateError       = state.Error
	StateSuccess     = state.Success
	StateHelp        = state.Help
)

const (
	CmdInstall = "install"
	CmdUse     = "use"
	CmdRemove  = "remove"
	CmdList    = "list"
	CmdHelp    = "help"
)

const (
	TitleIcon      = "#"
	CurrentIcon    = ">"
	InstalledIcon  = "*"
	AvailableIcon  = " "
	PathIcon       = "@"
	GoRootIcon     = "~"
	GoPathIcon     = "$"
	GoOSIcon       = "O"
	GoArchIcon     = "A"
	CgoIcon        = "C"
	GoModCacheIcon = "M"
	GoCacheIcon    = "H"
	ProxyIcon      = "&"
	InstallIcon    = "+"
	UseIcon        = "="
	RemoveIcon     = "-"
	ListIcon       = "≡"
	HelpIcon       = "?"
	DownloadIcon   = "v"
	SuccessIcon    = "✓"
	ErrorIcon      = "x"
)

const (
	MainAreaHeight   = 17
	BottomAreaHeight = 3
)

var (
	TitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#7D56F4"))

	ModeStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#5BA6C7"))

	HintStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#666666"))

	ErrStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FF6B6B")).
			Bold(true)

	SuccessStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#4CAF50")).
			Bold(true)

	ActionStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#5BA6C7"))

	UnderlineStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#7D56F4"))

	SelectedLineStyle = lipgloss.NewStyle().
				Background(lipgloss.Color("#7D56F4")).
				Foreground(lipgloss.Color("#FFFFFF")).
				Bold(true)
)
