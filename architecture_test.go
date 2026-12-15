// Copyright 2021-2026 ALTESSA SOLUTIONS INC.
// Use of this source code is governed by the MIT license that can be found in
// the LICENSE file.

package mongox_test

import (
	"bytes"
	"encoding/json"
	"os/exec"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// Check the owning module as go-atlas-core also hosts the separately released decimal128 module.
func TestProductionDependencies(t *testing.T) {
	t.Parallel()

	const module = "github.com/altessa-s/go-mongox"

	edges := map[string][]string{
		"bsonbound":  nil,
		"bsoncodec":  {"bsonfilter"},
		"bsonfilter": {"bsonbound", "bsonraw"},
		"bsonraw":    nil,
		"indexes":    nil,
	}

	type pkg struct {
		ImportPath string
		Standard   bool
		Module     *struct{ Path string }
		Imports    []string
	}

	out, err := exec.CommandContext(t.Context(), "go", "list", "-deps", "-json=ImportPath,Standard,Module,Imports", "./...").Output()
	require.NoError(t, err)

	packages := map[string]pkg{}

	dec := json.NewDecoder(bytes.NewReader(out))
	for dec.More() {
		var p pkg

		require.NoError(t, dec.Decode(&p))
		packages[p.ImportPath] = p
	}

	for path, p := range packages {
		if p.Module == nil || p.Module.Path != module || (path == module && len(p.Imports) == 0) {
			continue
		}

		name := strings.TrimPrefix(path, module+"/")
		require.Contains(t, edges, name)

		for _, dep := range p.Imports {
			q := packages[dep]

			if q.Standard {
				continue
			}

			require.NotNil(t, q.Module, "%s imports %s", path, dep)

			switch q.Module.Path {
			case module:
				require.Contains(t, edges[name], strings.TrimPrefix(dep, module+"/"), "%s imports %s", path, dep)
			case "github.com/altessa-s/go-atlas-core", "github.com/altessa-s/go-atlas-core/types/decimal128", "github.com/shopspring/decimal", "go.mongodb.org/mongo-driver/v2":
			default:
				t.Errorf("%s imports %s from disallowed module %s", path, dep, q.Module.Path)
			}
		}
	}
}

// The module graph, test-only requirements included, holds no go-aip module: go-aip depends on go-mongox, never the reverse.
func TestModuleGraphHasNoGoAIP(t *testing.T) {
	t.Parallel()

	cmd := exec.CommandContext(t.Context(), "go", "list", "-m", "all")
	cmd.Env = append(cmd.Environ(), "GOWORK=off")

	out, err := cmd.Output()
	require.NoError(t, err)

	const root = "github.com/altessa-s/go-aip"

	for line := range strings.Lines(string(out)) {
		path, _, _ := strings.Cut(strings.TrimSpace(line), " ")
		require.False(t, path == root || strings.HasPrefix(path, root+"/"), "go-mongox must not require the go-aip module %s", path)
	}
}
