package libraries

// download handler for libs, decided to use goroutines

import (
	"context"
	"fmt"
	"path/filepath"
	"sync"

	"github.com/schollz/progressbar/v3"
	"github.com/zerootoad/Astra-Launcher/internal/network"
)

func DownloadLibs(ctx context.Context, downloader *network.Downloader, libs []Library, librariesDir string) error {
	vlibs := make([]Library, 0, len(libs))
	for _, lib := range libs {
		if lib.GetArtifact() != nil {
			vlibs = append(vlibs, lib)
		}
	}

	bar := progressbar.NewOptions(
		len(vlibs),
		progressbar.OptionSetDescription("Downloading libraries..."),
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
	ec := make(chan error, len(vlibs))

	for _, lib := range vlibs {
		wg.Add(1)
		go func(l Library) {
			defer wg.Done()
			if artifact := l.GetArtifact(); artifact != nil {
				task := network.DownloadTask{
					URL:  artifact.URL,
					Path: filepath.Join(librariesDir, artifact.Path),
					Sha1: artifact.Sha1,
					Type: network.DownloadLibrary,
				}
				if err := downloader.Download(ctx, task); err != nil {
					ec <- fmt.Errorf("failed to download %s: %w", l.Name, err)
				} else {
					if err := bar.Add(1); err != nil {
						fmt.Printf("Failed progressing bar: %v", err)
					}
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
