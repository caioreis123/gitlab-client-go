//
// Copyright 2021, Sander van Harmelen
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
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetSettings(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/application/settings", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `{"id":1,    "default_projects_limit" : 100000}`)
	})

	settings, _, err := client.Settings.GetSettings()
	require.NoError(t, err)

	want := &Settings{ID: 1, DefaultProjectsLimit: 100000}
	assert.Equal(t, want, settings)
}

func TestUpdateSettings(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/application/settings", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		fmt.Fprint(w, `{"default_projects_limit" : 100}`)
	})

	options := &UpdateSettingsOptions{
		DefaultProjectsLimit: new(int64(100)),
	}
	settings, _, err := client.Settings.UpdateSettings(options)
	require.NoError(t, err)

	want := &Settings{DefaultProjectsLimit: 100}
	assert.Equal(t, want, settings)
}

func TestSettingsWithEmptyContainerRegistry(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/application/settings", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `{"id":1, "container_registry_import_created_before": ""}`)
	})

	settings, _, err := client.Settings.GetSettings()
	require.NoError(t, err)

	want := &Settings{ID: 1, ContainerRegistryImportCreatedBefore: nil}
	assert.Equal(t, want, settings)
}

func TestSettingsDefaultBranchProtectionDefaults(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/application/settings", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		testBodyJSON(t, r, map[string]any{
			"default_branch_protection_defaults": map[string]any{
				"allowed_to_push": []any{
					map[string]any{"access_level": float64(30)},
				},
			},
		})

		fmt.Fprint(w, `{"id":1,    "default_projects_limit" : 100000}`)
	})

	_, _, err := client.Settings.UpdateSettings(&UpdateSettingsOptions{
		DefaultBranchProtectionDefaults: &DefaultBranchProtectionDefaultsOptions{
			AllowedToPush: []*GroupAccessLevel{
				{AccessLevel: new(DeveloperPermissions)},
			},
		},
	})
	require.NoError(t, err)
}

func TestSettingsDefaultBranchProtectionDefaultsClearAllowedToPush(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/application/settings", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		// An explicit empty slice must be sent as "[]", not omitted, so
		// callers can clear a previously configured rule.
		testBodyJSON(t, r, map[string]any{
			"default_branch_protection_defaults": map[string]any{
				"allowed_to_push": []any{},
			},
		})

		fmt.Fprint(w, `{"id":1, "default_projects_limit" : 100000}`)
	})

	_, _, err := client.Settings.UpdateSettings(&UpdateSettingsOptions{
		DefaultBranchProtectionDefaults: &DefaultBranchProtectionDefaultsOptions{
			AllowedToPush: []*GroupAccessLevel{},
		},
	})
	require.NoError(t, err)
}

func TestSettings_RequestBody(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/application/settings", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		testBodyJSON(t, r, map[string]any{
			"enforce_ci_inbound_job_token_scope_enabled": true,
		})

		fmt.Fprint(w, `{"id":1, "default_projects_limit" : 100000, "enforce_ci_inbound_job_token_scope_enabled": true}`)
	})

	_, _, err := client.Settings.UpdateSettings(&UpdateSettingsOptions{
		EnforceCIInboundJobTokenScopeEnabled: new(true),
	})
	require.NoError(t, err)
}

func TestUpdateSettings_AnonymousSearchesAllowed(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/application/settings", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		testBodyJSON(t, r, map[string]any{
			"anonymous_searches_allowed": true,
		})

		fmt.Fprint(w, `{"id":1,   "anonymous_searches_allowed" : true}`)
	})

	_, _, err := client.Settings.UpdateSettings(&UpdateSettingsOptions{
		AnonymousSearchesAllowed: new(true),
	})
	require.NoError(t, err)
}

func TestGetSettings_AnonymousSearchesAllowed(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/application/settings", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `{
			"id": 1,
			"default_projects_limit": 100000,
			"anonymous_searches_allowed": true
		}`)
	})

	settings, _, err := client.Settings.GetSettings()
	require.NoError(t, err)

	assert.True(t, settings.AnonymousSearchesAllowed)
}

func TestSettings_SentryEnabled(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/application/settings", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			testMethod(t, r, http.MethodGet)
			fmt.Fprint(w, `{"id":1, "sentry_enabled": false}`)
			return
		}

		if r.Method == http.MethodPut {
			testMethod(t, r, http.MethodPut)
			fmt.Fprint(w, `{"id":1, "sentry_enabled": true}`)
		}
	})

	// Get current settings
	settings, _, err := client.Settings.GetSettings()
	assert.NoError(t, err)
	assert.False(t, settings.SentryEnabled)

	// Update the setting
	updated, _, err := client.Settings.UpdateSettings(&UpdateSettingsOptions{
		SentryEnabled: new(true),
	})
	assert.NoError(t, err)
	assert.True(t, updated.SentryEnabled)
}

func TestUpdateSettings_LockMembershipsToSAML(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	var requestBody map[string]any
	mux.HandleFunc("/api/v4/application/settings", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)

		err := json.NewDecoder(r.Body).Decode(&requestBody)
		assert.NoError(t, err)

		fmt.Fprint(w, `{"id":1, "lock_memberships_to_saml": true}`)
	})

	_, _, err := client.Settings.UpdateSettings(&UpdateSettingsOptions{
		LockMembershipsToSAML: new(true),
	})
	require.NoError(t, err)

	want := map[string]any{
		"lock_memberships_to_saml": true,
	}

	assert.Equal(t, want["lock_memberships_to_saml"], requestBody["lock_memberships_to_saml"])
}

func TestGetSettings_LockMembershipsToSAML(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/application/settings", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `{
			"id": 1,
			"lock_memberships_to_saml": true
		}`)
	})

	settings, _, err := client.Settings.GetSettings()
	require.NoError(t, err)

	assert.True(t, settings.LockMembershipsToSAML)
}

func TestUpdateSettings_SecretPushProtectionAvailable(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	var requestBody map[string]any
	mux.HandleFunc("/api/v4/application/settings", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)

		err := json.NewDecoder(r.Body).Decode(&requestBody)
		assert.NoError(t, err)

		fmt.Fprint(w, `{"id":1, "secret_push_protection_available": true}`)
	})

	_, _, err := client.Settings.UpdateSettings(&UpdateSettingsOptions{
		SecretPushProtectionAvailable: new(true),
	})
	require.NoError(t, err)

	want := map[string]any{
		"secret_push_protection_available": true,
	}

	assert.Equal(t, want["secret_push_protection_available"], requestBody["secret_push_protection_available"])
}

func TestGetSettings_SecretPushProtectionAvailable(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/application/settings", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `{
			"id": 1,
			"secret_push_protection_available": true
		}`)
	})

	settings, _, err := client.Settings.GetSettings()
	require.NoError(t, err)

	assert.True(t, settings.SecretPushProtectionAvailable)
}

func TestGetSettings_PreventMergeRequestsApproval(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN an instance that prevents approval by the author and by committers
	mux.HandleFunc("/api/v4/application/settings", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `{
			"id": 1,
			"prevent_merge_requests_author_approval": true,
			"prevent_merge_requests_committers_approval": true
		}`)
	})

	// WHEN the settings are read
	settings, _, err := client.Settings.GetSettings()
	require.NoError(t, err)

	// THEN both settings are decoded as set
	assert.True(t, settings.PreventMergeRequestsAuthorApproval)
	assert.True(t, settings.PreventMergeRequestsCommittersApproval)
}
