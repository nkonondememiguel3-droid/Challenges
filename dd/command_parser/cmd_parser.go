package commandparser

import (
	"fmt"
	"strconv"
	"strings"

	"ccdd/engine"
)

func Parse(args []string) (*engine.Config, error) {
	cfg := &engine.Config{
		Bs:  512,
		Ibs: 512,
		Obs: 512,
	}

	for _, arg := range args {
		parts := strings.SplitN(arg, "=", 2)

		if len(parts) != 2 {
			return nil, fmt.Errorf("invalid argument: %s", arg)
		}

		key := parts[0]
		value := parts[1]

		switch key {
			case "bs":
				n, err := strconv.Atoi(value)
				if err != nil {
					return nil, fmt.Errorf("invalid bs value: %w", err)
				}

				cfg.Bs = n
				cfg.Ibs = n
				cfg.Obs = n

			case "ibs":
				n, err := strconv.Atoi(value)
				if err != nil {
					return nil, fmt.Errorf("invalid ibs value: %w", err)
				}

				cfg.Ibs = n

			case "obs":
				n, err := strconv.Atoi(value)
				if err != nil {
					return nil, fmt.Errorf("invalid obs value: %w", err)
				}

				cfg.Obs = n

			case "if":
				cfg.InputFile = value

			case "of":
				cfg.OutputFile = value

			default:
				return nil, fmt.Errorf("unknown option: %s", key)
		}
	}

	return cfg, nil
}
