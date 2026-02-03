package version

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/zanguish/govm/internal/config"
)

const (
	StatusInstalled = "installed"
	StatusAvailable = "available"
	StatusCurrent   = "current"
)

type Version struct {
	Version  string `json:"version"`
	Status   string `json:"status"`
	Path     string `json:"path,omitempty"`
	FileSize int64  `json:"file_size,omitempty"`
}

type Manager struct {
	installDir string
	client     *http.Client
}

func NewManager() *Manager {
	return &Manager{
		installDir: config.GetInstallDir(),
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (m *Manager) FetchRemoteVersions() ([]Version, error) {
	resp, err := m.client.Get(config.AliyunMirrorURL)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch versions: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	goos := config.GetOS()
	arch := config.GetArchitecture()
	var pattern string
	if runtime.GOOS == "windows" {
		pattern = fmt.Sprintf(`go([0-9]+\.[0-9]+\.[0-9]+)\.%s-%s\.zip`, goos, arch)
	} else {
		pattern = fmt.Sprintf(`go([0-9]+\.[0-9]+\.[0-9]+)\.%s-%s\.tar\.gz`, goos, arch)
	}
	versionPattern := regexp.MustCompile(pattern)
	matches := versionPattern.FindAllStringSubmatch(string(body), -1)

	versionMap := make(map[string]bool)
	var versions []Version

	for _, match := range matches {
		if len(match) > 1 {
			version := match[1]
			if !versionMap[version] {
				versionMap[version] = true
				versions = append(versions, Version{
					Version: version,
					Status:  StatusAvailable,
				})
			}
		}
	}

	SortVersions(versions)

	return versions, nil
}

func (m *Manager) GetInstalledVersions() ([]Version, error) {
	entries, err := os.ReadDir(m.installDir)
	if err != nil {
		if os.IsNotExist(err) {
			return []Version{}, nil
		}
		return nil, err
	}

	currentVersion := m.GetCurrentVersion()
	var versions []Version

	for _, entry := range entries {
		if entry.IsDir() && strings.HasPrefix(entry.Name(), "go") {
			versionStr := strings.TrimPrefix(entry.Name(), "go")
			status := StatusInstalled
			if versionStr == currentVersion {
				status = StatusCurrent
			}
			versions = append(versions, Version{
				Version: versionStr,
				Status:  status,
				Path:    filepath.Join(m.installDir, entry.Name()),
			})
		}
	}

	SortVersions(versions)

	return versions, nil
}

func (m *Manager) GetCurrentVersion() string {
	currentDir := filepath.Join(m.installDir, "current")

	goBin := "go"
	if runtime.GOOS == "windows" {
		goBin = "go.exe"
	}
	goPath := filepath.Join(currentDir, "bin", goBin)
	if _, err := os.Stat(goPath); err != nil {
		return ""
	}

	link, err := filepath.EvalSymlinks(currentDir)
	if err != nil {
		return ""
	}

	versionFile := filepath.Join(link, "VERSION")
	data, err := os.ReadFile(versionFile)
	if err != nil {
		return ""
	}

	lines := strings.Split(string(data), "\n")
	if len(lines) == 0 {
		return ""
	}

	version := strings.TrimSpace(lines[0])
	version = strings.TrimPrefix(version, "go")
	return version
}

func (m *Manager) GetAllVersions() ([]Version, error) {
	remoteVersions, err := m.FetchRemoteVersions()
	if err != nil {
		return nil, err
	}

	return m.updateVersionStatus(remoteVersions), nil
}

// RefreshLocalVersions 只刷新本地版本状态，不重新获取远程版本
func (m *Manager) RefreshLocalVersions(existingVersions []Version) []Version {
	return m.updateVersionStatus(existingVersions)
}

func (m *Manager) updateVersionStatus(versions []Version) []Version {
	installedVersions, err := m.GetInstalledVersions()
	if err != nil {
		return versions
	}

	installedMap := make(map[string]bool)
	for _, v := range installedVersions {
		installedMap[v.Version] = true
	}

	currentVersion := m.GetCurrentVersion()

	for i := range versions {
		if installedMap[versions[i].Version] {
			versions[i].Status = StatusInstalled
			if versions[i].Version == currentVersion {
				versions[i].Status = StatusCurrent
			}
		} else {
			versions[i].Status = StatusAvailable
		}
	}

	return versions
}
