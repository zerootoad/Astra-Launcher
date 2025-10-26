package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/zerootoad/Astra-Launcher/internal/core"
	"github.com/zerootoad/Astra-Launcher/internal/minecraft/assets"
	"github.com/zerootoad/Astra-Launcher/internal/minecraft/java"
	"github.com/zerootoad/Astra-Launcher/internal/minecraft/versions"
	"github.com/zerootoad/Astra-Launcher/internal/network"
)

func main() {
	configPath := core.DefaultConfigPath()

	cfg, err := core.LoadConfig(configPath)
	if err != nil {
		log.Fatalf("Error loading config: %v", err)
		return
	}

	if err := cfg.SetPaths(configPath); err != nil {
		log.Fatalf("Error setting paths: %v", err)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	downloader := network.NewDownloader(nil)
	httpClient := downloader.HTTPClient

	versionID := cfg.Minecraft.Version
	fmt.Printf("Preparing to install Minecraft %s for %s\n", versionID, cfg.Minecraft.Username)

	manifest, err := versions.FetchManifest(ctx, httpClient)
	if err != nil {
		log.Fatalf("Failed to fetch manifest: %v", err)
		return
	}

	versionInfo, err := manifest.FindVersion(versionID)
	if err != nil {
		log.Fatalf("Failed to find version %s: %v", versionID, err)
		return
	}

	versionDetails, err := versions.ResolveVersion(ctx, httpClient, versionInfo)
	if err != nil {
		log.Fatalf("Failed to resolve version %s: %v", versionID, err)
		return
	}

	err = versionDetails.DownloadVersion(ctx, downloader, *versionInfo, cfg.Minecraft.Paths.VersionsDirectory, cfg.Minecraft.Paths.LibrariesDirectory)
	if err != nil {
		log.Fatalf("Failed to download version: %v", err)
		return
	}

	err = java.DownloadJavaRuntime(ctx, downloader, versionDetails.JavaVersion.Component, cfg.Minecraft.Paths.JavasDirectory)
	if err != nil {
		log.Fatalf("Java runtime download failed: %v", err)
		return
	}

	index, err := assets.FetchIndex(ctx, *httpClient, versionDetails.AssetIndex, cfg.Minecraft.Paths.AssetsDirectory)
	if err != nil {
		log.Fatalf("Failed to fetch asset index: %v", err)
		return
	}

	err = index.DownloadAssets(ctx, downloader, cfg.Minecraft.Paths.AssetsDirectory)
	if err != nil {
		log.Fatalf("Failed downloading assets: %v", err)
		return
	}

	jvmArgs, gameArgs := versionDetails.Arguments.ResolveArguments(cfg, versionDetails)

	jvmFile, err := os.Create("jvmArgs.txt")
	if err != nil {
		log.Fatalf("Failed to create jvmArgs.txt: %v", err)
		return
	}
	defer jvmFile.Close()
	_, _ = jvmFile.WriteString(strings.Join(jvmArgs, "\n"))

	gameFile, err := os.Create("gameArgs.txt")
	if err != nil {
		log.Fatalf("Failed to create gameArgs.txt: %v", err)
		return
	}
	defer gameFile.Close()
	_, _ = gameFile.WriteString(strings.Join(gameArgs, "\n"))

	// fmt.Println("\nResolved JVM Arguments: ")
	// for _, arg := range jvmArgs {
	// 	fmt.Print(arg + " ")
	// }

	// fmt.Println("\nResolved Game Arguments: ")
	// for _, arg := range gameArgs {
	// 	fmt.Print(arg + " ")
	// }

	fmt.Println("\n=== Installation completed successfully ===")
	fmt.Printf("%s %s\n", cfg.Launcher.Name, cfg.Launcher.Version)
	fmt.Printf("Minecraft %s installed at: %s\n", versionID, cfg.Minecraft.Paths.GameDirectory)

	javaRuntime := java.GetJavaRuntime(cfg.Minecraft.Paths.JavasDirectory, versionDetails.JavaVersion.Component)

	allArgs := append(jvmArgs, "net.minecraft.client.main.Main")
	allArgs = append(allArgs, gameArgs...)

	err = java.Execute(javaRuntime, &allArgs)
	if err != nil {
		log.Fatalf("Failed executing: %v", err)
		return
	}
}
