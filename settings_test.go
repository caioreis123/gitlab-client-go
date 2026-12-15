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

func TestGetSettings_MemberNoteAndRepositoryRateLimits(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN an instance that returns the member, note, project members API and repository rate limits
	mux.HandleFunc("/api/v4/application/settings", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `{
			"id": 1,
			"members_delete_limit": 60,
			"notes_create_limit_allowlist_raw": "root\nfoo.bar",
			"notes_update_limit": 300,
			"project_members_api_limit": 250,
			"project_repositories_archive_limit": 200,
			"project_repositories_archive_unauthenticated_limit": 100,
			"project_repositories_blame_limit": 400,
			"project_repositories_blame_unauthenticated_limit": 401,
			"project_repositories_compare_limit": 5000,
			"project_repositories_compare_unauthenticated_limit": 5001
		}`)
	})

	// WHEN the settings are read
	settings, _, err := client.Settings.GetSettings()

	// THEN every limit is decoded into its own field
	require.NoError(t, err)
	assert.Equal(t, int64(60), settings.MembersDeleteLimit)
	assert.Equal(t, "root\nfoo.bar", settings.NotesCreateLimitAllowlistRaw)
	assert.Equal(t, int64(300), settings.NotesUpdateLimit)
	assert.Equal(t, int64(250), settings.ProjectMembersAPILimit)
	assert.Equal(t, int64(200), settings.ProjectRepositoriesArchiveLimit)
	assert.Equal(t, int64(100), settings.ProjectRepositoriesArchiveUnauthenticatedLimit)
	assert.Equal(t, int64(400), settings.ProjectRepositoriesBlameLimit)
	assert.Equal(t, int64(401), settings.ProjectRepositoriesBlameUnauthenticatedLimit)
	assert.Equal(t, int64(5000), settings.ProjectRepositoriesCompareLimit)
	assert.Equal(t, int64(5001), settings.ProjectRepositoriesCompareUnauthenticatedLimit)
}

func TestUpdateSettings_MemberNoteAndRepositoryRateLimits(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN an instance that accepts the member, note, project members API and repository rate limits
	mux.HandleFunc("/api/v4/application/settings", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		testBodyJSON(t, r, map[string]any{
			"members_delete_limit":                               float64(30),
			"notes_create_limit_allowlist_raw":                   "root,foo.bar",
			"notes_update_limit":                                 float64(150),
			"project_members_api_limit":                          float64(120),
			"project_repositories_archive_limit":                 float64(20),
			"project_repositories_archive_unauthenticated_limit": float64(10),
			"project_repositories_blame_limit":                   float64(40),
			"project_repositories_blame_unauthenticated_limit":   float64(41),
			"project_repositories_compare_limit":                 float64(500),
			"project_repositories_compare_unauthenticated_limit": float64(501),
		})
		fmt.Fprint(w, `{
			"id": 1,
			"members_delete_limit": 30,
			"notes_create_limit_allowlist_raw": "root,foo.bar",
			"notes_update_limit": 150,
			"project_members_api_limit": 120,
			"project_repositories_archive_limit": 20,
			"project_repositories_archive_unauthenticated_limit": 10,
			"project_repositories_blame_limit": 40,
			"project_repositories_blame_unauthenticated_limit": 41,
			"project_repositories_compare_limit": 500,
			"project_repositories_compare_unauthenticated_limit": 501
		}`)
	})

	// WHEN every limit is updated
	settings, _, err := client.Settings.UpdateSettings(&UpdateSettingsOptions{
		MembersDeleteLimit:                             new(int64(30)),
		NotesCreateLimitAllowlistRaw:                   new("root,foo.bar"),
		NotesUpdateLimit:                               new(int64(150)),
		ProjectMembersAPILimit:                         new(int64(120)),
		ProjectRepositoriesArchiveLimit:                new(int64(20)),
		ProjectRepositoriesArchiveUnauthenticatedLimit: new(int64(10)),
		ProjectRepositoriesBlameLimit:                  new(int64(40)),
		ProjectRepositoriesBlameUnauthenticatedLimit:   new(int64(41)),
		ProjectRepositoriesCompareLimit:                new(int64(500)),
		ProjectRepositoriesCompareUnauthenticatedLimit: new(int64(501)),
	})

	// THEN the request sends every limit and the response is decoded
	require.NoError(t, err)
	assert.Equal(t, int64(30), settings.MembersDeleteLimit)
	assert.Equal(t, "root,foo.bar", settings.NotesCreateLimitAllowlistRaw)
	assert.Equal(t, int64(150), settings.NotesUpdateLimit)
	assert.Equal(t, int64(120), settings.ProjectMembersAPILimit)
	assert.Equal(t, int64(20), settings.ProjectRepositoriesArchiveLimit)
	assert.Equal(t, int64(10), settings.ProjectRepositoriesArchiveUnauthenticatedLimit)
	assert.Equal(t, int64(40), settings.ProjectRepositoriesBlameLimit)
	assert.Equal(t, int64(41), settings.ProjectRepositoriesBlameUnauthenticatedLimit)
	assert.Equal(t, int64(500), settings.ProjectRepositoriesCompareLimit)
	assert.Equal(t, int64(501), settings.ProjectRepositoriesCompareUnauthenticatedLimit)
}

