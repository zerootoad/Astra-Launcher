package java

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/schollz/progressbar/v3"
	"github.com/zerootoad/Astra-Launcher/internal/network"
	"github.com/zerootoad/Astra-Launcher/internal/utils"
)

func downloadRuntimeFiles(ctx context.Context, downloader *network.Downloader, manifest JavaManifestData, javasDir string) error {
	total := len(manifest.Files)
	if total == 0 {
		return fmt.Errorf("manifest contains no files")
	}

	bar := progressbar.NewOptions(
		total,
		progressbar.OptionSetDescription("Downloading Java runtime files..."),
		progressbar.OptionShowCount(),
		progressbar.OptionSetTheme(progressbar.Theme{
			Saucer:        "=",
			SaucerHead:    ">",
			SaucerPadding: " ",
			BarStart:      "[",
			BarEnd:        "]",
		}),
		progressbar.OptionOnCompletion(func() { fmt.Println() }),
		progressbar.OptionShowElapsedTimeOnFinish(),
	)
	defer bar.Close()

	var wg sync.WaitGroup
	errChan := make(chan error, total)

	for relPath, file := range manifest.Files {
		switch file.Type {

		case "file":
			var art *utils.Artifact
			if file.Downloads.Raw != nil {
				art = file.Downloads.Raw
			} else if file.Downloads.LZMA != nil {
				art = file.Downloads.LZMA
			} else {
				_ = bar.Add(1)
				continue
			}

			wg.Add(1)
			go func(path string, artifact *utils.Artifact, exec bool) {
				defer wg.Done()
				target := filepath.Join(javasDir, path)

				if err := os.MkdirAll(filepath.Dir(target), os.ModePerm); err != nil {
					errChan <- fmt.Errorf("failed to create dir for %s: %w", path, err)
					return
				}

				task := network.DownloadTask{
					URL:  artifact.URL,
					Path: target,
					Sha1: artifact.Sha1,
					Type: network.DownloadJavaRuntime,
				}

				if err := downloader.Download(ctx, task); err != nil {
					errChan <- fmt.Errorf("failed downloading %s: %w", path, err)
					return
				}

				if exec {
					_ = os.Chmod(target, 0755)
				}

				_ = bar.Add(1)
			}(relPath, art, file.Executable)

		case "directory":
			dirPath := filepath.Join(javasDir, relPath)
			if err := os.MkdirAll(dirPath, os.ModePerm); err != nil {
				errChan <- fmt.Errorf("failed to create directory %s: %w", dirPath, err)
				continue
			}
			_ = bar.Add(1)

		case "link":
			linkPath := filepath.Join(javasDir, relPath)
			targetPath := filepath.Join(filepath.Dir(linkPath), file.Target)

			if err := os.MkdirAll(filepath.Dir(linkPath), os.ModePerm); err != nil {
				errChan <- fmt.Errorf("failed creating parent dir for link %s: %w", relPath, err)
				continue
			}

			_ = os.Remove(linkPath)
			if err := os.Symlink(targetPath, linkPath); err != nil {
				src, err2 := os.ReadFile(targetPath)
				if err2 == nil {
					_ = os.WriteFile(linkPath, src, 0644)
				} else {
					errChan <- fmt.Errorf("failed creating symlink %s -> %s: %w", linkPath, targetPath, err)
				}
				continue
			}
			_ = bar.Add(1)

		default:
			_ = bar.Add(1)
		}
	}

	go func() {
		wg.Wait()
		close(errChan)
	}()

	for err := range errChan {
		if err != nil {
			return err
		}
	}

	return nil
}
