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
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/alexandremahdhaoui/forge/pkg/engineframework"
)

func TestAMissingKindBinaryIsNamedByCreateAndByDelete(t *testing.T) {
	t.Chdir(t.TempDir())
	require.NoError(t, os.WriteFile("forge.yaml", []byte("name: small\nartifactStorePath: store.yaml\n"), 0o600))
	t.Setenv("KIND_BINARY", "")
	require.NoError(t, os.Unsetenv("KIND_BINARY"))

	_, err := Create(t.Context(), engineframework.CreateInput{TestID: "a", TmpDir: t.TempDir()}, nil)
	require.ErrorContains(t, err, "KIND_BINARY")

	require.ErrorContains(t, Delete(t.Context(), engineframework.DeleteInput{TestID: "a"}, nil), "KIND_BINARY")
}
