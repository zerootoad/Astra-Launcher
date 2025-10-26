package core

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

type Config struct {
	Launcher struct {
		Name             string `toml:"name"`
		Version          string `toml:"version"`
		CloseOnLaunch    bool   `toml:"close_on_launch"`
		AdminMode        bool   `toml:"admin_mode"`
		BackgroundImages bool   `toml:"background_images"`
	} `toml:"launcher"`

	Minecraft struct {
		Username    string `toml:"username"`
		UUID        string `toml:"uuid"`
		Version     string `toml:"version"`
		DemoMode    bool   `toml:"demo_mode"`
		Width       int    `toml:"width"`
		Height      int    `toml:"height"`
		UserType    string `toml:"user_type"`
		VersionType string `toml:"version_type"`

		Auth struct {
			AccessToken string `toml:"access_token"`
			ClientID    string `toml:"client_id"`
			XUID        string `toml:"xuid"`
		} `toml:"auth"`

		Paths struct {
			GameDirectory      string `toml:"game_directory"`
			VersionsDirectory  string `toml:"versions_directory"`
			LibrariesDirectory string `toml:"libraries_directory"`
			JavasDirectory     string `toml:"javas_directory"`
			AssetsDirectory    string `toml:"assets_directory"`
			NativesDirectory   string `toml:"natives_directory"`
			QuickPlayPath      string `toml:"quick_play_path"`
		} `toml:"paths"`

		Features struct {
			IsDemoUser              bool `toml:"is_demo_user"`
			HasCustomResolution     bool `toml:"has_custom_resolution"`
			HasQuickPlaysSupport    bool `toml:"has_quick_plays_support"`
			IsQuickPlaySingleplayer bool `toml:"is_quick_play_singleplayer"`
			IsQuickPlayMultiplayer  bool `toml:"is_quick_play_multiplayer"`
			IsQuickPlayRealms       bool `toml:"is_quick_play_realms"`
		} `toml:"features"`
	} `toml:"minecraft"`
}

func LoadConfig(configPath string) (*Config, error) {
	var cfg Config
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("config file does not exist: %s", configPath)
	}

	if _, err := toml.DecodeFile(configPath, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config: %v", err)
	}

	return &cfg, nil
}

func DefaultConfigPath() string {
	return filepath.Join(".", "config.toml") // change this to "~/.astralauncher/config.toml" later
}
