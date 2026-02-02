package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/zanguish/govm/internal/ui/styles"
)

type tickMsg time.Time

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tickMsg:
		// Auto-return functionality removed
		return m, nil

	case tea.KeyMsg:
		return m.handleKeyMsg(msg)

	case versionsMsg:
		return m.handleVersionsMsg(msg)

	case progressMsg:
		return m.handleProgressMsg(msg)

	case goEnvMsg:
		m.goEnv = msg.env
		return m, nil

	case installMsg:
		return m.handleInstallMsg(msg)
	}

	return m, nil
}

func (m Model) handleKeyMsg(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "/":
		if m.stateMachine.Is(styles.StateIdle) {
			m.stateMachine.Set(styles.StateCommand)
			return m, nil
		}
	case "esc":
		return m.handleEscape()
	case "enter":
		return m.handleEnter()
	case "up", "k":
		return m.moveCursor(-1)
	case "down", "j":
		return m.moveCursor(1)
	default:
		if m.stateMachine.IsAny(styles.StateSuccess, styles.StateError) {
			return m.handleAnyKey()
		}
	}

	return m, nil
}

func (m Model) handleEscape() (tea.Model, tea.Cmd) {
	if m.stateMachine.Is(styles.StateIdle) {
		m.stateMachine.IncrementEsc()
		if m.stateMachine.GetEscCount() >= 2 {
			return m, tea.Quit
		}
		return m, nil
	}

	if m.stateMachine.Is(styles.StateDownloading) {
		m = m.resetDownload()
		m.stateMachine.Set(styles.StateIdle)
		return m, nil
	}

	if m.stateMachine.Is(styles.StateHelp) {
		// Help command: return to command list
		return m.resetToCommand()
	}

	if m.stateMachine.IsAny(styles.StateSuccess, styles.StateError) {
		// Other commands: return to version list (execute mode)
		return m.returnToExecuteMode()
	}

	if m.stateMachine.Is(styles.StateExecute) {
		// Return to command list from execute mode
		return m.resetToCommand()
	}

	return m.resetToIdle(tea.ClearScreen)
}

func (m Model) handleEnter() (tea.Model, tea.Cmd) {
	if m.stateMachine.Is(styles.StateCommand) {
		if m.cmdCursor >= 0 && m.cmdCursor < len(styles.AvailableCommands) {
			return m.selectCommand(styles.AvailableCommands[m.cmdCursor])
		}
	}
	if m.stateMachine.Is(styles.StateExecute) {
		if m.activeCommand == styles.CmdList {
			return m, nil
		}
		if m.listCursor >= 0 && m.listCursor < len(m.filtered) {
			return m.executeCommand(m.filtered[m.listCursor])
		}
	}
	return m, nil
}

func (m Model) handleAnyKey() (tea.Model, tea.Cmd) {
	if m.stateMachine.Is(styles.StateHelp) {
		return m.resetToCommand()
	}
	if m.activeCommand == "" {
		m.stateMachine.Set(styles.StateIdle)
	} else {
		m.stateMachine.Set(styles.StateExecute)
		m.filtered = m.filterVersions(m.activeCommand)
	}
	m.stateMachine.ResetEsc()
	return m, nil
}

func (m Model) handleVersionsMsg(msg versionsMsg) (tea.Model, tea.Cmd) {
	if msg.err != nil {
		return m.setError(msg.err)
	}
	m.versions = msg.versions
	if !m.stateMachine.IsAny(styles.StateSuccess, styles.StateError) {
		m.stateMachine.Set(styles.StateIdle)
	}
	return m, nil
}

func (m Model) handleProgressMsg(msg progressMsg) (tea.Model, tea.Cmd) {
	if m.downloadCtx != nil {
		m.downloadCtx.progress = msg.progress.Percent
	}
	if msg.progress.Cancelled {
		return m.resetDownload().setState(styles.StateIdle), nil
	}
	if !msg.progress.Completed && msg.progress.Error == nil {
		return m, m.receiveProgress()
	}
	if msg.progress.Completed {
		return m.setState(styles.StateInstalling), m.installVersion(msg.progress.Path)
	}
	if msg.progress.Error != nil {
		return m.setError(msg.progress.Error)
	}
	return m, nil
}

func (m Model) handleInstallMsg(msg installMsg) (tea.Model, tea.Cmd) {
	if msg.err != nil {
		return m.setError(msg.err)
	}
	return m.setSuccess(m.buildInstallSuccessMessage()).resetDownload(), m.refreshLocalVersions()
}

func (m Model) buildInstallSuccessMessage() string {
	currentGoPath := filepath.Join(m.installPath, "current", "bin")
	if m.isPathInEnv(currentGoPath) {
		return fmt.Sprintf("Go %s installed successfully!", m.selected.Version)
	}
	return fmt.Sprintf("Go %s installed successfully!\n\n\tAdd %s to your PATH:\n  \texport PATH=\"%s:$PATH\"", m.selected.Version, currentGoPath, currentGoPath)
}

func (m Model) isPathInEnv(targetPath string) bool {
	absTarget, _ := filepath.Abs(targetPath)
	envPath := os.Getenv("PATH")
	if envPath == "" {
		return false
	}

	for _, p := range strings.Split(envPath, string(os.PathListSeparator)) {
		trimmedPath := strings.TrimSpace(p)
		if trimmedPath == "" {
			continue
		}
		absPath, err := filepath.Abs(trimmedPath)
		if err != nil {
			continue
		}
		if absPath == absTarget {
			return true
		}
	}
	return false
}
