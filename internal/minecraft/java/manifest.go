package java

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"

	"github.com/zerootoad/Astra-Launcher/internal/network"
)

func DownloadJavaRuntime(ctx context.Context, downloader *network.Downloader, javaComponent string, javasDir string) error {
	componentDir := filepath.Join(javasDir, javaComponent)
	if err := os.MkdirAll(componentDir, os.ModePerm); err != nil {
		return fmt.Errorf("failed to create java directory: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://launchermeta.mojang.com/v1/products/java-runtime/2ec0cc96c44e5a76b9c8b7c39df7210883d12871/all.json", nil)
	if err != nil {
		return fmt.Errorf("failed creating request: %w", err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed fetching runtime index: %w", err)
	}
	defer resp.Body.Close()

	indexData, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed reading runtime index: %w", err)
	}

	var index JavaRuntimeIndex
	if err := json.Unmarshal(indexData, &index); err != nil {
		return fmt.Errorf("failed decoding runtime index: %w", err)
	}

	manifestURL, err := selectManifestURL(index, javaComponent)
	if err != nil {
		return err
	}

	reqManifest, err := http.NewRequestWithContext(ctx, http.MethodGet, manifestURL, nil)
	if err != nil {
		return fmt.Errorf("failed creating manifest request: %w", err)
	}
	respManifest, err := http.DefaultClient.Do(reqManifest)
	if err != nil {
		return fmt.Errorf("failed fetching manifest: %w", err)
	}
	defer respManifest.Body.Close()

	manifestData, err := io.ReadAll(respManifest.Body)
	if err != nil {
		return fmt.Errorf("failed reading manifest: %w", err)
	}

	var manifest JavaManifestData
	if err := json.Unmarshal(manifestData, &manifest); err != nil {
		return fmt.Errorf("failed decoding manifest JSON: %w", err)
	}

	return downloadRuntimeFiles(ctx, downloader, manifest, componentDir)
}

func selectManifestURL(index JavaRuntimeIndex, javaComponent string) (string, error) {
	switch runtime.GOOS {
	case "windows":
		if runtime.GOARCH == "amd64" {
			if v, ok := index.WindowsX64[javaComponent]; ok && len(v) > 0 {
				return v[0].Manifest.URL, nil
			}
		} else {
			if v, ok := index.WindowsX86[javaComponent]; ok && len(v) > 0 {
				return v[0].Manifest.URL, nil
			}
		}

	case "linux":
		if v, ok := index.Linux[javaComponent]; ok && len(v) > 0 {
			return v[0].Manifest.URL, nil
		}

	case "darwin":
		if runtime.GOARCH == "arm64" {
			if v, ok := index.MacOSArm64[javaComponent]; ok && len(v) > 0 {
				return v[0].Manifest.URL, nil
			}
		} else {
			if v, ok := index.MacOS[javaComponent]; ok && len(v) > 0 {
				return v[0].Manifest.URL, nil
			}
		}
	}

	return "", fmt.Errorf("no compatible manifest found for %s (%s/%s)", javaComponent, runtime.GOOS, runtime.GOARCH)
}
