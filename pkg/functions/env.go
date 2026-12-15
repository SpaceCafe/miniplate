package functions

import (
	"fmt"
	"os"
	"strings"
)

type EnvFuncs struct{}

func (EnvFuncs) Getenv(key string, def ...string) (out string) {
	out, _ = EnvFuncs{}.MustGetenv(key, def...)

	return
}

func (EnvFuncs) GetenvSlice(key string, sep string, def ...string) []string {
	out, err := EnvFuncs{}.MustGetenvSlice(key, sep, def...)
	if err != nil {
		return []string{}
	}

	return out
}

func (EnvFuncs) MustGetenv(key string, def ...string) (string, error) {
	v, ok := os.LookupEnv(key)
	if ok {
		return strings.TrimSpace(v), nil
	}

	v, ok = os.LookupEnv(key + "_FILE")
	if ok {
		if (FileFuncs{}.IsFile(strings.TrimSpace(v))) {
			out, err := FileFuncs{}.Read(v)

			return strings.TrimSpace(out), err
		}

		return "", fmt.Errorf(
			"%w: environment variable %s_FILE is not a file",
			ErrInvalidArgument,
			key,
		)
	}

	if len(def) > 0 {
		return def[0], nil
	}

	return "", fmt.Errorf("%w: environment variable %s not set", ErrInvalidArgument, key)
}

func (EnvFuncs) MustGetenvSlice(key string, sep string, def ...string) ([]string, error) {
	out, err := EnvFuncs{}.MustGetenv(key, def...)
	if err != nil {
		return nil, err
	}

	if out == "" {
		return []string{}, nil
	}

	return CollectionFuncs{}.SliceTrimSpace(strings.Split(out, sep)), nil
}
