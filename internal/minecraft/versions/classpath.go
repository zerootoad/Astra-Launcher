package versions

import (
	"path/filepath"
	"strings"

	"github.com/zerootoad/Astra-Launcher/internal/minecraft/libraries"
)

func NewClasspath(librariesDir, versionDir, versionJar string) *Classpath {
	return &Classpath{
		LibrariesDir: librariesDir,
		VersionDir:   versionDir,
		VersionJar:   versionJar,
	}
}

func (c *Classpath) BuildClasspath(libraries []libraries.Library) string {
	var paths []string

	for _, lib := range libraries {
		path := filepath.Join(
			c.LibrariesDir,
			strings.ReplaceAll(lib.Downloads.Artifact.Path, "/", string(filepath.Separator)),
		)
		paths = append(paths, path)
	}

	versionJarPath := filepath.Join(c.VersionDir, c.VersionJar)
	paths = append(paths, versionJarPath)

	return strings.Join(paths, string(filepath.ListSeparator))
}
