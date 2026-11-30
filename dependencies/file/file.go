package file

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"opendev.org/airship/kubernetes-entrypoint/entrypoint"
	"opendev.org/airship/kubernetes-entrypoint/logger"
)

// A Resolver waits until a file contains a line.
//
// It is meant for a file that the kubelet projects from a secret, such as a
// credentials snippet that a controller renders from a format with a marker
// comment line. The kubelet replaces the files of a projected volume at once,
// so a file that contains the expected line is the whole version that carries
// it.
//
// The file is never logged, not even on a mismatch: it can hold a password.
type Resolver struct {
	Path string `json:"path"`
	Line string `json:"line"`
}

var _ entrypoint.Resolver = Resolver{}

func init() {
	fileEnv := fmt.Sprintf("%sFILE", entrypoint.DependencyPrefix)
	resolvers, err := fromEnv(fileEnv)
	if err != nil {
		// Waiting for nothing would start the container on the very file
		// the dependency is there to keep it from.
		logger.Error.Printf("Error initializing file dependency: %v", err)
		os.Exit(1)
	}
	for _, resolver := range resolvers {
		entrypoint.Register(resolver)
	}
}

// IsResolved returns true when one of the lines of the file equals Line
func (r Resolver) IsResolved(ctx context.Context, ep entrypoint.EntrypointInterface) (bool, error) {
	content, err := os.ReadFile(r.Path)
	if err != nil {
		return false, err
	}
	for _, line := range strings.Split(string(content), "\n") {
		if strings.TrimSuffix(line, "\r") == r.Line {
			return true, nil
		}
	}
	return false, fmt.Errorf("%s does not contain the expected line yet", r.Path)
}

func (r Resolver) String() string {
	return fmt.Sprintf("File %s", r.Path)
}

// fromEnv reads the value of the jsonEnv variable and returns the Resolvers it
// contains
func fromEnv(jsonEnv string) ([]Resolver, error) {
	resolvers := []Resolver{}
	jsonEnvVal, isSet := os.LookupEnv(jsonEnv)
	if !isSet || strings.TrimSpace(jsonEnvVal) == "" {
		return resolvers, nil
	}

	decoder := json.NewDecoder(strings.NewReader(jsonEnvVal))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&resolvers); err != nil {
		return nil, fmt.Errorf("unable to unmarshal variable %s: %v", jsonEnv, err)
	}

	for _, r := range resolvers {
		if r.Path == "" || r.Line == "" {
			return nil, fmt.Errorf("variable %s: every entry needs a path and a line", jsonEnv)
		}
		if strings.ContainsAny(r.Line, "\r\n") {
			return nil, fmt.Errorf("variable %s: a line must not contain a line break", jsonEnv)
		}
	}

	return resolvers, nil
}
