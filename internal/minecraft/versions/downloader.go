package versions

// here we handle downloading and stuff yk

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/schollz/progressbar/v3"
	"github.com/zerootoad/Astra-Launcher/internal/minecraft/libraries"
	"github.com/zerootoad/Astra-Launcher/internal/network"
)

func (v *VersionDetails) DownloadVersion(ctx context.Context, downloader *network.Downloader, versionInfo VersionInfo, versionsDir string, librariesDir string) error {
	if err := v.DownloadVersionClient(ctx, downloader, versionInfo, versionsDir); err != nil {
		return err
	}

	if err := libraries.DownloadLibs(ctx, downloader, v.Libraries, librariesDir); err != nil {
		return err
	}

	return nil
}

func (v *VersionDetails) DownloadVersionClient(ctx context.Context, downloader *network.Downloader, versonInfo VersionInfo, versionsDir string) error {
	bar := progressbar.NewOptions(
		1,
		progressbar.OptionSetDescription("Downloading "+v.ID+".jar..."),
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
	defer bar.Close()

	task := network.DownloadTask{
		URL:  v.Downloads.Client.URL,
		Path: filepath.Join(versionsDir, v.ID, v.ID+".jar"),
		Type: network.DownloadVersion,
	}

	err := downloader.Download(ctx, task)
	if err != nil {
		return fmt.Errorf("Failed downloading: %w", err)
	}

	return nil
}
