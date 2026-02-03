package install

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/zanguish/govm/internal/config"
	"github.com/zanguish/govm/internal/version"
)

const (
	gorootPrefix = "go/"
)

type Installer struct {
	installDir string
	manager    *version.Manager
}

func NewInstaller() *Installer {
	return &Installer{
		installDir: config.GetInstallDir(),
		manager:    version.NewManager(),
	}
}

func (i *Installer) Install(version string, archivePath string) error {
	targetDir := i.buildVersionDir(version)

	if err := prepareInstallDir(targetDir); err != nil {
		return fmt.Errorf("failed to prepare install directory: %w", err)
	}

	var extractErr error
	if strings.HasSuffix(archivePath, ".zip") {
		extractErr = extractZip(archivePath, targetDir)
	} else {
		extractErr = extractTarGz(archivePath, targetDir)
	}
	if extractErr != nil {
		return fmt.Errorf("failed to extract archive: %w", extractErr)
	}

	return nil
}

func (i *Installer) Switch(version string) error {
	versionDir := i.buildVersionDir(version)
	currentDir := i.buildCurrentDir()

	if err := validateVersionExists(versionDir); err != nil {
		return err
	}

	if err := createJunction(currentDir, versionDir); err != nil {
		return fmt.Errorf("failed to create link to version %s: %w", version, err)
	}

	return nil
}

func (i *Installer) Remove(version string) error {
	versionDir := i.buildVersionDir(version)

	if err := validateVersionExists(versionDir); err != nil {
		return fmt.Errorf("version %s is not installed", version)
	}

	currentVersion := i.manager.GetCurrentVersion()
	if currentVersion == version {
		return fmt.Errorf("cannot remove version %s: it is currently in use.", version)
	}

	return os.RemoveAll(versionDir)
}

func (i *Installer) buildVersionDir(version string) string {
	return filepath.Join(i.installDir, fmt.Sprintf("go%s", version))
}

func (i *Installer) buildCurrentDir() string {
	return filepath.Join(i.installDir, "current")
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

func extractZip(archivePath, targetDir string) error {
	file, err := os.Open(archivePath)
	if err != nil {
		return fmt.Errorf("failed to open archive: %w", err)
	}
	defer file.Close()

	stat, err := file.Stat()
	if err != nil {
		return fmt.Errorf("failed to stat archive: %w", err)
	}

	zipReader, err := zip.NewReader(file, stat.Size())
	if err != nil {
		return fmt.Errorf("failed to create zip reader: %w", err)
	}

	for _, zipEntry := range zipReader.File {
		name := strings.TrimPrefix(zipEntry.Name, gorootPrefix)
		targetPath := filepath.Join(targetDir, name)

		if zipEntry.FileInfo().IsDir() {
			if err := os.MkdirAll(targetPath, 0755); err != nil {
				return fmt.Errorf("failed to create directory: %w", err)
			}
			continue
		}

		if err := os.MkdirAll(filepath.Dir(targetPath), 0755); err != nil {
			return fmt.Errorf("failed to create parent directory: %w", err)
		}

		zipFile, err := zipEntry.Open()
		if err != nil {
			return fmt.Errorf("failed to open zip entry: %w", err)
		}

		outFile, err := os.Create(targetPath)
		if err != nil {
			zipFile.Close()
			return fmt.Errorf("failed to create file: %w", err)
		}

		if _, err := io.Copy(outFile, zipFile); err != nil {
			zipFile.Close()
			outFile.Close()
			return fmt.Errorf("failed to write file: %w", err)
		}

		zipFile.Close()
		outFile.Close()

		if err := os.Chmod(targetPath, os.FileMode(zipEntry.Mode())); err != nil {
			return fmt.Errorf("failed to chmod: %w", err)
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
