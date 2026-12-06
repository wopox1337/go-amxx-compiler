package driver

import (
	"fmt"
	"os"
	"strings"

	"github.com/wopox1337/go-amxx-compiler/internal/engine"
)

func reproducibilityArguments(args []string) ([]string, engine.Reproducibility, error) {
	var options engine.Reproducibility
	epoch, useEpoch := os.LookupEnv("SOURCE_DATE_EPOCH")
	epochSource := "SOURCE_DATE_EPOCH"
	pawnArgs := make([]string, 0, len(args))
	for i, arg := range args {
		name, value, hasValue := strings.Cut(arg, "=")
		switch {
		case i == 0:
			pawnArgs = append(pawnArgs, arg)
		case name == "--source-date-epoch":
			epoch, useEpoch, epochSource = value, true, name
		case name == "--file-prefix-map":
			mapping, err := engine.ParsePathPrefix(value)
			if !hasValue || err != nil {
				return nil, options, fmt.Errorf("%s requires FROM=TO with a nonempty source prefix and a slash-separated destination", name)
			}
			options.Paths = append(options.Paths, mapping)
		default:
			pawnArgs = append(pawnArgs, arg)
		}
	}
	if useEpoch {
		timestamp, err := engine.ParseEpoch(epoch)
		if err != nil {
			return nil, options, fmt.Errorf("%s: %w", epochSource, err)
		}
		options.Timestamp = &timestamp
	}
	return pawnArgs, options, nil
}
