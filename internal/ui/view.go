package ui

import (
	"fmt"
	"strings"

	"github.com/zanguish/govm/internal/ui/styles"
	"github.com/zanguish/govm/internal/version"
)

type GoEnvInfo struct {
	GOVERSION   string
	GOROOT      string
	GOPATH      string
	GOARCH      string
	GOOS        string
	CGO_ENABLED string
	GOPROXY     string
	GOMODCACHE  string
	GOCACHE     string
}

func (m Model) View() string {
	switch m.stateMachine.Get() {
	case styles.StateLoading:
		return m.renderLoading()
	case styles.StateIdle:
		return m.renderIdle()
	case styles.StateCommand:
		return m.renderCommandMode()
	case styles.StateExecute:
		return m.renderExecuteMode()
	case styles.StateDownloading:
		return m.renderDownloading()
	case styles.StateInstalling:
		return m.renderInstalling()
	case styles.StateError:
		if m.activeCommand != "" {
			return m.renderExecuteMode()
		}
		return m.renderError()
	case styles.StateSuccess:
		if m.activeCommand != "" {
			return m.renderExecuteMode()
		}
		return m.renderSuccess()
	case styles.StateHelp:
		return m.renderHelp()
	default:
		return "Unknown state"
	}
}

func (m Model) renderMainArea() string {
	var b strings.Builder

	b.WriteString("  ")
	b.WriteString(styles.TitleStyle.Render("GoVM - Go Version Manager"))
	b.WriteString("\n\n")

	if m.goEnv != nil {
		version := strings.TrimPrefix(m.goEnv.GOVERSION, "go")

		// 1. 版本信息
		b.WriteString("  ")
		b.WriteString(fmt.Sprintf("%s Use: %s", styles.CurrentIcon, version))
		b.WriteString("\n\n")

		// 2. 平台信息
		b.WriteString("  ")
		b.WriteString(fmt.Sprintf("%s GOOS: %s", styles.GoOSIcon, m.goEnv.GOOS))
		b.WriteString("\n")
		b.WriteString("  ")
		b.WriteString(fmt.Sprintf("%s GOARCH: %s", styles.GoArchIcon, m.goEnv.GOARCH))
		b.WriteString("\n")
		b.WriteString("  ")
		b.WriteString(fmt.Sprintf("%s CGO_ENABLED: %s", styles.CgoIcon, m.goEnv.CGO_ENABLED))
		b.WriteString("\n\n")

		// 3. 路径信息
		b.WriteString("  ")
		b.WriteString(fmt.Sprintf("%s GOROOT: %s", styles.GoRootIcon, m.goEnv.GOROOT))
		b.WriteString("\n")
		b.WriteString("  ")
		b.WriteString(fmt.Sprintf("%s GOPATH: %s", styles.GoPathIcon, m.goEnv.GOPATH))
		b.WriteString("\n")
		b.WriteString("  ")
		b.WriteString(fmt.Sprintf("%s GOMODCACHE: %s", styles.GoModCacheIcon, m.goEnv.GOMODCACHE))
		b.WriteString("\n")
		b.WriteString("  ")
		b.WriteString(fmt.Sprintf("%s GOCACHE: %s", styles.GoCacheIcon, m.goEnv.GOCACHE))
		b.WriteString("\n\n")

		// 4. 网络配置
		b.WriteString("  ")
		b.WriteString(fmt.Sprintf("%s GOPROXY: %s", styles.ProxyIcon, m.goEnv.GOPROXY))
		b.WriteString("\n")
		b.WriteString("  ")
		b.WriteString(fmt.Sprintf("%s GoVM Path: %s", styles.PathIcon, m.installPath))
		b.WriteString("\n")
	} else {
		b.WriteString("  ")
		b.WriteString("> Use: Not set")
		b.WriteString("\n")
		b.WriteString("  ")
		b.WriteString(fmt.Sprintf("%s GoVM Path: %s", styles.PathIcon, m.installPath))
		b.WriteString("\n")
		b.WriteString("\n\n")
	}

	// Fill remaining space to reach MainAreaHeight
	lines := strings.Split(b.String(), "\n")
	if len(lines) < styles.MainAreaHeight {
		remaining := styles.MainAreaHeight - len(lines)
		for i := 0; i < remaining; i++ {
			b.WriteString("\n")
		}
	}

	return b.String()
}

