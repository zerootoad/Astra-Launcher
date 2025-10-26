package assets

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"

	"github.com/schollz/progressbar/v3"
	"github.com/zerootoad/Astra-Launcher/internal/network"
)

func FetchIndex(ctx context.Context, httpClient http.Client, assetIndex AssetIndexDetails, assetsDir string) (*Index, error) {
	bar := progressbar.NewOptions(
		1,
		progressbar.OptionSetDescription("Downloading "+assetIndex.ID+".json..."),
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

	req, err := http.NewRequestWithContext(ctx, "GET", assetIndex.URL, nil)
	if err != nil {
		return nil, fmt.Errorf("Failed to create request: %w", err)
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Unexpected status code: %d", resp.StatusCode)
	}

	var index Index
	if err := json.NewDecoder(resp.Body).Decode(&index); err != nil {
		return nil, fmt.Errorf("Failed decoding manifest: %w", err)
	}
	index.AssetIndex = assetIndex

	task := network.DownloadTask{
		URL:  index.AssetIndex.URL,
		Path: filepath.Join(assetsDir, "indexes", index.AssetIndex.ID+".json"),
		Sha1: index.AssetIndex.Sha1,
		Type: network.DownloadAsset,
	}
	if err := network.NewDownloader(nil).Download(ctx, task); err != nil {
		return nil, fmt.Errorf("failed to download %s: %w", index.AssetIndex.ID+".json", err)
	}

	return &index, nil
}
