package utils

// couple functions and general purpose structs

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"runtime"
)

func GetOsRuntime() string {
	if runtime.GOOS == "windows" {
		return "windows"
	}
	return "unix"
}

func GetUserHomeDir() string {
	if runtime.GOOS == "windows" {
		roamingPath := os.Getenv("APPDATA")
		if roamingPath != "" {
			return roamingPath
		}

		home := os.Getenv("HOMEDRIVE") + os.Getenv("HOMEPATH")
		if home == "" {
			home = os.Getenv("USERPROFILE")
		}
		return home
	}
	return os.Getenv("HOME")
}

func PathExists(path string) bool {
	_, err := os.Stat(path)
	if err == nil {
		return true
	}
	if errors.Is(err, fs.ErrNotExist) {
		return false
	}
	return false
}

func CheckCompatability(rules []Rule, features *Features) bool {
	if len(rules) == 0 {
		return true
	}

	os := runtime.GOOS
	arch := runtime.GOARCH

	for _, rule := range rules {
		matches := true

		if rule.Os.Name != "" && rule.Os.Name != os {
			matches = false
		}
		if rule.Os.Arch != "" && rule.Os.Arch != arch {
			matches = false
		}

		if rule.Features != nil {
			if rule.Features.IsDemoUser && !features.IsDemoUser {
				matches = false
			}
			if rule.Features.HasCustomResolution && !features.HasCustomResolution {
				matches = false
			}
			if rule.Features.HasQuickPlaysSupport && !features.HasQuickPlaysSupport {
				matches = false
			}
			if rule.Features.IsQuickPlaySingleplayer && !features.IsQuickPlaySingleplayer {
				matches = false
			}
			if rule.Features.IsQuickPlayMultiplayer && !features.IsQuickPlayMultiplayer {
				matches = false
			}
			if rule.Features.IsQuickPlayRealms && !features.IsQuickPlayRealms {
				matches = false
			}
		}

		if matches {
			switch rule.Action {
			case "allow":
				return true
			case "disallow":
				return false
			}
		}
	}

	return false
}

func (r Rule) String() string {
	return fmt.Sprintf(
		"{Action:%s Os:{Name:%s Arch:%s} Features:%+v}",
		r.Action, r.Os.Name, r.Os.Arch, r.Features,
	)
}