func (m Model) renderBottomArea(modeText, hintText string) string {
	var b strings.Builder

	b.WriteString("\n")

	underline := strings.Repeat("─", m.width-4)
	b.WriteString("  ")
	b.WriteString(styles.UnderlineStyle.Render(underline))
	b.WriteString("\n")

	b.WriteString("  ")
	b.WriteString(styles.ModeStyle.Render(modeText))
	b.WriteString("  ")
	b.WriteString(styles.HintStyle.Render(hintText))

	return b.String()
}

func (m Model) renderMiddleArea(content string) string {
	lines := strings.Split(content, "\n")

	targetHeight := styles.MainAreaHeight

	if len(lines) < targetHeight {
		padding := make([]string, targetHeight-len(lines))
		lines = append(padding, lines...)
	} else if len(lines) > targetHeight {
		lines = lines[len(lines)-targetHeight:]
	}

	return strings.Join(lines, "\n")
}

func (m Model) renderLoading() string {
	return fmt.Sprintf("\n  %s\n\n  Loading...", styles.TitleStyle.Render("GoVM"))
}

func (m Model) renderIdle() string {
	var b strings.Builder

	b.WriteString(m.renderMainArea())
	b.WriteString(m.renderBottomArea("◉ IDLE MODE", "| Press / for commands | q to quit"))

	return b.String()
}

func (m Model) renderListItems(items []styles.ListItem, cursor, startIdx int) string {
	var b strings.Builder

	for i, item := range items {
		actualIdx := startIdx + i

		if actualIdx == cursor {
			selectedLine := styles.SelectedLineStyle.Render(fmt.Sprintf("> %s %s", item.Icon, item.Label))
			b.WriteString(fmt.Sprintf("  %s\n", selectedLine))
		} else {
			b.WriteString(fmt.Sprintf("    %s %s\n", item.Icon, item.Label))
		}
	}

	return b.String()
}

func (m Model) renderCommandMode() string {
	var b strings.Builder

	var middleContent strings.Builder
	middleContent.WriteString("\n Commands\n\n")

	cmdItems := make([]styles.ListItem, len(styles.AvailableCommands))
	for i, cmd := range styles.AvailableCommands {
		cmdItems[i] = styles.ListItem{Icon: cmd.Icon, Label: cmd.Name}
	}

	middleContent.WriteString(m.renderListItems(cmdItems, m.cmdCursor, 0))

	b.WriteString(m.renderMiddleArea(middleContent.String()))

	b.WriteString(m.renderBottomArea("◉ COMMAND MODE", "| [↑↓] navigate [enter] select [esc] cancel"))

	return b.String()
}

