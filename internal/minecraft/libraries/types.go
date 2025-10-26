package libraries

import "github.com/zerootoad/Astra-Launcher/internal/utils"

type Library struct {
	Name      string `json:"name"`
	Downloads struct {
		Artifact    utils.Artifact            `json:"artifact"`
		Classifiers map[string]utils.Artifact `json:"classifiers,omitempty"`
	} `json:"downloads"`
	Rules   []utils.Rule      `json:"rules,omitempty"`
	Natives map[string]string `json:"natives,omitempty"`
}
