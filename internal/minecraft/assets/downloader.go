package assets

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/schollz/progressbar/v3"
	"github.com/zerootoad/Astra-Launcher/internal/network"
)

func (i *Index) DownloadAssets(ctx context.Context, downloader *network.Downloader, assetsDir string) error {
	bar := progressbar.NewOptions(
		len(i.Objects),
		progressbar.OptionSetDescription("Downloading assets..."),
		progressbar.OptionShowCount(),
		progressbar.OptionSetTheme(progressbar.Theme{
			Saucer:        "=",
			SaucerHead:    ">",
			SaucerPadding: " ",
			BarStart:      "[",
			BarEnd:        "]",
		}),
		progressbar.OptionOnCompletion(func() {
			fmt.Println()
		}),
		progressbar.OptionShowElapsedTimeOnFinish(),
	)

	var wg sync.WaitGroup
	ec := make(chan error, len(i.Objects))

	for _, lib := range i.Objects {
		wg.Add(1)
		go func(a Asset) {
			defer wg.Done()

			assetPath := filepath.Join(assetsDir, "objects", a.Hash[:2], a.Hash)
			if err := os.MkdirAll(filepath.Dir(assetPath), os.ModePerm); err != nil {
				ec <- fmt.Errorf("failed to create directories for %s: %w", a.Hash, err)
				return
			}
			task := network.DownloadTask{
				URL:  "https://resources.download.minecraft.net/" + a.Hash[:2] + "/" + a.Hash,
				Path: assetPath,
				Sha1: a.Hash,
				Type: network.DownloadAsset,
			}
			if err := downloader.Download(ctx, task); err != nil {
				ec <- fmt.Errorf("failed to download %s: %w", a.Hash, err)
			} else {
				if err := bar.Add(1); err != nil {
					fmt.Printf("Failed progressing bar: %v", err)
				}
			}
		}(lib)
	}

	go func() {
		wg.Wait()
		close(ec)
		bar.Close()
	}()

	for err := range ec {
		if err != nil {
			return err
		}
	}

	return nil
}
