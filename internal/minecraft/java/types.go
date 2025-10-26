package java

import "github.com/zerootoad/Astra-Launcher/internal/utils"

type JavaRuntimeIndex struct {
	WindowsX64 map[string][]ManifestRef `json:"windows-x64"`
	WindowsX86 map[string][]ManifestRef `json:"windows-x86"`
	Linux      map[string][]ManifestRef `json:"linux"`
	MacOS      map[string][]ManifestRef `json:"mac-os"`
	MacOSArm64 map[string][]ManifestRef `json:"mac-os-arm64"`
}

type ManifestRef struct {
	Manifest struct {
		URL string `json:"url"`
	} `json:"manifest"`
}

type JavaManifestData struct {
	Files map[string]struct {
		Type       string `json:"type"`
		Executable bool   `json:"executable,omitempty"`
		Target     string `json:"target,omitempty"`
		Downloads  struct {
			Raw  *utils.Artifact `json:"raw,omitempty"`
			LZMA *utils.Artifact `json:"lzma,omitempty"`
		} `json:"downloads"`
	} `json:"files"`
}
