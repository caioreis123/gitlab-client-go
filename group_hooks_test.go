//
// Copyright 2021, Eric Stevens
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
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestListGroupHooks(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups/1/hooks", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `
[
	{
		"id": 1,
		"url": "http://example.com/hook",
		"group_id": 3,
		"push_events": true,
		"push_events_branch_filter": "main",
		"issues_events": true,
		"confidential_issues_events": true,
		"merge_requests_events": true,
		"tag_push_events": true,
		"note_events": true,
		"job_events": true,
		"pipeline_events": true,
		"wiki_page_events": true,
		"deployment_events": true,
		"releases_events": true,
		"subgroup_events": true,
		"emoji_events": true,
		"member_events": true,
		"enable_ssl_verification": true,
		"alert_status": "executable",
		"created_at": "2012-10-12T17:04:47Z",
		"resource_access_token_events": true,
		"project_events": true,
		"milestone_events": true,
		"vulnerability_events": true,
		"custom_headers": [
			{"key": "Authorization"},
			{"key": "OtherHeader"}
		]
	}
]`)
	})

	groupHooks, resp, err := client.Groups.ListGroupHooks(1, nil)
	require.NoError(t, err)
	require.NotNil(t, resp)

	datePointer := time.Date(2012, time.October, 12, 17, 4, 47, 0, time.UTC)
	want := []*GroupHook{{
		ID:                        1,
		URL:                       "http://example.com/hook",
		GroupID:                   3,
		PushEvents:                true,
		PushEventsBranchFilter:    "main",
		IssuesEvents:              true,
		ConfidentialIssuesEvents:  true,
		MergeRequestsEvents:       true,
		TagPushEvents:             true,
		NoteEvents:                true,
		JobEvents:                 true,
		PipelineEvents:            true,
		WikiPageEvents:            true,
		DeploymentEvents:          true,
		ReleasesEvents:            true,
		SubGroupEvents:            true,
		EmojiEvents:               true,
		MemberEvents:              true,
		EnableSSLVerification:     true,
		AlertStatus:               "executable",
		CreatedAt:                 &datePointer,
		ResourceAccessTokenEvents: true,
		ProjectEvents:             true,
		MilestoneEvents:           true,
		VulnerabilityEvents:       true,
		CustomHeaders: []*HookCustomHeader{
			{
				Key: "Authorization",
			},
			{
				Key: "OtherHeader",
			},
		},
	}}

	assert.Equal(t, want, groupHooks)
}

func TestGetGroupHook(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups/1/hooks/1", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `
{
	"id": 1,
	"url": "http://example.com/hook",
	"group_id": 3,
	"push_events": true,
	"push_events_branch_filter": "main",
	"issues_events": true,
	"confidential_issues_events": true,
	"merge_requests_events": true,
	"tag_push_events": true,
	"note_events": true,
	"job_events": true,
	"pipeline_events": true,
	"wiki_page_events": true,
	"deployment_events": true,
	"releases_events": true,
	"subgroup_events": true,
	"emoji_events": true,
	"member_events": true,
	"enable_ssl_verification": true,
	"alert_status": "executable",
	"disabled_until": "2026-01-02T03:04:05Z",
	"created_at": "2012-10-12T17:04:47Z",
	"resource_access_token_events": true,
	"repository_update_events": true,
	"service_access_tokens_expiration_enforced": true,
	"project_events": true,
	"milestone_events": true,
	"vulnerability_events": true,
	"token_present": true,
	"signing_token_present": true,
	"custom_headers": [
		{"key": "Authorization"},
		{"key": "OtherHeader"}
	]
}`)
	})

	groupHook, resp, err := client.Groups.GetGroupHook(1, 1)
	require.NoError(t, err)
	require.NotNil(t, resp)

	datePointer := time.Date(2012, time.October, 12, 17, 4, 47, 0, time.UTC)
	disabledUntil := time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)
	want := &GroupHook{
		ID:                        1,
		URL:                       "http://example.com/hook",
		GroupID:                   3,
		PushEvents:                true,
		PushEventsBranchFilter:    "main",
		IssuesEvents:              true,
		ConfidentialIssuesEvents:  true,
		MergeRequestsEvents:       true,
		TagPushEvents:             true,
		NoteEvents:                true,
		JobEvents:                 true,
		PipelineEvents:            true,
		WikiPageEvents:            true,
		DeploymentEvents:          true,
		ReleasesEvents:            true,
		SubGroupEvents:            true,
		EmojiEvents:               true,
		MemberEvents:              true,
		EnableSSLVerification:     true,
		AlertStatus:               "executable",
		DisabledUntil:             &disabledUntil,
		CreatedAt:                 &datePointer,
		ResourceAccessTokenEvents: true,
		ProjectEvents:             true,
		MilestoneEvents:           true,
		VulnerabilityEvents:       true,
		TokenPresent:              true,
		SigningTokenPresent:       true,
		CustomHeaders: []*HookCustomHeader{
			{
				Key: "Authorization",
			},
			{
				Key: "OtherHeader",
			},
		},
	}

	assert.Equal(t, want, groupHook)
}

func TestResendGroupHookEvent(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups/1/hooks/1/events/1/resend", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"response_status": 200}`)
	})

	resp, err := client.Groups.ResendGroupHookEvent(1, 1, 1)
	require.NoError(t, err)
	require.NotNil(t, resp)
}

