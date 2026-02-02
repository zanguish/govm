package config

import (
	"os"
	"path/filepath"
	"runtime"
)

const (
	AliyunMirrorURL   = "https://mirrors.aliyun.com/golang/"
	DefaultInstallDir = ".govm/versions"
	ConfigFileName    = ".govm/config.json"
)

func GetHomeDir() string {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return os.TempDir()
	}
	return homeDir
}

func GetInstallDir() string {
	return filepath.Join(GetHomeDir(), DefaultInstallDir)
}

func GetConfigPath() string {
	return filepath.Join(GetHomeDir(), ConfigFileName)
}

func GetArchitecture() string {
	supportedArches := map[string]string{
		"amd64": "amd64",
		"arm64": "arm64",
		"386":   "386",
	}
	if arch, ok := supportedArches[runtime.GOARCH]; ok {
		return arch
	}
	return runtime.GOARCH
}

func GetOS() string {
	return runtime.GOOS
}

func EnsureInstallDir() error {
	return os.MkdirAll(GetInstallDir(), 0755)
}
