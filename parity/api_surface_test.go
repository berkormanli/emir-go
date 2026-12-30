package parity_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

type apiManifestFile struct {
	Name     string `json:"name"`
	Version  string `json:"version"`
	Packages []struct {
		Specifier string `json:"specifier"`
		Path      string `json:"path"`
		Exports   []struct {
			Name string `json:"name"`
			Kind string `json:"kind"`
			File string `json:"file"`
		} `json:"exports"`
	} `json:"packages"`
}

type capabilitiesFile struct {
	Name     string `json:"name"`
	Version  string `json:"version"`
	Packages map[string]struct {
		Exports []string `json:"exports"`
	} `json:"packages"`
}

func TestAPISurfaceAndCapabilities(t *testing.T) {
	repoRoot := filepath.Join("..")

	// 1. Assert api.json is strictly up to date via cmd/apisurface --check.
	cmd := exec.Command("go", "run", "./cmd/apisurface", "--check")
	cmd.Dir = repoRoot
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("api.json check failed: %v\n%s", err, string(out))
	}

	// 2. Assert capabilities.json agrees with api.json.
	var api apiManifestFile
	rawAPI, err := os.ReadFile(filepath.Join(repoRoot, "api.json"))
	if err != nil {
		t.Fatalf("read api.json: %v", err)
	}
	if err := json.Unmarshal(rawAPI, &api); err != nil {
		t.Fatalf("unmarshal api.json: %v", err)
	}

	var caps capabilitiesFile
	rawCaps, err := os.ReadFile(filepath.Join(repoRoot, "capabilities.json"))
	if err != nil {
		t.Fatalf("read capabilities.json: %v", err)
	}
	if err := json.Unmarshal(rawCaps, &caps); err != nil {
		t.Fatalf("unmarshal capabilities.json: %v", err)
	}

	if caps.Name != api.Name {
		t.Fatalf("name mismatch: capabilities=%q api=%q", caps.Name, api.Name)
	}
	if caps.Version != api.Version {
		t.Fatalf("version mismatch: capabilities=%q api=%q", caps.Version, api.Version)
	}

	exportsByPkg := make(map[string]map[string]bool, len(api.Packages))
	for _, pkg := range api.Packages {
		set := make(map[string]bool, len(pkg.Exports))
		for _, ex := range pkg.Exports {
			set[ex.Name] = true
		}
		exportsByPkg[pkg.Path] = set
	}

	for pkgName, capPkg := range caps.Packages {
		set, ok := exportsByPkg[pkgName]
		if !ok {
			t.Fatalf("capabilities.json lists package %q missing from api.json", pkgName)
		}
		for _, sym := range capPkg.Exports {
			if !set[sym] {
				t.Fatalf("capabilities.json lists export %s.%s missing from api.json", pkgName, sym)
			}
		}
	}
}