func TestUpdateSettings_MemberNoteAndRepositoryRateLimitsDisabled(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN an instance that accepts zero to disable a rate limit
	mux.HandleFunc("/api/v4/application/settings", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		testBodyJSON(t, r, map[string]any{
			"members_delete_limit":                               float64(0),
			"notes_create_limit_allowlist_raw":                   "",
			"notes_update_limit":                                 float64(0),
			"project_members_api_limit":                          float64(0),
			"project_repositories_archive_limit":                 float64(0),
			"project_repositories_archive_unauthenticated_limit": float64(0),
			"project_repositories_blame_limit":                   float64(0),
			"project_repositories_blame_unauthenticated_limit":   float64(0),
			"project_repositories_compare_limit":                 float64(0),
			"project_repositories_compare_unauthenticated_limit": float64(0),
		})
		fmt.Fprint(w, `{"id": 1}`)
	})

	// WHEN every limit is set to zero and the allowlist is cleared
	_, _, err := client.Settings.UpdateSettings(&UpdateSettingsOptions{
		MembersDeleteLimit:                             new(int64(0)),
		NotesCreateLimitAllowlistRaw:                   new(""),
		NotesUpdateLimit:                               new(int64(0)),
		ProjectMembersAPILimit:                         new(int64(0)),
		ProjectRepositoriesArchiveLimit:                new(int64(0)),
		ProjectRepositoriesArchiveUnauthenticatedLimit: new(int64(0)),
		ProjectRepositoriesBlameLimit:                  new(int64(0)),
		ProjectRepositoriesBlameUnauthenticatedLimit:   new(int64(0)),
		ProjectRepositoriesCompareLimit:                new(int64(0)),
		ProjectRepositoriesCompareUnauthenticatedLimit: new(int64(0)),
	})

	// THEN the zero values and the empty allowlist are sent, not omitted
	require.NoError(t, err)
}

