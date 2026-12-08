package executor

import (
	"fmt"
	"strings"

	"github.com/inadiooouuu/command-crafter/internal/paths"
)

func substitute(steps []string, args []string, configDir string) []string {
	result := make([]string, len(steps))
	for i, step := range steps {
		replaced := step
		for j, arg := range args {
			replaced = strings.ReplaceAll(replaced, fmt.Sprintf("$%d", j+1), arg)
		}
		replaced = strings.ReplaceAll(replaced, "{{templates}}", paths.Templates(configDir))
		replaced = strings.ReplaceAll(replaced, "{{config}}", configDir)
		result[i] = replaced
	}
	return result
}
