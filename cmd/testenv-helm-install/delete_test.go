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
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexandremahdhaoui/forge/pkg/engineframework"
)

func TestDeleteSucceedsWhenNoChartWasEverInstalled(t *testing.T) {
	err := Delete(context.Background(), engineframework.DeleteInput{
		TestID:   "test-integration-00000000-deadbeef",
		Metadata: map[string]string{},
	}, &Spec{})
	if err != nil {
		t.Fatalf("expected delete to succeed when no chart is there, got %v", err)
	}
}

func TestDeleteLeavesTheChartsToTheirClusterWhenTheKubeconfigIsGone(t *testing.T) {
	programs := t.TempDir()
	started := filepath.Join(programs, "started")

	if err := os.WriteFile(filepath.Join(programs, "helm"), []byte("#!/bin/sh\ntouch "+started+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	t.Setenv("PATH", programs+string(os.PathListSeparator)+os.Getenv("PATH"))

	err := Delete(context.Background(), engineframework.DeleteInput{
		TestID: "test-integration-00000000-deadbeef",
		Metadata: map[string]string{
			"testenv-helm-install.chartCount":          "1",
			"testenv-helm-install.chart.0.releaseName": "podinfo",
			"testenv-kind.kubeconfigPath":              filepath.Join(t.TempDir(), "kubeconfig"),
		},
	}, &Spec{})
	if err != nil {
		t.Fatalf("expected delete to succeed, because the charts end with the cluster of testenv-kind, got %v", err)
	}

	if _, err := os.Stat(started); !os.IsNotExist(err) {
		t.Error("helm started without a kubeconfig, so it can reach the cluster of the user")
	}
}

func TestDeleteTriesEveryChartAndNamesTheOneThatStays(t *testing.T) {
	programs := t.TempDir()
	calls := filepath.Join(programs, "calls")
	kubeconfig := filepath.Join(programs, "kubeconfig")

	for path, content := range map[string]string{
		kubeconfig:                      "",
		filepath.Join(programs, "helm"): "#!/bin/sh\necho \"$@\" >> " + calls + "\ntest \"$2\" != stays\n",
	} {
		if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	t.Setenv("PATH", programs+string(os.PathListSeparator)+os.Getenv("PATH"))

	err := Delete(context.Background(), engineframework.DeleteInput{
		TestID: "test-integration-00000000-deadbeef",
		Metadata: map[string]string{
			"testenv-helm-install.chartCount":          "2",
			"testenv-helm-install.chart.0.releaseName": "goes",
			"testenv-helm-install.chart.1.releaseName": "stays",
			"testenv-kind.kubeconfigPath":              kubeconfig,
		},
	}, &Spec{})
	if err == nil || !strings.Contains(err.Error(), "uninstalling the chart stays") {
		t.Fatalf("a chart that stays needs a failed delete with its name, got %v", err)
	}

	written, err := os.ReadFile(calls)
	if err != nil {
		t.Fatal(err)
	}

	for _, call := range []string{"uninstall stays --ignore-not-found", "uninstall goes --ignore-not-found"} {
		if !strings.Contains(string(written), call) {
			t.Errorf("helm never got %q:\n%s", call, written)
		}
	}
}
