package arguments

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/zerootoad/Astra-Launcher/internal/utils"
)

func ProcessArguments(args []any, features *utils.Features, vars map[string]string) []string {
	var result []string

	for _, arg := range args {
		switch v := arg.(type) {
		case string:
			result = append(result, ReplacePlaceholders(v, vars))

		case map[string]any:
			var tempArg Argument
			data, err := json.Marshal(v)
			if err != nil {
				continue
			}
			if err := json.Unmarshal(data, &tempArg); err != nil {
				continue
			}

			if len(tempArg.Rules) > 0 && !utils.CheckCompatability(tempArg.Rules, features) {
				continue
			}

			var values []string
			if err := json.Unmarshal(tempArg.Value, &values); err == nil {
				for _, val := range values {
					result = append(result, ReplacePlaceholders(val, vars))
				}
				continue
			}

			var single string
			if err := json.Unmarshal(tempArg.Value, &single); err == nil {
				result = append(result, ReplacePlaceholders(single, vars))
			}
		}
	}
	return result
}

func ReplacePlaceholders(input string, vars map[string]string) string {
	return os.Expand(input, func(key string) string {
		val, ok := vars[key]
		if !ok {
			return fmt.Sprintf("${%s}", key)
		}
		return val
	})
}
