package core

// helper functions regarding paths for the configs

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
	"github.com/zerootoad/Astra-Launcher/internal/utils"
)

func (cfg *Config) SetPaths(configPath string) error {
	homeDir := utils.GetUserHomeDir()

	mcDir := filepath.Join(homeDir, ".astralauncher")

	paths := &cfg.Minecraft.Paths
	changed := false

	pathExists := func(p string) bool {
		if p == "" {
			return false
		}
		info, err := os.Stat(p)
		return err == nil && info.IsDir()
	}

	assignIfMissing := func(field *string, def string) {
		if !pathExists(*field) {
			*field = def
			changed = true
		}
	}

	assignIfMissing(&paths.GameDirectory, filepath.Join(mcDir))
	assignIfMissing(&paths.VersionsDirectory, filepath.Join(mcDir, "versions"))
	assignIfMissing(&paths.LibrariesDirectory, filepath.Join(mcDir, "libraries"))
	assignIfMissing(&paths.JavasDirectory, filepath.Join(mcDir, "javas"))
	assignIfMissing(&paths.AssetsDirectory, filepath.Join(mcDir, "assets"))
	assignIfMissing(&paths.NativesDirectory, filepath.Join(mcDir, "natives"))
	assignIfMissing(&paths.QuickPlayPath, filepath.Join(mcDir, "quickplay"))

	if !changed {
		return nil
	}

	dirs := []string{
		paths.GameDirectory,
		paths.VersionsDirectory,
		paths.LibrariesDirectory,
		paths.JavasDirectory,
		paths.AssetsDirectory,
		paths.NativesDirectory,
		paths.QuickPlayPath,
	}

	for _, dir := range dirs {
		if err := ensureDir(dir); err != nil {
			return fmt.Errorf("failed to create directory %s: %v", dir, err)
		}
	}

	if err := saveConfig(configPath, cfg); err != nil {
		return fmt.Errorf("failed to save updated config: %v", err)
	}

	return nil
}

func ensureDir(path string) error {
	info, err := os.Stat(path)
	if os.IsNotExist(err) {
		return os.MkdirAll(path, 0755)
	}
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("%s exists but is not a directory", path)
	}
	return nil
}

func saveConfig(path string, cfg *Config) error {
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("failed to open config file for writing: %v", err)
	}
	defer file.Close()

	encoder := toml.NewEncoder(file)
	if err := encoder.Encode(cfg); err != nil {
		return fmt.Errorf("failed to encode TOML config: %v", err)
	}
	return nil
}
