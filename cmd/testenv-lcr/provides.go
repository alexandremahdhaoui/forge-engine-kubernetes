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
	"github.com/alexandremahdhaoui/forge/pkg/forge"
	"github.com/alexandremahdhaoui/forge/pkg/mcptypes"
)

const (
	fqdnVariable          = "TESTENV_LCR_FQDN"
	hostVariable          = "TESTENV_LCR_HOST"
	portVariable          = "TESTENV_LCR_PORT"
	namespaceVariable     = "TESTENV_LCR_NAMESPACE"
	caCertificateVariable = "TESTENV_LCR_CA_CERT"
)

func Provides(_ mcptypes.ConfigValidateInput, spec *Spec) ([]forge.ProvidedName, error) {
	if !spec.Enabled {
		return []forge.ProvidedName{}, nil
	}

	return []forge.ProvidedName{
		{Name: fqdnVariable, Kind: forge.ProvidedAddress, Field: "enabled"},
		{Name: hostVariable, Kind: forge.ProvidedText, Field: "enabled"},
		{Name: portVariable, Kind: forge.ProvidedText, Field: "enabled"},
		{Name: namespaceVariable, Kind: forge.ProvidedText, Field: "namespace"},
		{Name: caCertificateVariable, Kind: forge.ProvidedFile, Field: "enabled"},
	}, nil
}
