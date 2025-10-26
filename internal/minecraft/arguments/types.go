package arguments

import (
	"encoding/json"

	"github.com/zerootoad/Astra-Launcher/internal/utils"
)

type Argument struct {
	Value json.RawMessage `json:"value"`
	Rules []utils.Rule    `json:"rules,omitempty"`
}
