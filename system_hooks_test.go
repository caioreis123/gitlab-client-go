package gitlab

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSystemHooksService_ListHooks(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/hooks", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `
		[
			{
			  "id":1,
			  "url":"https://gitlab.example.com/hook",
			  "name":"Test Hook",
			  "description":"A test hook",
			  "created_at":"2016-10-31T12:32:15.192Z",
			  "push_events":true,
			  "tag_push_events":false,
			  "merge_requests_events": true,
			  "repository_update_events": true,
			  "enable_ssl_verification":true,
			  "url_variables":[{"key":"abc","value":"def"}]
			}
		]`)
	})

	hooks, _, err := client.SystemHooks.ListHooks()
	require.NoError(t, err)

	createdAt := time.Date(2016, time.October, 31, 12, 32, 15, 192000000, time.UTC)
	want := []*Hook{{
		ID:                     1,
		URL:                    "https://gitlab.example.com/hook",
		Name:                   "Test Hook",
		Description:            "A test hook",
		CreatedAt:              &createdAt,
		PushEvents:             true,
		TagPushEvents:          false,
		MergeRequestsEvents:    true,
		RepositoryUpdateEvents: true,
		EnableSSLVerification:  true,
		URLVariables:           []HookURLVariable{{Key: "abc", Value: "def"}},
	}}
	require.Equal(t, want, hooks)
}

func TestSystemHooksService_GetHook(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/hooks/1", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `
		{
			"id":1,
			"url":"https://gitlab.example.com/hook",
			"name":"Test Hook",
			"description":"A test hook",
			"created_at":"2016-10-31T12:32:15.192Z",
			"push_events":true,
			"tag_push_events":false,
			"merge_requests_events": true,
			"repository_update_events": true,
			"enable_ssl_verification":true,
			"organization_id":1,
			"alert_status":"executable",
			"disabled_until":"2016-11-30T12:32:15.192Z",
			"url_variables":[{"key":"abc","value":"def"}],
			"push_events_branch_filter":"my-branch-*",
			"branch_filter_strategy":"wildcard",
			"custom_webhook_template":"{\"event\":\"{{object_kind}}\"}",
			"custom_headers":[{"key":"X-Custom-Header"}]
		}`)
	})

	hooks, _, err := client.SystemHooks.GetHook(1)
	require.NoError(t, err)

	createdAt := time.Date(2016, time.October, 31, 12, 32, 15, 192000000, time.UTC)
	disabledUntil := time.Date(2016, time.November, 30, 12, 32, 15, 192000000, time.UTC)
	want := &Hook{
		ID:                     1,
		URL:                    "https://gitlab.example.com/hook",
		Name:                   "Test Hook",
		Description:            "A test hook",
		CreatedAt:              &createdAt,
		PushEvents:             true,
		TagPushEvents:          false,
		MergeRequestsEvents:    true,
		RepositoryUpdateEvents: true,
		EnableSSLVerification:  true,
		OrganizationID:         1,
		AlertStatus:            "executable",
		DisabledUntil:          &disabledUntil,
		URLVariables:           []HookURLVariable{{Key: "abc", Value: "def"}},
		PushEventsBranchFilter: "my-branch-*",
		BranchFilterStrategy:   "wildcard",
		CustomWebhookTemplate:  `{"event":"{{object_kind}}"}`,
		// GitLab renders custom headers through masked_custom_headers, which
		// sends the key alone and no value, so Value stays empty here.
		CustomHeaders: []HookCustomHeader{{Key: "X-Custom-Header"}},
	}
	require.Equal(t, want, hooks)
}

func TestSystemHooksService_AddHook(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/hooks", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		testBodyJSON(t, r, map[string]any{
			"url":                     "https://gitlab.example.com/hook",
			"name":                    "Test Hook",
			"description":             "A test hook",
			"custom_webhook_template": `{"event":"{{object_kind}}"}`,
		})
		fmt.Fprint(w, `{
			"id": 1,
			"url": "https://gitlab.example.com/hook",
			"name": "Test Hook",
			"description": "A test hook",
			"custom_webhook_template": "{\"event\":\"{{object_kind}}\"}",
			"url_variables": [{"key": "abc", "value": "def"}]
		}`)
	})

	opt := &AddHookOptions{
		URL:                   new("https://gitlab.example.com/hook"),
		Name:                  new("Test Hook"),
		Description:           new("A test hook"),
		CustomWebhookTemplate: new(`{"event":"{{object_kind}}"}`),
	}

	hook, _, err := client.SystemHooks.AddHook(opt)
	require.NoError(t, err)

	want := &Hook{
		ID:                    1,
		URL:                   "https://gitlab.example.com/hook",
		Name:                  "Test Hook",
		Description:           "A test hook",
		CustomWebhookTemplate: `{"event":"{{object_kind}}"}`,
		URLVariables:          []HookURLVariable{{Key: "abc", Value: "def"}},
	}
	require.Equal(t, want, hook)
}

func TestSystemHooksService_EditHook(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/hooks/1", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		testBodyJSON(t, r, map[string]any{
			"url":                     "https://gitlab.example.com/hook",
			"name":                    "Test Hook",
			"description":             "An updated test hook",
			"custom_webhook_template": `{"event":"{{object_kind}}"}`,
			"token":                   "supersecret",
			"signing_token":           "whsec_abc",
		})
		fmt.Fprint(w, `{
			"id": 1,
			"url": "https://gitlab.example.com/hook",
			"name": "Test Hook",
			"description": "An updated test hook",
			"custom_webhook_template": "{\"event\":\"{{object_kind}}\"}",
			"token_present": true,
			"signing_token_present": true,
			"url_variables": [{"key": "abc", "value": "def"}]
		}`)
	})

	opt := &EditHookOptions{
		URL:                   new("https://gitlab.example.com/hook"),
		Name:                  new("Test Hook"),
		Description:           new("An updated test hook"),
		CustomWebhookTemplate: new(`{"event":"{{object_kind}}"}`),
		Token:                 new("supersecret"),
		SigningToken:          new("whsec_abc"),
	}

	hook, _, err := client.SystemHooks.EditHook(1, opt)
	require.NoError(t, err)

	want := &Hook{
		ID:                    1,
		URL:                   "https://gitlab.example.com/hook",
		Name:                  "Test Hook",
		Description:           "An updated test hook",
		CustomWebhookTemplate: `{"event":"{{object_kind}}"}`,
		TokenPresent:          true,
		SigningTokenPresent:   true,
		URLVariables:          []HookURLVariable{{Key: "abc", Value: "def"}},
	}
	require.Equal(t, want, hook)
}

func TestSystemHooksService_TestHook(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/hooks/1", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		fmt.Fprint(w, `{"project_id" : 1,"owner_email" : "example@gitlabhq.com","owner_name" : "Someone",
				"name" : "Ruby","path" : "ruby","event_name" : "project_create"}`)
	})

	hook, _, err := client.SystemHooks.TestHook(1)
	require.NoError(t, err)

	want := &HookEvent{
		EventName:  "project_create",
		Name:       "Ruby",
		Path:       "ruby",
		ProjectID:  1,
		OwnerName:  "Someone",
		OwnerEmail: "example@gitlabhq.com",
	}
	require.Equal(t, want, hook)
}

func TestSystemHooksService_DeleteHook(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/hooks/1", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodDelete)
	})

	_, err := client.SystemHooks.DeleteHook(1)
	require.NoError(t, err)
}

func TestSystemHooksService_SetHookURLVariable(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/hooks/1/url_variables/abc", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		w.WriteHeader(http.StatusCreated)
	})

	_, err := client.SystemHooks.SetHookURLVariable(1, "abc", &SetHookURLVariableOptions{
		Value: new("def"),
	})
	require.NoError(t, err)
}

func TestSystemHooksService_DeleteHookURLVariable(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/hooks/1/url_variables/abc", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodDelete)
	})

	_, err := client.SystemHooks.DeleteHookURLVariable(1, "abc")
	require.NoError(t, err)
}

func TestSystemHooksService_SetHookURLVariable_Key(t *testing.T) {
	t.Parallel()

	prefix := "/api/v4/hooks/1/url_variables/"
	tests := []struct {
		name    string
		value   string
		wantURI string
		wantErr error
	}{
		{name: "plain name", value: "TOKEN", wantURI: prefix + "TOKEN"},
		{name: "dots inside the name", value: "apache-2.0..x", wantURI: prefix + "apache-2.0..x"},
		{name: "space is encoded", value: "my key", wantURI: prefix + "my%20key"},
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
			_, err := client.SystemHooks.SetHookURLVariable(1, tt.value, &SetHookURLVariableOptions{Value: new("def")})

			// THEN it is sent as wanted, or rejected without a request
			require.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, tt.wantURI, requestURIs())
		})
	}
}

func TestSystemHooksService_DeleteHookURLVariable_Key(t *testing.T) {
	t.Parallel()

	prefix := "/api/v4/hooks/1/url_variables/"
	tests := []struct {
		name    string
		value   string
		wantURI string
		wantErr error
	}{
		{name: "plain name", value: "TOKEN", wantURI: prefix + "TOKEN"},
		{name: "dots inside the name", value: "apache-2.0..x", wantURI: prefix + "apache-2.0..x"},
		{name: "space is encoded", value: "my key", wantURI: prefix + "my%20key"},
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
			_, err := client.SystemHooks.DeleteHookURLVariable(1, tt.value)

			// THEN it is sent as wanted, or rejected without a request
			require.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, tt.wantURI, requestURIs())
		})
	}
}