func (m Model) renderExecuteMode() string {
	var b strings.Builder

	var middleContent strings.Builder

	if m.stateMachine.Is(styles.StateSuccess) {
		middleContent.WriteString("\n\n")
		middleContent.WriteString("  ")
		middleContent.WriteString(styles.SuccessStyle.Render(styles.SuccessIcon + " " + m.message))
		middleContent.WriteString("\n")
	} else if m.stateMachine.Is(styles.StateError) {
		middleContent.WriteString("\n\n")
		middleContent.WriteString("  ")
		middleContent.WriteString(styles.ErrStyle.Render(styles.ErrorIcon + " " + m.err.Error()))
		middleContent.WriteString("\n")
	} else {
		var listTitle string
		switch m.activeCommand {
		case styles.CmdInstall:
			listTitle = "Available Versions"
		case styles.CmdUse:
			listTitle = "Installed Versions"
		case styles.CmdRemove:
			listTitle = "Removable Versions"
		case styles.CmdList:
			listTitle = "Installed Versions"
		}

		middleContent.WriteString("\n  ")
		middleContent.WriteString(listTitle)
		middleContent.WriteString("\n\n")

		totalItems := len(m.filtered)
		totalPages := (totalItems + m.itemsPerPage - 1) / m.itemsPerPage
		if totalPages == 0 {
			totalPages = 1
		}
		startIdx := m.page * m.itemsPerPage
		endIdx := startIdx + m.itemsPerPage
		if endIdx > totalItems {
			endIdx = totalItems
		}

		pageItems := m.filtered[startIdx:endIdx]
		listItems := make([]styles.ListItem, len(pageItems))
		for i, v := range pageItems {
			var icon string
			switch v.Status {
			case version.StatusCurrent:
				icon = styles.CurrentIcon
			case version.StatusInstalled:
				icon = styles.InstalledIcon
			default:
				icon = styles.AvailableIcon
			}
			listItems[i] = styles.ListItem{Icon: icon, Label: v.Version}
		}

		middleContent.WriteString(m.renderListItems(listItems, m.listCursor, startIdx))

		if totalItems > m.itemsPerPage {
			middleContent.WriteString(fmt.Sprintf("\n  Page %d/%d (%d items)\n\n", m.page+1, totalPages, totalItems))
		} else {
			middleContent.WriteString("\n")
		}

		var actionHint string
		switch m.activeCommand {
		case styles.CmdInstall:
			actionHint = fmt.Sprintf("%s Select a version to install", styles.InstallIcon)
		case styles.CmdUse:
			actionHint = fmt.Sprintf("%s Select a version to switch to", styles.UseIcon)
		case styles.CmdRemove:
			actionHint = fmt.Sprintf("%s Select a version to remove", styles.RemoveIcon)
		case styles.CmdList:
			actionHint = fmt.Sprintf("%s Installed versions (view only)", styles.ListIcon)
		}
		middleContent.WriteString("  ")
		middleContent.WriteString(styles.ActionStyle.Render(actionHint))
		middleContent.WriteString("\n")
	}

	b.WriteString(m.renderMiddleArea(middleContent.String()))

	var modeText string
	if m.stateMachine.Is(styles.StateSuccess) {
		modeText = "◉ SUCCESS"
	} else if m.stateMachine.Is(styles.StateError) {
		modeText = "◉ ERROR"
	} else {
		modeText = fmt.Sprintf("◉ %s MODE", strings.ToUpper(m.activeCommand))
	}

	hintText := "|  [esc] return to previous"

	b.WriteString(m.renderBottomArea(modeText, hintText))

	return b.String()
}

func (m Model) renderDownloading() string {
	barWidth := 40
	progress := 0.0
	if m.downloadCtx != nil {
		progress = m.downloadCtx.progress
	}
	filled := int(progress / 100 * float64(barWidth))
	bar := strings.Repeat("█", filled) + strings.Repeat("░", barWidth-filled)

	return fmt.Sprintf("\n  %s\n\n  %s Downloading Go %s...\n\n  %s %.1f%%",
		styles.TitleStyle.Render("GoVM"),
		styles.DownloadIcon,
		m.selected.Version,
		bar,
		progress)
}

func (m Model) renderInstalling() string {
	return fmt.Sprintf("\n  %s\n\n  %s Installing Go %s...",
		styles.TitleStyle.Render("GoVM"),
		styles.InstallIcon,
		m.selected.Version)
}

func (m Model) renderError() string {
	return fmt.Sprintf("\n  %s\n\n  %s %s\n\n  Press any key...",
		styles.TitleStyle.Render("GoVM"),
		styles.ErrorIcon,
		styles.ErrStyle.Render(m.err.Error()))
}

func (m Model) renderSuccess() string {
	return fmt.Sprintf("\n  %s\n\n  %s %s\n\n  Press any key...",
		styles.TitleStyle.Render("GoVM"),
		styles.SuccessIcon,
		styles.SuccessStyle.Render(m.message))
}

func (m Model) renderHelp() string {
	helpText := `  Control Keys:
    /      Open command menu
    q      Quit
    esc    Cancel/Go back
    ↑/k    Move up
    ↓/j    Move down
    enter  Select/Confirm

  Commands:
    install  Install a Go version
    use      Switch to a Go version
    remove   Remove a Go version
    list     List installed versions
`
	modeText := fmt.Sprintf("◉ %s MODE", strings.ToUpper(m.activeCommand))
	hintText := "|  [esc] return to previous"

	return fmt.Sprintf("%s%s",
		m.renderMiddleArea(helpText),
		m.renderBottomArea(modeText, hintText))
}
