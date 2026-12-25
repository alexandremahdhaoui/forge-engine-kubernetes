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
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTheNameOfANodeFitsIntoALabelOfKubernetes(t *testing.T) {
	const testID = "test-cluster-20261225-154fb868"

	assert.Equal(t, "small-"+testID, clusterName("small", testID))
	assert.Equal(t, "twenty-letter-name-"+testID, clusterName("twenty-letter-name", testID))
	assert.Equal(t, "engine-kubernetes-"+testID, clusterName("forge-engine-kubernetes", testID))

	name := clusterName("project", "test-"+strings.Repeat("a", 60)+"-20261225-154fb868")
	assert.Len(t, name+"-control-plane", 63)
	assert.True(t, strings.HasSuffix(name, "-20261225-154fb868"))
}
