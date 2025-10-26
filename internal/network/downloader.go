package network

// the downloader, manages downloading yk

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/zerootoad/Astra-Launcher/internal/utils"
)

func NewDownloader(client *http.Client) *Downloader {
	if client == nil {
		client = &http.Client{
			Transport: &http.Transport{
				MaxIdleConns:        20,
				IdleConnTimeout:     30 * time.Second,
				DisableCompression:  false,
				MaxConnsPerHost:     10,
				MaxIdleConnsPerHost: 10,
			},
		}
	}

	return &Downloader{client}
}

func (d *Downloader) Download(ctx context.Context, task DownloadTask) error {
	if utils.PathExists(task.Path) {
		return nil
	}

	if err := os.MkdirAll(filepath.Dir(task.Path), 0755); err != nil {
		return fmt.Errorf("failed to create directories: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "GET", task.URL, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := d.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("download failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	tempPath := task.Path + ".tmp"
	out, err := os.Create(tempPath)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer out.Close()

	hash := sha1.New()
	multiWriter := io.MultiWriter(out, hash)

	if _, err := io.Copy(multiWriter, resp.Body); err != nil {
		os.Remove(tempPath)
		return fmt.Errorf("failed to write file: %w", err)
	}

	actualSha1 := hex.EncodeToString(hash.Sum(nil))
	if task.Sha1 != "" && actualSha1 != task.Sha1 {
		os.Remove(tempPath)
		return fmt.Errorf("checksum mismatch: expected %s, got %s", task.Sha1, actualSha1)
	}

	if err := os.Rename(tempPath, task.Path); err != nil {
		if utils.PathExists(task.Path) {
			os.Remove(tempPath)
			return nil
		}
		if runtime.GOOS == "windows" {
			in, err := os.Open(tempPath)
			if err != nil {
				return err
			}
			defer in.Close()

			out, err := os.Create(task.Path)
			if err != nil {
				return err
			}
			defer out.Close()

			if _, err = io.Copy(out, in); err != nil {
				return fmt.Errorf("failed to rename file: %w", err)
			}

			os.Remove(tempPath)
			return nil
		}
		os.Remove(tempPath)
		return fmt.Errorf("failed to rename file: %w", err)
	}

	return nil
}
