package libraries

// the library resolver to handle rules and classifiers for older versions

import (
	"runtime"

	"github.com/zerootoad/Astra-Launcher/internal/utils"
)

func (l *Library) GetNativeLib() *utils.Artifact {
	if l.Natives == nil {
		return nil
	}

	os := runtime.GOOS

	if os == "darwin" {
		os = "osx"
	}

	classifier, ok := l.Natives[os]
	if !ok {
		return nil
	}

	if artifact, ok := l.Downloads.Classifiers[classifier]; ok {
		return &artifact
	}

	return nil
}

func (l *Library) GetArtifact() *utils.Artifact {
	if native := l.GetNativeLib(); native != nil {
		return native
	}
	return &l.Downloads.Artifact
}
