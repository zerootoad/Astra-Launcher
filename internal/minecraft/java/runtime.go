package java

import (
	"path/filepath"

	"github.com/zerootoad/Astra-Launcher/internal/utils"
)

func GetJavaRuntime(javasDir string, javaComponent string) string {
	componentPath := filepath.Join(javasDir, javaComponent)
	if utils.GetOsRuntime() == "windows" {
		return componentPath + "/bin/javaw.exe"
	}
	return componentPath + "/bin/java"
}
