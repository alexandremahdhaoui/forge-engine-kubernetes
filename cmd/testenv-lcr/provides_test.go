//go:build unit

// Copyright 2024 Alexandre Mahdhaoui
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
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/alexandremahdhaoui/forge/pkg/mcptypes"
)

func TestARegistryNamesItsVariablesOnlyWhenItIsEnabled(t *testing.T) {
	none, err := Provides(mcptypes.ConfigValidateInput{}, &Spec{})
	require.NoError(t, err)
	assert.Empty(t, none)

	names, err := Provides(mcptypes.ConfigValidateInput{}, &Spec{Enabled: true})
	require.NoError(t, err)

	kinds := map[string]string{}
	for _, provided := range names {
		require.NoError(t, provided.Check())
		kinds[provided.Name] = provided.Kind
	}

	assert.Equal(t, map[string]string{
		"TESTENV_LCR_FQDN":      "address",
		"TESTENV_LCR_HOST":      "text",
		"TESTENV_LCR_PORT":      "text",
		"TESTENV_LCR_NAMESPACE": "text",
		"TESTENV_LCR_CA_CERT":   "file",
	}, kinds)
}