func TestAddGroupHook(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups/1/hooks", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		testBodyJSON(t, r, map[string]any{
			"url":           "http://www.example.com/hook",
			"signing_token": "whsec_dGVzdA==",
		})
		fmt.Fprint(w, `
{
	"id": 1,
	"url": "http://example.com/hook",
	"group_id": 3,
	"push_events": true,
	"push_events_branch_filter": "main",
	"issues_events": true,
	"confidential_issues_events": true,
	"merge_requests_events": true,
	"tag_push_events": true,
	"note_events": true,
	"job_events": true,
	"pipeline_events": true,
	"wiki_page_events": true,
	"deployment_events": true,
	"releases_events": true,
	"subgroup_events": true,
	"emoji_events": true,
	"member_events": true,
	"enable_ssl_verification": true,
	"created_at": "2012-10-12T17:04:47Z",
	"custom_webhook_template": "addTestValue",
	"resource_access_token_events": true,
	"repository_update_events": true,
	"service_access_tokens_expiration_enforced": true,
	"project_events": true,
	"milestone_events": true,
	"vulnerability_events": true,
	"custom_headers": [
		{"key": "Authorization", "value": "testMe"},
		{"key": "OtherHeader", "value": "otherTest"}
	]
}`)
	})

	url := "http://www.example.com/hook"
	opt := &AddGroupHookOptions{
		URL:          &url,
		SigningToken: new("whsec_dGVzdA=="),
	}

	groupHooks, resp, err := client.Groups.AddGroupHook(1, opt)
	require.NoError(t, err)
	require.NotNil(t, resp)

	datePointer := time.Date(2012, time.October, 12, 17, 4, 47, 0, time.UTC)
	want := &GroupHook{
		ID:                        1,
		URL:                       "http://example.com/hook",
		GroupID:                   3,
		PushEvents:                true,
		PushEventsBranchFilter:    "main",
		IssuesEvents:              true,
		ConfidentialIssuesEvents:  true,
		ConfidentialNoteEvents:    false,
		MergeRequestsEvents:       true,
		TagPushEvents:             true,
		NoteEvents:                true,
		JobEvents:                 true,
		PipelineEvents:            true,
		WikiPageEvents:            true,
		DeploymentEvents:          true,
		ReleasesEvents:            true,
		SubGroupEvents:            true,
		EmojiEvents:               true,
		MemberEvents:              true,
		EnableSSLVerification:     true,
		CreatedAt:                 &datePointer,
		CustomWebhookTemplate:     "addTestValue",
		ResourceAccessTokenEvents: true,
		ProjectEvents:             true,
		MilestoneEvents:           true,
		VulnerabilityEvents:       true,
		CustomHeaders: []*HookCustomHeader{
			{
				Key:   "Authorization",
				Value: "testMe",
			},
			{
				Key:   "OtherHeader",
				Value: "otherTest",
			},
		},
	}

	assert.Equal(t, want, groupHooks)
}

