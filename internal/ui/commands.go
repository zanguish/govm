package ui

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/zanguish/govm/internal/download"
)

type goEnvMsg struct {
	env *GoEnvInfo
}

func (m Model) loadVersionsCmd() tea.Cmd {
	return func() tea.Msg {
		versions, err := m.manager.GetAllVersions()
		return versionsMsg{versions: versions, err: err}
	}
}

func (m Model) refreshLocalVersions() tea.Cmd {
	return tea.Batch(func() tea.Msg {
		m.versions = m.manager.RefreshLocalVersions(m.versions)
		return versionsMsg{versions: m.versions, err: nil}
	}, m.loadGoEnvCmd())
}

func (m Model) receiveProgress() tea.Cmd {
	return func() tea.Msg {
		if m.downloadCtx == nil || m.downloadCtx.progressChan == nil {
			return progressMsg{progress: download.Progress{Error: fmt.Errorf("download context not initialized")}}
		}
		p := <-m.downloadCtx.progressChan
		return progressMsg{progress: p}
	}
}

func (m Model) installVersion(path string) tea.Cmd {
	return func() tea.Msg {
		err := m.installer.Install(m.selected.Version, path)
		return installMsg{err: err}
	}
}

func (m Model) loadGoEnvCmd() tea.Cmd {
	return func() tea.Msg {
		env := fetchGoEnv(m.installPath)
		return goEnvMsg{env: env}
	}
}

func fetchGoEnv(installPath string) *GoEnvInfo {
	goBinaryPath := filepath.Join(installPath, "current", "bin", "go")
	if _, err := os.Stat(goBinaryPath); err != nil {
		return nil
	}

	cmd := exec.Command(goBinaryPath, "env", "GOVERSION", "GOROOT", "GOPATH", "GOARCH", "GOOS", "CGO_ENABLED", "GOPROXY", "GOMODCACHE", "GOCACHE")
	output, err := cmd.Output()
	if err != nil {
		return nil
	}

	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	if len(lines) < 9 {
		return nil
	}

	return &GoEnvInfo{
		GOVERSION:   strings.TrimSpace(lines[0]),
		GOROOT:      strings.TrimSpace(lines[1]),
		GOPATH:      strings.TrimSpace(lines[2]),
		GOARCH:      strings.TrimSpace(lines[3]),
		GOOS:        strings.TrimSpace(lines[4]),
		CGO_ENABLED: strings.TrimSpace(lines[5]),
		GOPROXY:     strings.TrimSpace(lines[6]),
		GOMODCACHE:  strings.TrimSpace(lines[7]),
		GOCACHE:     strings.TrimSpace(lines[8]),
	}
}
