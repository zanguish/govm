package download

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"

	"github.com/zanguish/govm/internal/config"
)

const (
	bufferSize = 32 * 1024
)

type Progress struct {
	Total     int64
	Current   int64
	Percent   float64
	Completed bool
	Error     error
	Path      string
	Cancelled bool
}

type Downloader struct {
	client *http.Client
}

func NewDownloader() *Downloader {
	return &Downloader{
		client: &http.Client{},
	}
}

func (d *Downloader) Download(version string, progressChan chan<- Progress) (string, error) {
	return d.DownloadWithContext(context.Background(), version, progressChan)
}

func (d *Downloader) DownloadWithContext(ctx context.Context, version string, progressChan chan<- Progress) (string, error) {
	url := buildDownloadURL(version)
	tempFile := buildTempFilePath(version)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := d.client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return "", fmt.Errorf("download cancelled")
		}
		return "", fmt.Errorf("failed to download: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download failed with status: %d", resp.StatusCode)
	}

	total := resp.ContentLength
	if total <= 0 {
		total = 1
	}

	file, err := os.Create(tempFile)
	if err != nil {
		return "", fmt.Errorf("failed to create temp file: %w", err)
	}
	defer file.Close()

	pr := &progressReader{
		reader:       resp.Body,
		progressChan: progressChan,
		total:        total,
		progressFunc: calculateProgress,
	}

	if _, err := io.CopyBuffer(file, pr, make([]byte, bufferSize)); err != nil {
		if ctx.Err() != nil {
			os.Remove(tempFile)
			return "", fmt.Errorf("download cancelled")
		}
		return "", fmt.Errorf("download error: %w", err)
	}

	if ctx.Err() != nil {
		os.Remove(tempFile)
		return "", fmt.Errorf("download cancelled")
	}

	if progressChan != nil {
		progressChan <- Progress{
			Total:     total,
			Current:   total,
			Percent:   100,
			Completed: true,
			Path:      tempFile,
		}
	}

	return tempFile, nil
}

func buildDownloadURL(version string) string {
	goos := config.GetOS()
	arch := config.GetArchitecture()
	filename := fmt.Sprintf("go%s.%s-%s.%s", version, goos, arch, getExt())
	return fmt.Sprintf("%s%s", config.AliyunMirrorURL, filename)
}

func buildTempFilePath(version string) string {
	goos := config.GetOS()
	arch := config.GetArchitecture()
	filename := fmt.Sprintf("go%s.%s-%s.%s", version, goos, arch, getExt())
	return filepath.Join(os.TempDir(), filename)
}

func getExt() string {
	if runtime.GOOS == "windows" {
		return "zip"
	}
	return "tar.gz"
}

func calculateProgress(current, total int64) float64 {
	return float64(current) / float64(total) * 100
}

type progressReader struct {
	reader       io.Reader
	progressChan chan<- Progress
	total        int64
	current      int64
	progressFunc func(current, total int64) float64
}

func (pr *progressReader) Read(p []byte) (int, error) {
	n, err := pr.reader.Read(p)
	if n > 0 {
		pr.current += int64(n)
		if pr.progressChan != nil {
			pr.progressChan <- Progress{
				Total:   pr.total,
				Current: pr.current,
				Percent: pr.progressFunc(pr.current, pr.total),
			}
		}
	}
	return n, err
}
