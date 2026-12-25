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
	"context"
	"fmt"
	"log"
	"path/filepath"

	"github.com/alexandremahdhaoui/forge/pkg/engineframework"
	"github.com/alexandremahdhaoui/forge/pkg/forge"
)

func Create(ctx context.Context, input engineframework.CreateInput, spec *Spec) (*engineframework.TestEnvArtifact, error) {
	log.Printf("Creating kind cluster: testID=%s, stage=%s", input.TestID, input.Stage)

	config, err := forge.ReadSpec()
	if err != nil {
		return nil, fmt.Errorf("failed to read forge spec: %w", err)
	}

	envs, err := readEnvs()
	if err != nil {
		return nil, fmt.Errorf("failed to read environment variables: %w", err)
	}

	name := clusterName(config.Name, input.TestID)
	kubeconfigPath := filepath.Join(input.TmpDir, "kubeconfig")

	if err := doSetup(cluster{Name: name, KubeconfigPath: kubeconfigPath}, envs); err != nil {
		return nil, fmt.Errorf("failed to create kind cluster: %w", err)
	}

	files := map[string]string{
		"testenv-kind.kubeconfig": "kubeconfig",
	}

	metadata := map[string]string{
		"testenv-kind.clusterName":    name,
		"testenv-kind.kubeconfigPath": kubeconfigPath,
	}

	managedResources := []string{
		kubeconfigPath,
	}

	return &engineframework.TestEnvArtifact{
		TestID:           input.TestID,
		Files:            files,
		Metadata:         metadata,
		ManagedResources: managedResources,
		Env: map[string]string{
			"KUBECONFIG": kubeconfigPath,
		},
	}, nil
}

func Delete(ctx context.Context, input engineframework.DeleteInput, _ *Spec) error {
	log.Printf("Deleting kind cluster: testID=%s", input.TestID)

	config, err := forge.ReadSpec()
	if err != nil {
		return fmt.Errorf("failed to read forge spec: %w", err)
	}

	envs, err := readEnvs()
	if err != nil {
		return fmt.Errorf("failed to read environment variables: %w", err)
	}

	name := input.Metadata["testenv-kind.clusterName"]
	kubeconfigPath := input.Metadata["testenv-kind.kubeconfigPath"]

	if name == "" {
		name = clusterName(config.Name, input.TestID)
		log.Printf("Reconstructing cluster name from testID: %s", name)
	}

	if err := doTeardown(cluster{Name: name, KubeconfigPath: kubeconfigPath}, envs); err != nil {
		return fmt.Errorf("failed to delete kind cluster %s: %w", name, err)
	}

	return nil
}