func TestGetSettings_ResourceRateLimits(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN an instance that returns the per-resource rate limits
	mux.HandleFunc("/api/v4/application/settings", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `{
			"id": 1,
			"create_organization_api_limit": 2,
			"discussions_resolve_limit": 3,
			"draft_notes_create_limit": 4,
			"git_push_per_project_limit": 5,
			"github_gists_import_limit": 6,
			"gitlab_shell_operation_per_actor_limit": 7,
			"glql_db_seconds_per_ip_limit": 8,
			"glql_db_seconds_per_query_limit": 9,
			"glql_db_seconds_per_user_limit": 10,
			"glql_duo_db_seconds_per_user_limit": 11,
			"group_api_limit": 12,
			"group_archive_unarchive_api_limit": 13,
			"group_create_limit": 14,
			"group_hooks_create_limit": 15,
			"group_invited_groups_api_limit": 16,
			"group_projects_api_limit": 17,
			"group_relations_export_download_limit": 18,
			"group_relations_export_limit": 19,
			"group_shared_groups_api_limit": 20,
			"groups_api_limit": 21,
			"issuable_csv_import_limit": 22,
			"job_cancel_limit_per_user_project": 23,
			"job_erase_limit_per_user_project": 24,
			"label_delete_limit": 25,
			"markdown_upload_limit_megabytes_per_day": 26,
			"merge_request_diff_resources_request_limit": 27,
			"merge_request_diffs_page_request_limit": 28,
			"merge_requests_create_limit": 29,
			"merge_requests_rebase_limit": 30,
			"milestone_destroy_limit": 31,
			"pages_deployments_api_limit": 32,
			"pages_domain_create_limit": 33,
			"pages_domain_verify_limit": 34,
			"pipeline_delete_limit_per_user_project": 35,
			"pipeline_schedule_management_limit_per_user": 36,
			"pipeline_trigger_management_limit_per_user": 37,
			"project_api_limit": 38,
			"project_create_limit": 39,
			"project_hooks_create_limit": 40,
			"project_invited_groups_api_limit": 41,
			"project_relations_export_download_limit": 42,
			"project_relations_export_limit": 43,
			"project_repositories_blobs_batch_limit": 44,
			"project_repository_commits_api_limit": 45,
			"projects_api_limit": 46,
			"protected_branch_write_limit": 47,
			"release_evidence_collections_limit_per_user": 48,
			"release_writes_limit_per_project": 49,
			"release_writes_limit_per_user": 50,
			"runner_job_list_completed_statuses_limit_per_user": 51,
			"runner_job_list_project_filtered_limit_per_user": 52,
			"runner_manager_creation_limit": 53,
			"runner_manager_list_limit_per_user": 54,
			"system_hooks_create_limit": 55,
			"todos_list_api_limit": 56,
			"user_contributed_projects_api_limit": 57,
			"user_projects_api_limit": 58,
			"user_starred_projects_api_limit": 59,
			"wiki_read_request_limit_unauthenticated": 60,
			"work_item_hierarchy_add_children_limit": 61,
			"work_item_move_limit": 62,
			"work_item_update_limit": 63
		}`)
	})

	// WHEN the settings are read
	settings, _, err := client.Settings.GetSettings()

	// THEN every limit is decoded into its own field
	require.NoError(t, err)
	assert.Equal(t, &Settings{
		ID:                                         1,
		CreateOrganizationAPILimit:                 2,
		DiscussionsResolveLimit:                    3,
		DraftNotesCreateLimit:                      4,
		GitPushPerProjectLimit:                     5,
		GitHubGistsImportLimit:                     6,
		GitLabShellOperationPerActorLimit:          7,
		GLQLDBSecondsPerIPLimit:                    8,
		GLQLDBSecondsPerQueryLimit:                 9,
		GLQLDBSecondsPerUserLimit:                  10,
		GLQLDuoDBSecondsPerUserLimit:               11,
		GroupAPILimit:                              12,
		GroupArchiveUnarchiveAPILimit:              13,
		GroupCreateLimit:                           14,
		GroupHooksCreateLimit:                      15,
		GroupInvitedGroupsAPILimit:                 16,
		GroupProjectsAPILimit:                      17,
		GroupRelationsExportDownloadLimit:          18,
		GroupRelationsExportLimit:                  19,
		GroupSharedGroupsAPILimit:                  20,
		GroupsAPILimit:                             21,
		IssuableCSVImportLimit:                     22,
		JobCancelLimitPerUserProject:               23,
		JobEraseLimitPerUserProject:                24,
		LabelDeleteLimit:                           25,
		MarkdownUploadLimitMegabytesPerDay:         26,
		MergeRequestDiffResourcesRequestLimit:      27,
		MergeRequestDiffsPageRequestLimit:          28,
		MergeRequestsCreateLimit:                   29,
		MergeRequestsRebaseLimit:                   30,
		MilestoneDestroyLimit:                      31,
		PagesDeploymentsAPILimit:                   32,
		PagesDomainCreateLimit:                     33,
		PagesDomainVerifyLimit:                     34,
		PipelineDeleteLimitPerUserProject:          35,
		PipelineScheduleManagementLimitPerUser:     36,
		PipelineTriggerManagementLimitPerUser:      37,
		ProjectAPILimit:                            38,
		ProjectCreateLimit:                         39,
		ProjectHooksCreateLimit:                    40,
		ProjectInvitedGroupsAPILimit:               41,
		ProjectRelationsExportDownloadLimit:        42,
		ProjectRelationsExportLimit:                43,
		ProjectRepositoriesBlobsBatchLimit:         44,
		ProjectRepositoryCommitsAPILimit:           45,
		ProjectsAPILimit:                           46,
		ProtectedBranchWriteLimit:                  47,
		ReleaseEvidenceCollectionsLimitPerUser:     48,
		ReleaseWritesLimitPerProject:               49,
		ReleaseWritesLimitPerUser:                  50,
		RunnerJobListCompletedStatusesLimitPerUser: 51,
		RunnerJobListProjectFilteredLimitPerUser:   52,
		RunnerManagerCreationLimit:                 53,
		RunnerManagerListLimitPerUser:              54,
		SystemHooksCreateLimit:                     55,
		TodosListAPILimit:                          56,
		UserContributedProjectsAPILimit:            57,
		UserProjectsAPILimit:                       58,
		UserStarredProjectsAPILimit:                59,
		WikiReadRequestLimitUnauthenticated:        60,
		WorkItemHierarchyAddChildrenLimit:          61,
		WorkItemMoveLimit:                          62,
		WorkItemUpdateLimit:                        63,
	}, settings)
}

