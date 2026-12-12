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
		fmt.Fprint(w, `{"id":1, "default_projects_limit":100000, "enable_member_promotion_management":true}`)
	})

	settings, _, err := client.Settings.GetSettings()
	require.NoError(t, err)

	want := &Settings{ID: 1, DefaultProjectsLimit: 100000, EnableMemberPromotionManagement: true}
	assert.Equal(t, want, settings)
}

func TestUpdateSettings(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/application/settings", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		testBodyJSON(t, r, map[string]any{
			"default_projects_limit":             float64(100),
			"enable_member_promotion_management": false,
		})
		fmt.Fprint(w, `{"default_projects_limit" : 100}`)
	})

	options := &UpdateSettingsOptions{
		DefaultProjectsLimit:            new(int64(100)),
		EnableMemberPromotionManagement: new(false),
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

func TestUpdateSettings_SearchRateLimitAllowlistRaw(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/application/settings", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		testBodyJSON(t, r, map[string]any{
			"search_rate_limit_allowlist_raw": "root,foo.bar",
		})

		fmt.Fprint(w, `{"id":1, "search_rate_limit_allowlist_raw": "root,foo.bar"}`)
	})

	settings, _, err := client.Settings.UpdateSettings(&UpdateSettingsOptions{
		SearchRateLimitAllowlistRaw: new("root,foo.bar"),
	})

	require.NoError(t, err)
	assert.Equal(t, "root,foo.bar", settings.SearchRateLimitAllowlistRaw)
}

func TestGetSettings_SearchRateLimitAllowlistRaw(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/application/settings", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `{"id":1, "search_rate_limit_allowlist_raw": "root\nfoo.bar"}`)
	})

	settings, _, err := client.Settings.GetSettings()

	require.NoError(t, err)
	assert.Equal(t, "root\nfoo.bar", settings.SearchRateLimitAllowlistRaw)
}

func TestUpdateSettings_O11yProvisioner(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/application/settings", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		testBodyJSON(t, r, map[string]any{
			"o11y_provisioner_api_key": "provisioner-api-key",
			"o11y_provisioner_url":     "https://provisioner.example.com",
		})

		// GitLab does not return the API key.
		fmt.Fprint(w, `{"id":1, "o11y_provisioner_url": "https://provisioner.example.com"}`)
	})

	settings, _, err := client.Settings.UpdateSettings(&UpdateSettingsOptions{
		O11yProvisionerAPIKey: new("provisioner-api-key"),
		O11yProvisionerURL:    new("https://provisioner.example.com"),
	})

	require.NoError(t, err)
	assert.Equal(t, "https://provisioner.example.com", settings.O11yProvisionerURL)
}

func TestGetSettings_O11yProvisionerURL(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/application/settings", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `{"id":1, "o11y_provisioner_url": "https://provisioner.example.com"}`)
	})

	settings, _, err := client.Settings.GetSettings()

	require.NoError(t, err)
	assert.Equal(t, "https://provisioner.example.com", settings.O11yProvisionerURL)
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

