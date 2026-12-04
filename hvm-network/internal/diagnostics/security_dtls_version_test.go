package diagnostics

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestSecurityFloorPionDTLSv3(t *testing.T) {
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot resolve security test path")
	}

	moduleRoot := filepath.Clean(
		filepath.Join(filepath.Dir(filename), "..", ".."),
	)

	data, err := os.ReadFile(filepath.Join(moduleRoot, "go.mod"))
	if err != nil {
		t.Fatalf("read go.mod: %v", err)
	}

	const required = "github.com/pion/dtls/v3 v3.1.14"

	if !strings.Contains(string(data), required) {
		t.Fatalf(
			"security floor not satisfied: require %q",
			required,
		)
	}
}