func TestUpdateSettings_ResourceRateLimits(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN an instance that accepts the per-resource rate limits
	mux.HandleFunc("/api/v4/application/settings", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		testBodyJSON(t, r, map[string]any{
			"create_organization_api_limit":                     float64(102),
			"discussions_resolve_limit":                         float64(103),
			"draft_notes_create_limit":                          float64(104),
			"git_push_per_project_limit":                        float64(105),
			"github_gists_import_limit":                         float64(106),
			"gitlab_shell_operation_per_actor_limit":            float64(107),
			"glql_db_seconds_per_ip_limit":                      float64(108),
			"glql_db_seconds_per_query_limit":                   float64(109),
			"glql_db_seconds_per_user_limit":                    float64(110),
			"glql_duo_db_seconds_per_user_limit":                float64(111),
			"group_api_limit":                                   float64(112),
			"group_archive_unarchive_api_limit":                 float64(113),
			"group_create_limit":                                float64(114),
			"group_hooks_create_limit":                          float64(115),
			"group_invited_groups_api_limit":                    float64(116),
			"group_projects_api_limit":                          float64(117),
			"group_relations_export_download_limit":             float64(118),
			"group_relations_export_limit":                      float64(119),
			"group_shared_groups_api_limit":                     float64(120),
			"groups_api_limit":                                  float64(121),
			"issuable_csv_import_limit":                         float64(122),
			"job_cancel_limit_per_user_project":                 float64(123),
			"job_erase_limit_per_user_project":                  float64(124),
			"label_delete_limit":                                float64(125),
			"markdown_upload_limit_megabytes_per_day":           float64(126),
			"merge_request_diff_resources_request_limit":        float64(127),
			"merge_request_diffs_page_request_limit":            float64(128),
			"merge_requests_create_limit":                       float64(129),
			"merge_requests_rebase_limit":                       float64(130),
			"milestone_destroy_limit":                           float64(131),
			"pages_deployments_api_limit":                       float64(132),
			"pages_domain_create_limit":                         float64(133),
			"pages_domain_verify_limit":                         float64(134),
			"pipeline_delete_limit_per_user_project":            float64(135),
			"pipeline_schedule_management_limit_per_user":       float64(136),
			"pipeline_trigger_management_limit_per_user":        float64(137),
			"project_api_limit":                                 float64(138),
			"project_create_limit":                              float64(139),
			"project_hooks_create_limit":                        float64(140),
			"project_invited_groups_api_limit":                  float64(141),
			"project_relations_export_download_limit":           float64(142),
			"project_relations_export_limit":                    float64(143),
			"project_repositories_blobs_batch_limit":            float64(144),
			"project_repository_commits_api_limit":              float64(145),
			"projects_api_limit":                                float64(146),
			"protected_branch_write_limit":                      float64(147),
			"release_evidence_collections_limit_per_user":       float64(148),
			"release_writes_limit_per_project":                  float64(149),
			"release_writes_limit_per_user":                     float64(150),
			"runner_job_list_completed_statuses_limit_per_user": float64(151),
			"runner_job_list_project_filtered_limit_per_user":   float64(152),
			"runner_manager_creation_limit":                     float64(153),
			"runner_manager_list_limit_per_user":                float64(154),
			"system_hooks_create_limit":                         float64(155),
			"todos_list_api_limit":                              float64(156),
			"user_contributed_projects_api_limit":               float64(157),
			"user_projects_api_limit":                           float64(158),
			"user_starred_projects_api_limit":                   float64(159),
			"wiki_read_request_limit_unauthenticated":           float64(160),
			"work_item_hierarchy_add_children_limit":            float64(161),
			"work_item_move_limit":                              float64(162),
			"work_item_update_limit":                            float64(163),
		})
		fmt.Fprint(w, `{
			"id": 1,
			"create_organization_api_limit": 102,
			"discussions_resolve_limit": 103,
			"draft_notes_create_limit": 104,
			"git_push_per_project_limit": 105,
			"github_gists_import_limit": 106,
			"gitlab_shell_operation_per_actor_limit": 107,
			"glql_db_seconds_per_ip_limit": 108,
			"glql_db_seconds_per_query_limit": 109,
			"glql_db_seconds_per_user_limit": 110,
			"glql_duo_db_seconds_per_user_limit": 111,
			"group_api_limit": 112,
			"group_archive_unarchive_api_limit": 113,
			"group_create_limit": 114,
			"group_hooks_create_limit": 115,
			"group_invited_groups_api_limit": 116,
			"group_projects_api_limit": 117,
			"group_relations_export_download_limit": 118,
			"group_relations_export_limit": 119,
			"group_shared_groups_api_limit": 120,
			"groups_api_limit": 121,
			"issuable_csv_import_limit": 122,
			"job_cancel_limit_per_user_project": 123,
			"job_erase_limit_per_user_project": 124,
			"label_delete_limit": 125,
			"markdown_upload_limit_megabytes_per_day": 126,
			"merge_request_diff_resources_request_limit": 127,
			"merge_request_diffs_page_request_limit": 128,
			"merge_requests_create_limit": 129,
			"merge_requests_rebase_limit": 130,
			"milestone_destroy_limit": 131,
			"pages_deployments_api_limit": 132,
			"pages_domain_create_limit": 133,
			"pages_domain_verify_limit": 134,
			"pipeline_delete_limit_per_user_project": 135,
			"pipeline_schedule_management_limit_per_user": 136,
			"pipeline_trigger_management_limit_per_user": 137,
			"project_api_limit": 138,
			"project_create_limit": 139,
			"project_hooks_create_limit": 140,
			"project_invited_groups_api_limit": 141,
			"project_relations_export_download_limit": 142,
			"project_relations_export_limit": 143,
			"project_repositories_blobs_batch_limit": 144,
			"project_repository_commits_api_limit": 145,
			"projects_api_limit": 146,
			"protected_branch_write_limit": 147,
			"release_evidence_collections_limit_per_user": 148,
			"release_writes_limit_per_project": 149,
			"release_writes_limit_per_user": 150,
			"runner_job_list_completed_statuses_limit_per_user": 151,
			"runner_job_list_project_filtered_limit_per_user": 152,
			"runner_manager_creation_limit": 153,
			"runner_manager_list_limit_per_user": 154,
			"system_hooks_create_limit": 155,
			"todos_list_api_limit": 156,
			"user_contributed_projects_api_limit": 157,
			"user_projects_api_limit": 158,
			"user_starred_projects_api_limit": 159,
			"wiki_read_request_limit_unauthenticated": 160,
			"work_item_hierarchy_add_children_limit": 161,
			"work_item_move_limit": 162,
			"work_item_update_limit": 163
		}`)
	})

	// WHEN every limit is updated
	settings, _, err := client.Settings.UpdateSettings(&UpdateSettingsOptions{
		CreateOrganizationAPILimit:                 new(int64(102)),
		DiscussionsResolveLimit:                    new(int64(103)),
		DraftNotesCreateLimit:                      new(int64(104)),
		GitPushPerProjectLimit:                     new(int64(105)),
		GitHubGistsImportLimit:                     new(int64(106)),
		GitLabShellOperationPerActorLimit:          new(int64(107)),
		GLQLDBSecondsPerIPLimit:                    new(int64(108)),
		GLQLDBSecondsPerQueryLimit:                 new(int64(109)),
		GLQLDBSecondsPerUserLimit:                  new(int64(110)),
		GLQLDuoDBSecondsPerUserLimit:               new(int64(111)),
		GroupAPILimit:                              new(int64(112)),
		GroupArchiveUnarchiveAPILimit:              new(int64(113)),
		GroupCreateLimit:                           new(int64(114)),
		GroupHooksCreateLimit:                      new(int64(115)),
		GroupInvitedGroupsAPILimit:                 new(int64(116)),
		GroupProjectsAPILimit:                      new(int64(117)),
		GroupRelationsExportDownloadLimit:          new(int64(118)),
		GroupRelationsExportLimit:                  new(int64(119)),
		GroupSharedGroupsAPILimit:                  new(int64(120)),
		GroupsAPILimit:                             new(int64(121)),
		IssuableCSVImportLimit:                     new(int64(122)),
		JobCancelLimitPerUserProject:               new(int64(123)),
		JobEraseLimitPerUserProject:                new(int64(124)),
		LabelDeleteLimit:                           new(int64(125)),
		MarkdownUploadLimitMegabytesPerDay:         new(int64(126)),
		MergeRequestDiffResourcesRequestLimit:      new(int64(127)),
		MergeRequestDiffsPageRequestLimit:          new(int64(128)),
		MergeRequestsCreateLimit:                   new(int64(129)),
		MergeRequestsRebaseLimit:                   new(int64(130)),
		MilestoneDestroyLimit:                      new(int64(131)),
		PagesDeploymentsAPILimit:                   new(int64(132)),
		PagesDomainCreateLimit:                     new(int64(133)),
		PagesDomainVerifyLimit:                     new(int64(134)),
		PipelineDeleteLimitPerUserProject:          new(int64(135)),
		PipelineScheduleManagementLimitPerUser:     new(int64(136)),
		PipelineTriggerManagementLimitPerUser:      new(int64(137)),
		ProjectAPILimit:                            new(int64(138)),
		ProjectCreateLimit:                         new(int64(139)),
		ProjectHooksCreateLimit:                    new(int64(140)),
		ProjectInvitedGroupsAPILimit:               new(int64(141)),
		ProjectRelationsExportDownloadLimit:        new(int64(142)),
		ProjectRelationsExportLimit:                new(int64(143)),
		ProjectRepositoriesBlobsBatchLimit:         new(int64(144)),
		ProjectRepositoryCommitsAPILimit:           new(int64(145)),
		ProjectsAPILimit:                           new(int64(146)),
		ProtectedBranchWriteLimit:                  new(int64(147)),
		ReleaseEvidenceCollectionsLimitPerUser:     new(int64(148)),
		ReleaseWritesLimitPerProject:               new(int64(149)),
		ReleaseWritesLimitPerUser:                  new(int64(150)),
		RunnerJobListCompletedStatusesLimitPerUser: new(int64(151)),
		RunnerJobListProjectFilteredLimitPerUser:   new(int64(152)),
		RunnerManagerCreationLimit:                 new(int64(153)),
		RunnerManagerListLimitPerUser:              new(int64(154)),
		SystemHooksCreateLimit:                     new(int64(155)),
		TodosListAPILimit:                          new(int64(156)),
		UserContributedProjectsAPILimit:            new(int64(157)),
		UserProjectsAPILimit:                       new(int64(158)),
		UserStarredProjectsAPILimit:                new(int64(159)),
		WikiReadRequestLimitUnauthenticated:        new(int64(160)),
		WorkItemHierarchyAddChildrenLimit:          new(int64(161)),
		WorkItemMoveLimit:                          new(int64(162)),
		WorkItemUpdateLimit:                        new(int64(163)),
	})

	// THEN the request sends every limit and the response is decoded
	require.NoError(t, err)
	assert.Equal(t, &Settings{
		ID:                                         1,
		CreateOrganizationAPILimit:                 102,
		DiscussionsResolveLimit:                    103,
		DraftNotesCreateLimit:                      104,
		GitPushPerProjectLimit:                     105,
		GitHubGistsImportLimit:                     106,
		GitLabShellOperationPerActorLimit:          107,
		GLQLDBSecondsPerIPLimit:                    108,
		GLQLDBSecondsPerQueryLimit:                 109,
		GLQLDBSecondsPerUserLimit:                  110,
		GLQLDuoDBSecondsPerUserLimit:               111,
		GroupAPILimit:                              112,
		GroupArchiveUnarchiveAPILimit:              113,
		GroupCreateLimit:                           114,
		GroupHooksCreateLimit:                      115,
		GroupInvitedGroupsAPILimit:                 116,
		GroupProjectsAPILimit:                      117,
		GroupRelationsExportDownloadLimit:          118,
		GroupRelationsExportLimit:                  119,
		GroupSharedGroupsAPILimit:                  120,
		GroupsAPILimit:                             121,
		IssuableCSVImportLimit:                     122,
		JobCancelLimitPerUserProject:               123,
		JobEraseLimitPerUserProject:                124,
		LabelDeleteLimit:                           125,
		MarkdownUploadLimitMegabytesPerDay:         126,
		MergeRequestDiffResourcesRequestLimit:      127,
		MergeRequestDiffsPageRequestLimit:          128,
		MergeRequestsCreateLimit:                   129,
		MergeRequestsRebaseLimit:                   130,
		MilestoneDestroyLimit:                      131,
		PagesDeploymentsAPILimit:                   132,
		PagesDomainCreateLimit:                     133,
		PagesDomainVerifyLimit:                     134,
		PipelineDeleteLimitPerUserProject:          135,
		PipelineScheduleManagementLimitPerUser:     136,
		PipelineTriggerManagementLimitPerUser:      137,
		ProjectAPILimit:                            138,
		ProjectCreateLimit:                         139,
		ProjectHooksCreateLimit:                    140,
		ProjectInvitedGroupsAPILimit:               141,
		ProjectRelationsExportDownloadLimit:        142,
		ProjectRelationsExportLimit:                143,
		ProjectRepositoriesBlobsBatchLimit:         144,
		ProjectRepositoryCommitsAPILimit:           145,
		ProjectsAPILimit:                           146,
		ProtectedBranchWriteLimit:                  147,
		ReleaseEvidenceCollectionsLimitPerUser:     148,
		ReleaseWritesLimitPerProject:               149,
		ReleaseWritesLimitPerUser:                  150,
		RunnerJobListCompletedStatusesLimitPerUser: 151,
		RunnerJobListProjectFilteredLimitPerUser:   152,
		RunnerManagerCreationLimit:                 153,
		RunnerManagerListLimitPerUser:              154,
		SystemHooksCreateLimit:                     155,
		TodosListAPILimit:                          156,
		UserContributedProjectsAPILimit:            157,
		UserProjectsAPILimit:                       158,
		UserStarredProjectsAPILimit:                159,
		WikiReadRequestLimitUnauthenticated:        160,
		WorkItemHierarchyAddChildrenLimit:          161,
		WorkItemMoveLimit:                          162,
		WorkItemUpdateLimit:                        163,
	}, settings)
}

