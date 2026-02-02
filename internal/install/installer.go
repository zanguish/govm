package install

import (
	"archive/tar"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/zanguish/govm/internal/config"
)

const (
	gorootPrefix = "go/"
)

type Installer struct {
	installDir string
}

func NewInstaller() *Installer {
	return &Installer{
		installDir: config.GetInstallDir(),
	}
}

func (i *Installer) Install(version string, archivePath string) error {
	targetDir := i.buildVersionDir(version)

	if err := prepareInstallDir(targetDir); err != nil {
		return fmt.Errorf("failed to prepare install directory: %w", err)
	}

	if err := extractTarGz(archivePath, targetDir); err != nil {
		return fmt.Errorf("failed to extract archive: %w", err)
	}

	return nil
}

func (i *Installer) Switch(version string) error {
	versionDir := i.buildVersionDir(version)
	currentDir := i.buildCurrentDir()

	if err := validateVersionExists(versionDir); err != nil {
		return err
	}

	if err := os.RemoveAll(currentDir); err != nil {
		return fmt.Errorf("failed to remove current link: %w", err)
	}

	return i.createVersionLink(versionDir, currentDir)
}

func (i *Installer) Remove(version string) error {
	versionDir := i.buildVersionDir(version)

	if err := validateVersionExists(versionDir); err != nil {
		return fmt.Errorf("version %s is not installed", version)
	}

	return os.RemoveAll(versionDir)
}

func (i *Installer) buildVersionDir(version string) string {
	return filepath.Join(i.installDir, fmt.Sprintf("go%s", version))
}

func (i *Installer) buildCurrentDir() string {
	return filepath.Join(i.installDir, "current")
}

func (i *Installer) createVersionLink(versionDir, currentDir string) error {
	if runtime.GOOS == "windows" {
		return os.Rename(versionDir, currentDir)
	}
	return os.Symlink(versionDir, currentDir)
}

func prepareInstallDir(targetDir string) error {
	if err := os.RemoveAll(targetDir); err != nil {
		return err
	}
	return os.MkdirAll(targetDir, 0755)
}

func extractTarGz(archivePath, targetDir string) error {
	file, err := os.Open(archivePath)
	if err != nil {
		return fmt.Errorf("failed to open archive: %w", err)
	}
	defer file.Close()

	gzipReader, err := gzip.NewReader(file)
	if err != nil {
		return fmt.Errorf("failed to create gzip reader: %w", err)
	}
	defer gzipReader.Close()

	tarReader := tar.NewReader(gzipReader)

	for {
		header, err := tarReader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("failed to read tar header: %w", err)
		}

		if err := extractTarEntry(header, tarReader, targetDir); err != nil {
			return err
		}
	}

	return nil
}

func extractTarEntry(header *tar.Header, tarReader *tar.Reader, targetDir string) error {
	name := strings.TrimPrefix(header.Name, gorootPrefix)
	targetPath := filepath.Join(targetDir, name)

	switch header.Typeflag {
	case tar.TypeDir:
		return os.MkdirAll(targetPath, os.FileMode(header.Mode))
	case tar.TypeReg:
		if err := os.MkdirAll(filepath.Dir(targetPath), 0755); err != nil {
			return fmt.Errorf("failed to create parent directory: %w", err)
		}

		outFile, err := os.Create(targetPath)
		if err != nil {
			return fmt.Errorf("failed to create file: %w", err)
		}
		defer outFile.Close()

		if _, err := io.Copy(outFile, tarReader); err != nil {
			return fmt.Errorf("failed to write file: %w", err)
		}

		return os.Chmod(targetPath, os.FileMode(header.Mode))
	}

	return nil
}

func validateVersionExists(versionDir string) error {
	if _, err := os.Stat(versionDir); err != nil {
		return err
	}
	return nil
}
