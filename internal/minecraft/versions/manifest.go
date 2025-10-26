package versions

// the versions manifest can be found in 2 types:
// - default: default json, minimal with only necessary info.
// - 2.0: a more rich json, containing information for the version sha1 and complianceLevel
// these 2 types can be obtained by adding "_V2" to base url: version_manifest{here}.json
//
// urls:
// - https://launchermeta.mojang.com/mc/game/version_manifest.json
// - https://piston-meta.mojang.com/mc/game/version_manifest.json
//
//
// What we wanna do here is parse the version_manifest.json and handle it to our needs

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

func FetchManifest(ctx context.Context, httpClient *http.Client) (*Manifest, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", "https://launchermeta.mojang.com/mc/game/version_manifest.json", nil)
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

	var manifest Manifest
	if err := json.NewDecoder(resp.Body).Decode(&manifest); err != nil {
		return nil, fmt.Errorf("Failed decoding manifest: %w", err)
	}

	return &manifest, nil
}

func (m *Manifest) FindVersion(ID string) (*VersionInfo, error) {
	for _, version := range m.Versions {
		if version.ID == ID {
			return &version, nil
		}
	}
	return nil, fmt.Errorf("Version %s not found", ID)
}