func TestUpdateSettings_ResourceRateLimitsDisabled(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN an instance that accepts zero to disable a rate limit
	mux.HandleFunc("/api/v4/application/settings", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		testBodyJSON(t, r, map[string]any{
			"create_organization_api_limit":                     float64(0),
			"discussions_resolve_limit":                         float64(0),
			"draft_notes_create_limit":                          float64(0),
			"git_push_per_project_limit":                        float64(0),
			"github_gists_import_limit":                         float64(0),
			"gitlab_shell_operation_per_actor_limit":            float64(0),
			"glql_db_seconds_per_ip_limit":                      float64(0),
			"glql_db_seconds_per_query_limit":                   float64(0),
			"glql_db_seconds_per_user_limit":                    float64(0),
			"glql_duo_db_seconds_per_user_limit":                float64(0),
			"group_api_limit":                                   float64(0),
			"group_archive_unarchive_api_limit":                 float64(0),
			"group_create_limit":                                float64(0),
			"group_hooks_create_limit":                          float64(0),
			"group_invited_groups_api_limit":                    float64(0),
			"group_projects_api_limit":                          float64(0),
			"group_relations_export_download_limit":             float64(0),
			"group_relations_export_limit":                      float64(0),
			"group_shared_groups_api_limit":                     float64(0),
			"groups_api_limit":                                  float64(0),
			"issuable_csv_import_limit":                         float64(0),
			"job_cancel_limit_per_user_project":                 float64(0),
			"job_erase_limit_per_user_project":                  float64(0),
			"label_delete_limit":                                float64(0),
			"markdown_upload_limit_megabytes_per_day":           float64(0),
			"merge_request_diff_resources_request_limit":        float64(0),
			"merge_request_diffs_page_request_limit":            float64(0),
			"merge_requests_create_limit":                       float64(0),
			"merge_requests_rebase_limit":                       float64(0),
			"milestone_destroy_limit":                           float64(0),
			"pages_deployments_api_limit":                       float64(0),
			"pages_domain_create_limit":                         float64(0),
			"pages_domain_verify_limit":                         float64(0),
			"pipeline_delete_limit_per_user_project":            float64(0),
			"pipeline_schedule_management_limit_per_user":       float64(0),
			"pipeline_trigger_management_limit_per_user":        float64(0),
			"project_api_limit":                                 float64(0),
			"project_create_limit":                              float64(0),
			"project_hooks_create_limit":                        float64(0),
			"project_invited_groups_api_limit":                  float64(0),
			"project_relations_export_download_limit":           float64(0),
			"project_relations_export_limit":                    float64(0),
			"project_repositories_blobs_batch_limit":            float64(0),
			"project_repository_commits_api_limit":              float64(0),
			"projects_api_limit":                                float64(0),
			"protected_branch_write_limit":                      float64(0),
			"release_evidence_collections_limit_per_user":       float64(0),
			"release_writes_limit_per_project":                  float64(0),
			"release_writes_limit_per_user":                     float64(0),
			"runner_job_list_completed_statuses_limit_per_user": float64(0),
			"runner_job_list_project_filtered_limit_per_user":   float64(0),
			"runner_manager_creation_limit":                     float64(0),
			"runner_manager_list_limit_per_user":                float64(0),
			"system_hooks_create_limit":                         float64(0),
			"todos_list_api_limit":                              float64(0),
			"user_contributed_projects_api_limit":               float64(0),
			"user_projects_api_limit":                           float64(0),
			"user_starred_projects_api_limit":                   float64(0),
			"wiki_read_request_limit_unauthenticated":           float64(0),
			"work_item_hierarchy_add_children_limit":            float64(0),
			"work_item_move_limit":                              float64(0),
			"work_item_update_limit":                            float64(0),
		})
		fmt.Fprint(w, `{"id": 1}`)
	})

	// WHEN every limit is set to zero
	_, _, err := client.Settings.UpdateSettings(&UpdateSettingsOptions{
		CreateOrganizationAPILimit:                 new(int64(0)),
		DiscussionsResolveLimit:                    new(int64(0)),
		DraftNotesCreateLimit:                      new(int64(0)),
		GitPushPerProjectLimit:                     new(int64(0)),
		GitHubGistsImportLimit:                     new(int64(0)),
		GitLabShellOperationPerActorLimit:          new(int64(0)),
		GLQLDBSecondsPerIPLimit:                    new(int64(0)),
		GLQLDBSecondsPerQueryLimit:                 new(int64(0)),
		GLQLDBSecondsPerUserLimit:                  new(int64(0)),
		GLQLDuoDBSecondsPerUserLimit:               new(int64(0)),
		GroupAPILimit:                              new(int64(0)),
		GroupArchiveUnarchiveAPILimit:              new(int64(0)),
		GroupCreateLimit:                           new(int64(0)),
		GroupHooksCreateLimit:                      new(int64(0)),
		GroupInvitedGroupsAPILimit:                 new(int64(0)),
		GroupProjectsAPILimit:                      new(int64(0)),
		GroupRelationsExportDownloadLimit:          new(int64(0)),
		GroupRelationsExportLimit:                  new(int64(0)),
		GroupSharedGroupsAPILimit:                  new(int64(0)),
		GroupsAPILimit:                             new(int64(0)),
		IssuableCSVImportLimit:                     new(int64(0)),
		JobCancelLimitPerUserProject:               new(int64(0)),
		JobEraseLimitPerUserProject:                new(int64(0)),
		LabelDeleteLimit:                           new(int64(0)),
		MarkdownUploadLimitMegabytesPerDay:         new(int64(0)),
		MergeRequestDiffResourcesRequestLimit:      new(int64(0)),
		MergeRequestDiffsPageRequestLimit:          new(int64(0)),
		MergeRequestsCreateLimit:                   new(int64(0)),
		MergeRequestsRebaseLimit:                   new(int64(0)),
		MilestoneDestroyLimit:                      new(int64(0)),
		PagesDeploymentsAPILimit:                   new(int64(0)),
		PagesDomainCreateLimit:                     new(int64(0)),
		PagesDomainVerifyLimit:                     new(int64(0)),
		PipelineDeleteLimitPerUserProject:          new(int64(0)),
		PipelineScheduleManagementLimitPerUser:     new(int64(0)),
		PipelineTriggerManagementLimitPerUser:      new(int64(0)),
		ProjectAPILimit:                            new(int64(0)),
		ProjectCreateLimit:                         new(int64(0)),
		ProjectHooksCreateLimit:                    new(int64(0)),
		ProjectInvitedGroupsAPILimit:               new(int64(0)),
		ProjectRelationsExportDownloadLimit:        new(int64(0)),
		ProjectRelationsExportLimit:                new(int64(0)),
		ProjectRepositoriesBlobsBatchLimit:         new(int64(0)),
		ProjectRepositoryCommitsAPILimit:           new(int64(0)),
		ProjectsAPILimit:                           new(int64(0)),
		ProtectedBranchWriteLimit:                  new(int64(0)),
		ReleaseEvidenceCollectionsLimitPerUser:     new(int64(0)),
		ReleaseWritesLimitPerProject:               new(int64(0)),
		ReleaseWritesLimitPerUser:                  new(int64(0)),
		RunnerJobListCompletedStatusesLimitPerUser: new(int64(0)),
		RunnerJobListProjectFilteredLimitPerUser:   new(int64(0)),
		RunnerManagerCreationLimit:                 new(int64(0)),
		RunnerManagerListLimitPerUser:              new(int64(0)),
		SystemHooksCreateLimit:                     new(int64(0)),
		TodosListAPILimit:                          new(int64(0)),
		UserContributedProjectsAPILimit:            new(int64(0)),
		UserProjectsAPILimit:                       new(int64(0)),
		UserStarredProjectsAPILimit:                new(int64(0)),
		WikiReadRequestLimitUnauthenticated:        new(int64(0)),
		WorkItemHierarchyAddChildrenLimit:          new(int64(0)),
		WorkItemMoveLimit:                          new(int64(0)),
		WorkItemUpdateLimit:                        new(int64(0)),
	})

	// THEN the zero values are sent, not omitted
	require.NoError(t, err)
}
