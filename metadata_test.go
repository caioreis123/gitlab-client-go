//
// Copyright 2022, Timo Furrer <tuxtimo@gmail.com>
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
//

package gitlab

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetMetadata(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/metadata",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodGet)
			fmt.Fprint(w, `{
        "version": "15.6.0-pre",
        "revision": "016e8d8bdc3",
        "enterprise": true,
        "kas": {
          "enabled": true,
          "externalUrl": "wss://kas.gitlab.example.com",
          "externalK8sProxyUrl": "https://kas.gitlab.example.com/k8s-proxy",
          "version": "15.6.0-rc2"
        },
        "plan": "ultimate"
      }`)
		})

	version, _, err := client.Metadata.GetMetadata()
	require.NoError(t, err)

	want := &Metadata{
		Version: "15.6.0-pre", Revision: "016e8d8bdc3", KAS: MetadataKAS{
			Enabled:             true,
			ExternalURL:         "wss://kas.gitlab.example.com",
			ExternalK8SProxyURL: "https://kas.gitlab.example.com/k8s-proxy",
			Version:             "15.6.0-rc2",
		},
		Enterprise: true,
		Plan:       new("ultimate"),
	}
	assert.Equal(t, want, version)
}

func TestGetMetadata_NullPlan(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN an instance whose subscriptions are scoped to each namespace,
	// which reports its plan as null
	mux.HandleFunc("/api/v4/metadata",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodGet)
			fmt.Fprint(w, `{"version": "19.7.0-pre", "revision": "016e8d8bdc3", "enterprise": true, "plan": null}`)
		})

	// WHEN the metadata is read
	metadata, _, err := client.Metadata.GetMetadata()

	// THEN the plan is nil
	require.NoError(t, err)
	assert.Nil(t, metadata.Plan)
	assert.Equal(t, "19.7.0-pre", metadata.Version)
}

func TestGetMetadata_NoPlan(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN an instance on a release before 19.6, which sends no plan
	mux.HandleFunc("/api/v4/metadata",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodGet)
			fmt.Fprint(w, `{"version": "19.5.0-ee", "revision": "016e8d8bdc3", "enterprise": true}`)
		})

	// WHEN the metadata is read
	metadata, _, err := client.Metadata.GetMetadata()

	// THEN the plan is nil
	require.NoError(t, err)
	assert.Nil(t, metadata.Plan)
	assert.Equal(t, "19.5.0-ee", metadata.Version)
}