func TestSettings_RateLimits(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	body := `{
		"id": 1,
		"ai_action_api_rate_limit": 160,
		"audit_events_api_limit": 10,
		"autocomplete_users_limit": 300,
		"autocomplete_users_unauthenticated_limit": 100,
		"group_audit_events_api_limit": 10,
		"project_audit_events_api_limit": 10,
		"virtual_registries_endpoints_api_limit": 1000,
		"job_play_limit_per_user_project": 300,
		"job_retry_limit_per_user_project": 300,
		"pipeline_cancel_limit_per_user_project": 300,
		"pipeline_retry_limit_per_user_project": 300,
		"throttle_authenticated_mcp_enabled": true,
		"throttle_authenticated_mcp_period_in_seconds": 60,
		"throttle_authenticated_mcp_requests_per_period": 3000,
		"ci_lint_limit_per_user": 400,
		"concurrent_pull_request_import_jobs_limit": 500,
		"concurrent_relation_batch_export_limit": 25,
		"concurrent_relation_export_limit": 8192,
		"git_push_pipeline_limit": 4,
		"group_secrets_limit": 20000,
		"import_jobs_concurrency_limit": 100,
		"max_github_response_size_limit": 8,
		"max_http_response_size_limit": 100,
		"pipeline_limit_per_user": 25,
		"project_secrets_limit": 20000,
		"raw_blob_request_limit_unauthenticated": 300,
		"runner_jobs_endpoints_api_limit": 600,
		"runner_jobs_patch_trace_api_limit": 300,
		"runner_jobs_request_api_limit": 600,
		"scan_execution_policies_action_limit": 10,
		"scan_execution_policies_schedule_limit": 5,
		"tags_create_limit": 5,
		"throttle_authenticated_dependency_proxy_enabled": true,
		"throttle_authenticated_dependency_proxy_period_in_seconds": 60,
		"throttle_authenticated_dependency_proxy_requests_per_period": 3000,
		"throttle_authenticated_git_http_enabled": true,
		"throttle_authenticated_git_http_period_in_seconds": 60,
		"throttle_authenticated_git_http_requests_per_period": 3600,
		"throttle_unauthenticated_git_http_enabled": true,
		"throttle_unauthenticated_git_http_period_in_seconds": 60,
		"throttle_unauthenticated_git_http_requests_per_period": 3600,
		"users_api_limit_followers": 100,
		"users_api_limit_following": 100,
		"users_api_limit_gpg_key": 120,
		"users_api_limit_gpg_keys": 120,
		"users_api_limit_ssh_key": 120,
		"users_api_limit_ssh_keys": 120,
		"users_api_limit_status": 240,
		"web_hook_event_resend_limit": 5,
		"web_hook_test_limit": 5
	}`

	mux.HandleFunc("/api/v4/application/settings", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
		case http.MethodPut:
			testBodyJSON(t, r, map[string]any{
				"concurrent_relation_export_limit":                    float64(8192),
				"job_play_limit_per_user_project":                     float64(300),
				"job_retry_limit_per_user_project":                    float64(300),
				"pipeline_retry_limit_per_user_project":               float64(300),
				"throttle_authenticated_git_http_enabled":             true,
				"throttle_authenticated_git_http_period_in_seconds":   float64(60),
				"throttle_authenticated_git_http_requests_per_period": float64(3600),
				"users_api_limit_following":                           float64(100),
				"web_hook_test_limit":                                 float64(5),
			})
		default:
			assert.Failf(t, "unexpected method", "got %s", r.Method)
		}
		fmt.Fprint(w, body)
	})

	want := &Settings{
		ID:                                                    1,
		AIActionAPIRateLimit:                                  160,
		AuditEventsAPILimit:                                   10,
		AutocompleteUsersLimit:                                300,
		AutocompleteUsersUnauthenticatedLimit:                 100,
		GroupAuditEventsAPILimit:                              10,
		ProjectAuditEventsAPILimit:                            10,
		VirtualRegistriesEndpointsAPILimit:                    1000,
		JobPlayLimitPerUserProject:                            300,
		JobRetryLimitPerUserProject:                           300,
		PipelineCancelLimitPerUserProject:                     300,
		PipelineRetryLimitPerUserProject:                      300,
		ThrottleAuthenticatedMCPEnabled:                       true,
		ThrottleAuthenticatedMCPPeriodInSeconds:               60,
		ThrottleAuthenticatedMCPRequestsPerPeriod:             3000,
		CILintLimitPerUser:                                    400,
		ConcurrentPullRequestImportJobsLimit:                  500,
		ConcurrentRelationBatchExportLimit:                    25,
		ConcurrentRelationExportLimit:                         8192,
		GitPushPipelineLimit:                                  4,
		GroupSecretsLimit:                                     20000,
		ImportJobsConcurrencyLimit:                            100,
		MaxGitHubResponseSizeLimit:                            8,
		MaxHTTPResponseSizeLimit:                              100,
		PipelineLimitPerUser:                                  25,
		ProjectSecretsLimit:                                   20000,
		RawBlobRequestLimitUnauthenticated:                    300,
		RunnerJobsEndpointsAPILimit:                           600,
		RunnerJobsPatchTraceAPILimit:                          300,
		RunnerJobsRequestAPILimit:                             600,
		ScanExecutionPoliciesActionLimit:                      10,
		ScanExecutionPoliciesScheduleLimit:                    5,
		TagsCreateLimit:                                       5,
		ThrottleAuthenticatedDependencyProxyEnabled:           true,
		ThrottleAuthenticatedDependencyProxyPeriodInSeconds:   60,
		ThrottleAuthenticatedDependencyProxyRequestsPerPeriod: 3000,
		ThrottleAuthenticatedGitHTTPEnabled:                   true,
		ThrottleAuthenticatedGitHTTPPeriodInSeconds:           60,
		ThrottleAuthenticatedGitHTTPRequestsPerPeriod:         3600,
		ThrottleUnauthenticatedGitHTTPEnabled:                 true,
		ThrottleUnauthenticatedGitHTTPPeriodInSeconds:         60,
		ThrottleUnauthenticatedGitHTTPRequestsPerPeriod:       3600,
		UsersAPILimitFollowers:                                100,
		UsersAPILimitFollowing:                                100,
		UsersAPILimitGPGKey:                                   120,
		UsersAPILimitGPGKeys:                                  120,
		UsersAPILimitSSHKey:                                   120,
		UsersAPILimitSSHKeys:                                  120,
		UsersAPILimitStatus:                                   240,
		WebHookEventResendLimit:                               5,
		WebHookTestLimit:                                      5,
	}

	settings, _, err := client.Settings.GetSettings()
	require.NoError(t, err)
	assert.Equal(t, want, settings)

	updated, _, err := client.Settings.UpdateSettings(&UpdateSettingsOptions{
		ConcurrentRelationExportLimit:                 new(int64(8192)),
		JobPlayLimitPerUserProject:                    new(int64(300)),
		JobRetryLimitPerUserProject:                   new(int64(300)),
		PipelineRetryLimitPerUserProject:              new(int64(300)),
		ThrottleAuthenticatedGitHTTPEnabled:           new(true),
		ThrottleAuthenticatedGitHTTPPeriodInSeconds:   new(int64(60)),
		ThrottleAuthenticatedGitHTTPRequestsPerPeriod: new(int64(3600)),
		UsersAPILimitFollowing:                        new(int64(100)),
		WebHookTestLimit:                              new(int64(5)),
	})
	require.NoError(t, err)
	assert.Equal(t, want, updated)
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
