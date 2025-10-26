package java

import (
	"os"
	"os/exec"

	"github.com/zerootoad/Astra-Launcher/internal/utils"
)

func Execute(JavaRuntime string, JvmArguments *[]string) error {
	if utils.GetOsRuntime() == "windows" {
		args := append([]string{"/C", JavaRuntime}, *JvmArguments...)
		cmd := exec.Command("cmd", args...)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return err
		}
		return nil
	}

	cmd := exec.Command(JavaRuntime, *JvmArguments...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return err
	}
	return nil
}