func TestEditGroupHook(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups/1/hooks/1", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		testBodyJSON(t, r, map[string]any{
			"url":           "http://www.example.com/hook",
			"signing_token": "whsec_dGVzdA==",
		})
		fmt.Fprint(w, `
{
	"id": 1,
	"url": "http://example.com/hook",
	"group_id": 3,
	"push_events": true,
	"push_events_branch_filter": "main",
	"issues_events": true,
	"confidential_issues_events": true,
	"merge_requests_events": true,
	"tag_push_events": true,
	"note_events": true,
	"job_events": true,
	"pipeline_events": true,
	"wiki_page_events": true,
	"deployment_events": true,
	"releases_events": true,
	"subgroup_events": true,
	"emoji_events": true,
	"member_events": true,
	"enable_ssl_verification": true,
	"created_at": "2012-10-12T17:04:47Z",
	"custom_webhook_template": "testValue",
	"resource_access_token_events": true,
	"repository_update_events": true,
	"service_access_tokens_expiration_enforced": true,
	"project_events": true,
	"milestone_events": true,
	"vulnerability_events": true,
	"custom_headers": [
		{"key": "Authorization", "value": "testMe"},
		{"key": "OtherHeader", "value": "otherTest"}
	]
}`)
	})

	url := "http://www.example.com/hook"
	opt := &EditGroupHookOptions{
		URL:          &url,
		SigningToken: new("whsec_dGVzdA=="),
	}

	groupHooks, resp, err := client.Groups.EditGroupHook(1, 1, opt)
	require.NoError(t, err)
	require.NotNil(t, resp)

	datePointer := time.Date(2012, time.October, 12, 17, 4, 47, 0, time.UTC)
	want := &GroupHook{
		ID:                        1,
		URL:                       "http://example.com/hook",
		GroupID:                   3,
		PushEvents:                true,
		PushEventsBranchFilter:    "main",
		IssuesEvents:              true,
		ConfidentialIssuesEvents:  true,
		ConfidentialNoteEvents:    false,
		MergeRequestsEvents:       true,
		TagPushEvents:             true,
		NoteEvents:                true,
		JobEvents:                 true,
		PipelineEvents:            true,
		WikiPageEvents:            true,
		DeploymentEvents:          true,
		ReleasesEvents:            true,
		SubGroupEvents:            true,
		EmojiEvents:               true,
		MemberEvents:              true,
		EnableSSLVerification:     true,
		CreatedAt:                 &datePointer,
		CustomWebhookTemplate:     "testValue",
		ResourceAccessTokenEvents: true,
		ProjectEvents:             true,
		MilestoneEvents:           true,
		VulnerabilityEvents:       true,
		CustomHeaders: []*HookCustomHeader{
			{
				Key:   "Authorization",
				Value: "testMe",
			},
			{
				Key:   "OtherHeader",
				Value: "otherTest",
			},
		},
	}

	assert.Equal(t, want, groupHooks)
}

func TestDeleteGroupHook(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups/1/hooks/1", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodDelete)
	})

	resp, err := client.Groups.DeleteGroupHook(1, 1)
	require.NoError(t, err)
	require.NotNil(t, resp)
}

