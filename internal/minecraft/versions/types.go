package versions

import (
	"time"

	"github.com/zerootoad/Astra-Launcher/internal/minecraft/assets"
	"github.com/zerootoad/Astra-Launcher/internal/minecraft/libraries"
	"github.com/zerootoad/Astra-Launcher/internal/utils"
)

type LatestVersion struct {
	Release  string `json:"release"`
	Snapshot string `json:"snapshot"`
}

type VersionInfo struct {
	ID          string    `json:"id"`
	Type        string    `json:"type"`
	URL         string    `json:"url"`
	ReleaseTime time.Time `json:"releaseTime"`
}

type Manifest struct {
	Latest   LatestVersion `json:"latest"`
	Versions []VersionInfo `json:"versions"`
}

type VersionDetails struct {
	ID          string                   `json:"id"`
	Type        string                   `json:"type"`
	MainClass   string                   `json:"mainClass"`
	Assets      string                   `json:"assets"`
	AssetIndex  assets.AssetIndexDetails `json:"assetIndex"`
	JavaVersion struct {
		Component    string `json:"component"`
		MajorVersion int    `json:"majorVersion"`
	} `json:"javaVersion"`
	Downloads struct {
		Client utils.Artifact `json:"client"`
	} `json:"downloads"`
	Libraries []libraries.Library `json:"libraries"`
	Arguments *Arguments          `json:"arguments"`
}

type Classpath struct {
	LibrariesDir string
	VersionDir   string
	VersionJar   string
}

type Arguments struct {
	Game []any `json:"game"`
	Jvm  []any `json:"jvm"`
}
