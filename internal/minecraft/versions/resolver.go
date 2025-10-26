package versions

// Handles the version details unmarshaling the version json into a struct

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path/filepath"

	"github.com/zerootoad/Astra-Launcher/internal/core"
	"github.com/zerootoad/Astra-Launcher/internal/minecraft/arguments"
	"github.com/zerootoad/Astra-Launcher/internal/utils"
)

func ResolveVersion(ctx context.Context, httpClient *http.Client, versionInfo *VersionInfo) (*VersionDetails, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", versionInfo.URL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Unexpected status code: %d", resp.StatusCode)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("Failed to read response: %w", err)
	}

	var details VersionDetails
	if err := json.Unmarshal(data, &details); err != nil {
		return nil, fmt.Errorf("Failed to parse version JSON: %w", err)
	}

	return &details, nil
}

func (a *Arguments) ResolveArguments(cfg *core.Config, version *VersionDetails) ([]string, []string) {
	cp := NewClasspath(cfg.Minecraft.Paths.LibrariesDirectory,
		filepath.Join(cfg.Minecraft.Paths.VersionsDirectory, version.ID),
		version.ID+".jar",
	).BuildClasspath(version.Libraries)

	features := &utils.Features{
		IsDemoUser:              cfg.Minecraft.DemoMode,
		HasCustomResolution:     cfg.Minecraft.Features.HasCustomResolution,
		HasQuickPlaysSupport:    cfg.Minecraft.Features.HasQuickPlaysSupport,
		IsQuickPlaySingleplayer: cfg.Minecraft.Features.IsQuickPlaySingleplayer,
		IsQuickPlayMultiplayer:  cfg.Minecraft.Features.IsQuickPlayMultiplayer,
		IsQuickPlayRealms:       cfg.Minecraft.Features.IsQuickPlayRealms,
	}

	vars := map[string]string{
		"natives_directory": cfg.Minecraft.Paths.NativesDirectory,
		"game_directory":    cfg.Minecraft.Paths.GameDirectory,
		"assets_root":       cfg.Minecraft.Paths.AssetsDirectory,
		"quickPlayPath":     cfg.Minecraft.Paths.QuickPlayPath,

		"launcher_name":    "RetardLauncher",
		"launcher_version": cfg.Launcher.Version,

		"user_type":        cfg.Minecraft.UserType,
		"auth_player_name": cfg.Minecraft.Username,
		"auth_uuid":        cfg.Minecraft.UUID,
		"version_name":     cfg.Minecraft.Version,
		"version_type":     cfg.Minecraft.VersionType,

		"auth_access_token": cfg.Minecraft.Auth.AccessToken,
		"auth_xuid":         cfg.Minecraft.Auth.XUID,
		"clientid":          cfg.Minecraft.Auth.ClientID,

		"assets_index_name": version.AssetIndex.ID,

		"resolution_width":  fmt.Sprintf("%d", cfg.Minecraft.Width),
		"resolution_height": fmt.Sprintf("%d", cfg.Minecraft.Height),

		"classpath": cp,
	}

	jvmArgs := arguments.ProcessArguments(a.Jvm, features, vars)
	gameArgs := arguments.ProcessArguments(a.Game, features, vars)
	return jvmArgs, gameArgs
}