func TestTriggerTestGroupHook(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups/1/hooks/1/test/push_events", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `{"message":"201 Created"}`)
	})

	mux.HandleFunc("/api/v4/groups/1/hooks/1/test/invalid_trigger", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, `{"error": "trigger does not have a valid value"}`)
	})

	tests := []struct {
		name       string
		groupID    any
		hookID     int64
		trigger    GroupHookTrigger
		wantErr    bool
		wantStatus int
		wantErrMsg string
	}{
		{
			name:       "Valid trigger",
			groupID:    1,
			hookID:     1,
			trigger:    GroupHookTriggerPush,
			wantErr:    false,
			wantStatus: http.StatusCreated,
		},
		{
			name:       "Invalid group ID",
			groupID:    "invalid",
			hookID:     1,
			trigger:    GroupHookTriggerPush,
			wantErr:    true,
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "Invalid trigger type",
			groupID:    1,
			hookID:     1,
			trigger:    "invalid_trigger",
			wantErr:    true,
			wantStatus: http.StatusBadRequest,
			wantErrMsg: "trigger does not have a valid value",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			resp, err := client.Groups.TriggerTestGroupHook(tt.groupID, tt.hookID, tt.trigger)

			if tt.wantErr {
				require.Error(t, err)
				if tt.wantStatus != 0 {
					require.Equal(t, tt.wantStatus, resp.StatusCode)
				}
				if tt.wantErrMsg != "" {
					require.Contains(t, err.Error(), tt.wantErrMsg)
				}
			} else {
				require.NoError(t, err)
				require.NotNil(t, resp)
				require.Equal(t, tt.wantStatus, resp.StatusCode)
			}
		})
	}
}

func TestSetGroupWebhookHeader(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)
	var bodyJSON map[string]any

	// Removed most of the arguments to keep test slim
	mux.HandleFunc("/api/v4/groups/1/hooks/1/custom_headers/Authorization.Header", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		testURL(t, r, r.Pattern)
		w.WriteHeader(http.StatusNoContent)

		// validate that the `value` body is sent properly
		body, err := io.ReadAll(r.Body)
		assert.NoError(t, err)

		// Unmarshal the body into JSON so we can check it
		_ = json.Unmarshal(body, &bodyJSON)

		fmt.Fprint(w, ``)
	})

	req, err := client.Groups.SetGroupCustomHeader(1, 1, "Authorization.Header", &SetHookCustomHeaderOptions{Value: new("testValue")})
	require.NoError(t, err)

	assert.Equal(t, "testValue", bodyJSON["value"])
	assert.Equal(t, http.StatusNoContent, req.StatusCode)
}

func TestDeleteGroupCustomHeader(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)
	mux.HandleFunc("/api/v4/groups/1/hooks/1/custom_headers/Authorization.Header", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodDelete)
		testURL(t, r, r.Pattern)
	})

	resp, err := client.Groups.DeleteGroupCustomHeader(1, 1, "Authorization.Header")
	require.NoError(t, err)
	require.NotNil(t, resp)
}

func TestSetGroupHookURLVariable(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)
	mux.HandleFunc("/api/v4/groups/1/hooks/1/url_variables/KEY.NAME", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		testURL(t, r, r.Pattern)
	})

	resp, err := client.Groups.SetGroupHookURLVariable(1, 1, "KEY.NAME", &SetHookURLVariableOptions{Value: new("VALUE")})
	require.NoError(t, err)
	require.NotNil(t, resp)
}

func TestDeleteGroupHookURLVariable(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)
	mux.HandleFunc("/api/v4/groups/1/hooks/1/url_variables/KEY.NAME", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodDelete)
		testURL(t, r, r.Pattern)
	})

	resp, err := client.Groups.DeleteGroupHookURLVariable(1, 1, "KEY.NAME")
	require.NoError(t, err)
	require.NotNil(t, resp)
}

func TestTriggerTestGroupHook_Trigger(t *testing.T) {
	t.Parallel()

	prefix := "/api/v4/groups/group%2Fsub/hooks/1/test/"
	tests := []struct {
		name    string
		value   string
		wantURI string
		wantErr error
	}{
		{name: "plain name", value: "TOKEN", wantURI: prefix + "TOKEN"},
		{name: "dots inside the name", value: "apache-2.0..x", wantURI: prefix + "apache-2.0..x"},
		{name: "space keeps the group path encoded", value: "my key", wantURI: prefix + "my%20key"},
		{name: "double-dot", value: "..", wantErr: ErrInvalidPathSegment},
		{name: "dot", value: ".", wantErr: ErrInvalidPathSegment},
		{name: "encoded double-dot", value: "%2e%2e", wantErr: ErrInvalidPathSegment},
		{name: "double-dot segments", value: "../../users", wantErr: ErrInvalidPathSegment},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// GIVEN a server that records the URI of every request
			client, requestURIs := setupURIRecorder(t, "{}")

			// WHEN the value is the trigger
			_, err := client.Groups.TriggerTestGroupHook("group/sub", 1, GroupHookTrigger(tt.value))

			// THEN it is sent as wanted, or rejected without a request
			require.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, tt.wantURI, requestURIs())
		})
	}
}

