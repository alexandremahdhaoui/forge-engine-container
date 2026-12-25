//go:build unit

// Copyright 2026 Alexandre Mahdhaoui
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package main

import (
	"bytes"
	"log"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/alexandremahdhaoui/forge/pkg/forge"
)

func TestADetectorOfForgeNeverStartsWithTheVersionOfContainerBuild(t *testing.T) {
	programs := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(programs, "go"), []byte("#!/bin/sh\nexit 1\n"), 0o755))
	t.Setenv("PATH", programs+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("FORGE_RUN_LOCAL_ENABLED", "")
	t.Setenv("FORGE_RUN_LOCAL_BASEDIR", "")
	t.Setenv("GOWORK", "off")

	const own = "v0.1.0-of-container-build"

	previous := Version
	Version = own

	var said bytes.Buffer

	log.SetOutput(&said)
	t.Cleanup(func() {
		Version = previous

		log.SetOutput(os.Stderr)
	})

	_, _, _ = detectDependenciesFromSpec([]forge.DependsOnSpec{{Engine: "forge://go-dependency-detector"}}, forge.BuildSpec{})

	assert.Contains(t, said.String(), "go-dependency-detector")
	assert.NotContains(t, said.String(), own)
}
