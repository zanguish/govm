package ui

import (
	"context"
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/zanguish/govm/internal/download"
	"github.com/zanguish/govm/internal/ui/styles"
	"github.com/zanguish/govm/internal/version"
)

func (m Model) selectCommand(cmd styles.Command) (tea.Model, tea.Cmd) {
	switch cmd.Name {
	case styles.CmdList:
		return m.initExecuteMode(styles.CmdList)
	case styles.CmdHelp:
		m.stateMachine.Set(styles.StateHelp)
		m.activeCommand = styles.CmdHelp
		return m, nil
	default:
		return m.initExecuteMode(cmd.Name)
	}
}

func (m Model) initExecuteMode(command string) (tea.Model, tea.Cmd) {
	m.activeCommand = command
	m.stateMachine.Set(styles.StateExecute)
	m = m.resetListState()
	m.filtered = m.filterVersions(command)
	return m, nil
}

func (m Model) filterVersions(command string) []version.Version {
	var filtered []version.Version

	switch command {
	case styles.CmdInstall:
		filtered = append(filtered, m.versions...)
	case styles.CmdUse, styles.CmdList:
		for _, v := range m.versions {
			if v.Status == version.StatusInstalled || v.Status == version.StatusCurrent {
				filtered = append(filtered, v)
			}
		}
	case styles.CmdRemove:
		for _, v := range m.versions {
			if v.Status == version.StatusInstalled {
				filtered = append(filtered, v)
			}
		}
	default:
		filtered = m.versions
	}

	return filtered
}

func (m Model) executeCommand(v version.Version) (tea.Model, tea.Cmd) {
	switch m.activeCommand {
	case styles.CmdInstall:
		if v.Status == version.StatusAvailable {
			return m.startDownload(v)
		}
		return m.setError(fmt.Errorf("version %s already installed", v.Version))
	case styles.CmdUse:
		switch v.Status {
		case version.StatusCurrent:
			return m.setError(fmt.Errorf("Go %s is already in use", v.Version))
		case version.StatusInstalled:
			return m.switchVersion(v)
		default:
			return m.setError(fmt.Errorf("version %s not installed", v.Version))
		}
	case styles.CmdRemove:
		if v.Status == version.StatusCurrent {
			return m.setError(fmt.Errorf("cannot remove current version"))
		}
		if v.Status == version.StatusInstalled {
			return m.removeVersion(v)
		}
		return m.setError(fmt.Errorf("version %s not installed", v.Version))
	case styles.CmdList:
		return m, nil
	default:
		return m, nil
	}
}

func (m Model) startDownload(v version.Version) (tea.Model, tea.Cmd) {
	m.selected = v
	m.stateMachine.Set(styles.StateDownloading)

	ctx, cancel := context.WithCancel(context.Background())
	m.downloadCtx = &DownloadContext{
		ctx:          ctx,
		cancel:       cancel,
		progress:     0,
		progressChan: make(chan download.Progress),
	}

	go func() {
		path, err := m.downloader.DownloadWithContext(m.downloadCtx.ctx, v.Version, m.downloadCtx.progressChan)
		if err != nil {
			m.downloadCtx.progressChan <- download.Progress{Error: err}
			close(m.downloadCtx.progressChan)
			return
		}
		m.downloadCtx.progressChan <- download.Progress{Completed: true, Path: path}
		close(m.downloadCtx.progressChan)
	}()

	return m, m.receiveProgress()
}

func (m Model) switchVersion(v version.Version) (tea.Model, tea.Cmd) {
	return m.executeOperation(func() error {
		return m.installer.Switch(v.Version)
	}, fmt.Sprintf("Switched to Go %s", v.Version))
}

func (m Model) removeVersion(v version.Version) (tea.Model, tea.Cmd) {
	return m.executeOperation(func() error {
		return m.installer.Remove(v.Version)
	}, fmt.Sprintf("Removed Go %s", v.Version))
}

func (m Model) executeOperation(op func() error, successMsg string) (tea.Model, tea.Cmd) {
	if err := op(); err != nil {
		return m.setError(err)
	}
	return m.setSuccess(successMsg), m.refreshLocalVersions()
}

func (m Model) moveCursor(direction int) (tea.Model, tea.Cmd) {
	if m.stateMachine.Is(styles.StateCommand) {
		m.cmdCursor = moveIndex(m.cmdCursor, direction, len(styles.AvailableCommands))
		return m, nil
	}

	if m.stateMachine.Is(styles.StateExecute) {
		totalItems := len(m.filtered)
		m.listCursor = moveIndex(m.listCursor, direction, totalItems)
		m.page = m.listCursor / m.itemsPerPage
		return m, nil
	}

	return m, nil
}

func moveIndex(current, direction, total int) int {
	if direction < 0 {
		if current > 0 {
			return current - 1
		}
		return total - 1
	}
	if current < total-1 {
		return current + 1
	}
	return 0
}

func (m Model) resetListState() Model {
	m.listCursor = 0
	m.page = 0
	m.filtered = nil
	return m
}

func (m Model) resetToIdle(cmd tea.Cmd) (tea.Model, tea.Cmd) {
	m.stateMachine.Set(styles.StateIdle)
	m.activeCommand = ""
	m.stateMachine.ResetEsc()
	m = m.resetListState()
	if cmd == nil {
		cmd = m.loadGoEnvCmd()
	}
	return m, cmd
}

func (m Model) resetToCommand() (tea.Model, tea.Cmd) {
	m.stateMachine.Set(styles.StateCommand)
	m.activeCommand = ""
	m.stateMachine.ResetEsc()
	return m.resetListState(), nil
}

func (m Model) returnToExecuteMode() (tea.Model, tea.Cmd) {
	m.stateMachine.Set(styles.StateExecute)
	m.stateMachine.ResetEsc()
	m = m.resetListState()
	m.filtered = m.filterVersions(m.activeCommand)
	return m, nil
}

func (m Model) resetDownload() Model {
	if m.downloadCtx != nil && m.downloadCtx.cancel != nil {
		m.downloadCtx.cancel()
	}
	m.downloadCtx = nil
	return m
}