func TestSetGroupCustomHeader_Key(t *testing.T) {
	t.Parallel()

	prefix := "/api/v4/groups/group%2Fsub/hooks/1/custom_headers/"
	tests := []struct {
		name    string
		value   string
		wantURI string
		wantErr error
	}{
		{name: "plain name", value: "TOKEN", wantURI: prefix + "TOKEN"},
		{name: "dots inside the name", value: "apache-2.0..x", wantURI: prefix + "apache-2.0..x"},
		{name: "space keeps the group path encoded", value: "my key", wantURI: prefix + "my%20key"},
		{name: "double-dot", value: "..", wantErr: ErrInvalidPathSegment},
		{name: "dot", value: ".", wantErr: ErrInvalidPathSegment},
		{name: "encoded double-dot", value: "%2e%2e", wantErr: ErrInvalidPathSegment},
		{name: "double-dot segments", value: "../../users", wantErr: ErrInvalidPathSegment},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// GIVEN a server that records the URI of every request
			client, requestURIs := setupURIRecorder(t, "")

			// WHEN the value is the key
			_, err := client.Groups.SetGroupCustomHeader("group/sub", 1, tt.value, &SetHookCustomHeaderOptions{Value: new("v")})

			// THEN it is sent as wanted, or rejected without a request
			require.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, tt.wantURI, requestURIs())
		})
	}
}

func TestDeleteGroupCustomHeader_Key(t *testing.T) {
	t.Parallel()

	prefix := "/api/v4/groups/group%2Fsub/hooks/1/custom_headers/"
	tests := []struct {
		name    string
		value   string
		wantURI string
		wantErr error
	}{
		{name: "plain name", value: "TOKEN", wantURI: prefix + "TOKEN"},
		{name: "dots inside the name", value: "apache-2.0..x", wantURI: prefix + "apache-2.0..x"},
		{name: "space keeps the group path encoded", value: "my key", wantURI: prefix + "my%20key"},
		{name: "double-dot", value: "..", wantErr: ErrInvalidPathSegment},
		{name: "dot", value: ".", wantErr: ErrInvalidPathSegment},
		{name: "encoded double-dot", value: "%2e%2e", wantErr: ErrInvalidPathSegment},
		{name: "double-dot segments", value: "../../users", wantErr: ErrInvalidPathSegment},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// GIVEN a server that records the URI of every request
			client, requestURIs := setupURIRecorder(t, "")

			// WHEN the value is the key
			_, err := client.Groups.DeleteGroupCustomHeader("group/sub", 1, tt.value)

			// THEN it is sent as wanted, or rejected without a request
			require.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, tt.wantURI, requestURIs())
		})
	}
}

func TestSetGroupHookURLVariable_Key(t *testing.T) {
	t.Parallel()

	prefix := "/api/v4/groups/group%2Fsub/hooks/1/url_variables/"
	tests := []struct {
		name    string
		value   string
		wantURI string
		wantErr error
	}{
		{name: "plain name", value: "TOKEN", wantURI: prefix + "TOKEN"},
		{name: "dots inside the name", value: "apache-2.0..x", wantURI: prefix + "apache-2.0..x"},
		{name: "space keeps the group path encoded", value: "my key", wantURI: prefix + "my%20key"},
		{name: "double-dot", value: "..", wantErr: ErrInvalidPathSegment},
		{name: "dot", value: ".", wantErr: ErrInvalidPathSegment},
		{name: "encoded double-dot", value: "%2e%2e", wantErr: ErrInvalidPathSegment},
		{name: "double-dot segments", value: "../../users", wantErr: ErrInvalidPathSegment},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// GIVEN a server that records the URI of every request
			client, requestURIs := setupURIRecorder(t, "")

			// WHEN the value is the key
			_, err := client.Groups.SetGroupHookURLVariable("group/sub", 1, tt.value, &SetHookURLVariableOptions{Value: new("v")})

			// THEN it is sent as wanted, or rejected without a request
			require.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, tt.wantURI, requestURIs())
		})
	}
}

