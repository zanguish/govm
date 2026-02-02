package ui

import (
	"context"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/zanguish/govm/internal/config"
	"github.com/zanguish/govm/internal/download"
	"github.com/zanguish/govm/internal/install"
	"github.com/zanguish/govm/internal/state"
	"github.com/zanguish/govm/internal/ui/styles"
	"github.com/zanguish/govm/internal/version"
)

type DownloadContext struct {
	ctx          context.Context
	cancel       context.CancelFunc
	progress     float64
	progressChan chan download.Progress
}

type Model struct {
	stateMachine  *state.StateMachine
	versions      []version.Version
	filtered      []version.Version
	manager       *version.Manager
	installer     *install.Installer
	downloader    *download.Downloader
	installPath   string
	goEnv         *GoEnvInfo
	selected      version.Version
	err           error
	message       string
	width         int
	height        int
	activeCommand string
	cmdCursor     int
	listCursor    int
	page          int
	itemsPerPage  int
	downloadCtx   *DownloadContext
}

type versionsMsg struct {
	versions []version.Version
	err      error
}

type installMsg struct {
	err error
}

type progressMsg struct {
	progress download.Progress
}

const (
	DefaultWidth        = 80
	DefaultHeight       = 24
	DefaultItemsPerPage = 10
)

func NewModel() Model {
	return Model{
		stateMachine: initStateMachine(),
		manager:      version.NewManager(),
		installer:    install.NewInstaller(),
		downloader:   download.NewDownloader(),
		installPath:  config.GetInstallDir(),
		width:        initWidth(),
		height:       initHeight(),
		cmdCursor:    initCmdCursor(),
		listCursor:   initListCursor(),
		page:         initPage(),
		itemsPerPage: initItemsPerPage(),
	}
}

func initStateMachine() *state.StateMachine {
	return state.New()
}

func initWidth() int {
	return DefaultWidth
}

func initHeight() int {
	return DefaultHeight
}

func initCmdCursor() int {
	return 0
}

func initListCursor() int {
	return 0
}

func initPage() int {
	return 0
}

func initItemsPerPage() int {
	return DefaultItemsPerPage
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(
		m.loadVersionsCmd(),
		m.loadGoEnvCmd(),
	)
}

func (m Model) setState(state styles.State) Model {
	m.stateMachine.Set(state)
	return m
}

func (m Model) setError(err error) (tea.Model, tea.Cmd) {
	m.stateMachine.Set(styles.StateError)
	m.err = err
	return m, nil
}

func (m Model) setSuccess(message string) Model {
	m.stateMachine.Set(styles.StateSuccess)
	m.message = message
	return m
}