func TestDeleteGroupHookURLVariable_Key(t *testing.T) {
	t.Parallel()

	prefix := "/api/v4/groups/group%2Fsub/hooks/1/url_variables/"
	tests := []struct {
		name    string
		value   string
		wantURI string
		wantErr error
	}{
		{name: "plain name", value: "TOKEN", wantURI: prefix + "TOKEN"},
		{name: "dots inside the name", value: "apache-2.0..x", wantURI: prefix + "apache-2.0..x"},
		{name: "space keeps the group path encoded", value: "my key", wantURI: prefix + "my%20key"},
		{name: "double-dot", value: "..", wantErr: ErrInvalidPathSegment},
		{name: "dot", value: ".", wantErr: ErrInvalidPathSegment},
		{name: "encoded double-dot", value: "%2e%2e", wantErr: ErrInvalidPathSegment},
		{name: "double-dot segments", value: "../../users", wantErr: ErrInvalidPathSegment},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// GIVEN a server that records the URI of every request
			client, requestURIs := setupURIRecorder(t, "")

			// WHEN the value is the key
			_, err := client.Groups.DeleteGroupHookURLVariable("group/sub", 1, tt.value)

			// THEN it is sent as wanted, or rejected without a request
			require.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, tt.wantURI, requestURIs())
		})
	}
}

// Test that "URLVariables" serializes properly when adding a group hook, so a URL
// with `{key}` placeholders can be sent together with the variables they reference.
func TestAddGroupHook_URLVariables(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups/1/hooks",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodPost)
			testBodyJSON(t, r, map[string]any{
				"url": "https://example.com/hook?token={token}",
				"url_variables": []any{
					map[string]any{
						"key":   "token",
						"value": "secret",
					},
				},
			})

			w.WriteHeader(http.StatusCreated)

			fmt.Fprint(w, `{
				"url": "https://example.com/hook?token={token}",
				"url_variables": [
					{
						"key": "token"
					}
				]
			}`)
		},
	)

	hook, resp, err := client.Groups.AddGroupHook(1, &AddGroupHookOptions{
		URL: new("https://example.com/hook?token={token}"),
		URLVariables: []HookURLVariable{
			{
				Key:   "token",
				Value: "secret",
			},
		},
	})

	assert.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
	assert.Equal(t, "https://example.com/hook?token={token}", hook.URL)
	assert.Equal(t, []HookURLVariable{{Key: "token"}}, hook.URLVariables)
}

// Test that "URLVariables" serializes properly when editing a group hook, so a URL
// with `{key}` placeholders can be sent together with the variables they reference.
func TestEditGroupHook_URLVariables(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups/1/hooks/1",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodPut)
			testBodyJSON(t, r, map[string]any{
				"url": "https://example.com/hook?token={token}",
				"url_variables": []any{
					map[string]any{
						"key":   "token",
						"value": "secret",
					},
				},
			})

			w.WriteHeader(http.StatusOK)

			fmt.Fprint(w, `{
				"url": "https://example.com/hook?token={token}",
				"url_variables": [
					{
						"key": "token"
					}
				]
			}`)
		},
	)

	hook, resp, err := client.Groups.EditGroupHook(1, 1, &EditGroupHookOptions{
		URL: new("https://example.com/hook?token={token}"),
		URLVariables: []HookURLVariable{
			{
				Key:   "token",
				Value: "secret",
			},
		},
	})

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, "https://example.com/hook?token={token}", hook.URL)
	assert.Equal(t, []HookURLVariable{{Key: "token"}}, hook.URLVariables)
}
