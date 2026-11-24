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
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestListServices(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/services", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `[{"id":1},{"id":2}]`)
	})
	want := []*Service{{ID: 1}, {ID: 2}}

	services, resp, err := client.Services.ListServices(1)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, want, services)
}

func TestCustomIssueTrackerService(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/services/custom-issue-tracker", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `{
      "id": 1,
      "title": "5",
      "push_events": true,
      "properties": {
        "new_issue_url": "1",
        "issues_url": "2",
        "project_url": "3"
      }
    }`)
	})
	want := &CustomIssueTrackerService{
		Service: Service{
			ID:         1,
			Title:      "5",
			PushEvents: true,
		},
		Properties: &CustomIssueTrackerServiceProperties{
			NewIssueURL: "1",
			IssuesURL:   "2",
			ProjectURL:  "3",
		},
	}

	service, resp, err := client.Services.GetCustomIssueTrackerService(1)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, want, service)
}

func TestSetCustomIssueTrackerService(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/services/custom-issue-tracker", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		fmt.Fprint(w, `{"id":1, "properties": {}}`)
	})

	opt := &SetCustomIssueTrackerServiceOptions{
		NewIssueURL: new("1"),
		IssuesURL:   new("2"),
		ProjectURL:  new("3"),
	}

	_, resp, err := client.Services.SetCustomIssueTrackerService(1, opt)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestDeleteCustomIssueTrackerService(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/services/custom-issue-tracker", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodDelete)
	})

	resp, err := client.Services.DeleteCustomIssueTrackerService(1)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestGetDataDogService(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/integrations/datadog", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `{
      "id": 1,
      "active": true,
      "properties": {
        "api_url": "",
        "datadog_env": "production",
        "datadog_service": "gitlab",
        "datadog_site": "datadoghq.com",
        "datadog_tags": "country=canada\nprovince=ontario",
        "archive_trace_events": true
      }
    }`)
	})
	want := &DataDogService{
		Service: Integration{ID: 1, Active: true},
		Properties: &DataDogServiceProperties{
			APIURL:             "",
			DataDogEnv:         "production",
			DataDogService:     "gitlab",
			DataDogSite:        "datadoghq.com",
			DataDogTags:        "country=canada\nprovince=ontario",
			ArchiveTraceEvents: true,
		},
	}

	service, resp, err := client.Services.GetDataDogService(1)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, want, service)
}

func TestSetDataDogService(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/integrations/datadog", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		fmt.Fprint(w, `{"id":1, "properties": {}}`)
	})

	opt := &SetDataDogServiceOptions{
		APIKey:             new("secret"),
		APIURL:             new("https://some-api.com"),
		DataDogEnv:         new("sandbox"),
		DataDogService:     new("source-code"),
		DataDogSite:        new("datadoghq.eu"),
		DataDogTags:        new("country=france"),
		ArchiveTraceEvents: new(false),
	}

	_, resp, err := client.Services.SetDataDogService(1, opt)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestDeleteDataDogService(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/integrations/datadog", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodDelete)
	})

	resp, err := client.Services.DeleteDataDogService(1)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestGetDiscordService(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/services/discord", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `{"id":1}`)
	})
	want := &DiscordService{Service: Service{ID: 1}}

	service, resp, err := client.Services.GetDiscordService(1)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, want, service)
}

func TestSetDiscordService(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/services/discord", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		fmt.Fprint(w, `{"id":1, "properties": {}}`)
	})

	opt := &SetDiscordServiceOptions{
		WebHook: new("webhook_uri"),
	}

	_, resp, err := client.Services.SetDiscordService(1, opt)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestDeleteDiscordService(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/services/discord", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodDelete)
	})

	resp, err := client.Services.DeleteDiscordService(1)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestGetDroneCIService(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/services/drone-ci", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `{"id":1}`)
	})
	want := &DroneCIService{Service: Service{ID: 1}}

	service, resp, err := client.Services.GetDroneCIService(1)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, want, service)
}

func TestSetDroneCIService(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/services/drone-ci", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		fmt.Fprint(w, `{"id":1, "properties": {}}`)
	})

	opt := &SetDroneCIServiceOptions{new("token"), new("drone-url"), new(true), nil, nil, nil}

	_, resp, err := client.Services.SetDroneCIService(1, opt)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestDeleteDroneCIService(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/services/drone-ci", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodDelete)
	})

	resp, err := client.Services.DeleteDroneCIService(1)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestGetEmailsOnPushService(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/integrations/emails-on-push", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `{"id":1}`)
	})
	want := &EmailsOnPushService{Service: Service{ID: 1}}

	service, resp, err := client.Services.GetEmailsOnPushService(1)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, want, service)
}

func TestSetEmailsOnPushService(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/integrations/emails-on-push", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		fmt.Fprint(w, `{"id":1, "properties": {}}`)
	})

	opt := &SetEmailsOnPushServiceOptions{new("t"), new(true), new(true), new(true), new(true), new("t")}

	_, resp, err := client.Services.SetEmailsOnPushService(1, opt)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestDeleteEmailsOnPushService(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/integrations/emails-on-push", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodDelete)
	})

	resp, err := client.Services.DeleteEmailsOnPushService(1)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestGetHarborService(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/integrations/harbor", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `{"id":1}`)
	})
	want := &HarborService{Service: Service{ID: 1}}

	service, resp, err := client.Services.GetHarborService(1)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, want, service)
}

func TestSetHarborService(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/integrations/harbor", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		fmt.Fprint(w, `{"id":1, "properties": {}}`)
	})

	opt := &SetHarborServiceOptions{
		URL:                  new("url"),
		ProjectName:          new("project"),
		Username:             new("user"),
		Password:             new("pass"),
		UseInheritedSettings: new(false),
	}

	_, resp, err := client.Services.SetHarborService(1, opt)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestDeleteHarborService(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/integrations/harbor", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodDelete)
	})

	resp, err := client.Services.DeleteHarborService(1)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestGetSlackApplication(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/integrations/gitlab-slack-application", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `{"id":1}`)
	})
	want := &SlackApplication{Service: Service{ID: 1}}

	service, resp, err := client.Services.GetSlackApplication(1)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, want, service)
}

func TestSetSlackApplication(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/integrations/gitlab-slack-application", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		fmt.Fprint(w, `{"id":1, "properties": {}}`)
	})

	opt := &SetSlackApplicationOptions{Channel: new("#channel1"), NoteEvents: new(true), AlertEvents: new(true)}

	_, resp, err := client.Services.SetSlackApplication(1, opt)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestDisableSlackApplication(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/integrations/gitlab-slack-application", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodDelete)
	})

	resp, err := client.Services.DisableSlackApplication(1)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestGetJiraService(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/0/integrations/jira", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `{"id":1, "properties": {}}`)
	})

	mux.HandleFunc("/api/v4/projects/1/integrations/jira", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `{"id":1, "properties": {"jira_issue_transition_id": "2"}}`)
	})

	mux.HandleFunc("/api/v4/projects/2/integrations/jira", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `{"id":1, "properties": {"jira_issue_transition_id": 2}}`)
	})

	mux.HandleFunc("/api/v4/projects/3/integrations/jira", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `{"id":1, "properties": {"jira_issue_transition_id": "2,3"}}`)
	})

	mux.HandleFunc("/api/v4/projects/4/integrations/jira", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `{"id":1, "properties": {"jira_auth_type": 1}}`)
	})

	want := []*JiraService{
		{
			Service:    Service{ID: 1},
			Properties: &JiraServiceProperties{},
		},
		{
			Service: Service{ID: 1},
			Properties: &JiraServiceProperties{
				JiraIssueTransitionID: "2",
			},
		},
		{
			Service: Service{ID: 1},
			Properties: &JiraServiceProperties{
				JiraIssueTransitionID: "2",
			},
		},
		{
			Service: Service{ID: 1},
			Properties: &JiraServiceProperties{
				JiraIssueTransitionID: "2,3",
			},
		},
		{
			Service: Service{ID: 1},
			Properties: &JiraServiceProperties{
				JiraAuthType: 1,
			},
		},
	}

	for testcase := range want {
		service, resp, err := client.Services.GetJiraService(testcase)
		assert.NoError(t, err)
		assert.NotNil(t, resp)
		assert.Equal(t, want[testcase], service)
	}
}

func TestSetJiraService(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/integrations/jira", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		fmt.Fprint(w, `{"id":1, "properties": {}}`)
	})

	opt := &SetJiraServiceOptions{
		URL:                          new("asd"),
		APIURL:                       new("asd"),
		Username:                     new("aas"),
		Password:                     new("asd"),
		Active:                       new(true),
		JiraIssuePrefix:              new("ASD"),
		JiraIssueRegex:               new("ASD"),
		JiraIssueTransitionAutomatic: new(true),
		JiraIssueTransitionID:        new("2,3"),
		CommitEvents:                 new(true),
		MergeRequestsEvents:          new(true),
		CommentOnEventEnabled:        new(true),
		IssuesEnabled:                new(true),
		UseInheritedSettings:         new(true),
	}

	_, resp, err := client.Services.SetJiraService(1, opt)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestSetJiraServiceProjectKeys(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/integrations/jira", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		fmt.Fprint(w, `{"id":1, "properties": {
			"url": "asd",
			"api_url": "asd",
			"username": "aas",
			"password": "asd",
			"active": true,
			"jira_issue_prefix": "ASD",
			"jira_issue_regex": "ASD",
			"jira_issue_transition_automatic": true,
			"jira_issue_transition_id": "2,3",
			"commit_events": true,
			"merge_requests_events": true,
			"comment_on_event_enabled": true,
			"issues_enabled": true,
			"project_keys": ["as"],
			"use_inherited_settings": true,
			"vulnerabilities_enabled": true,
			"vulnerabilities_issuetype": 123,
			"project_key": "as",
			"customize_jira_issue_enabled": true,
			"jira_check_enabled": true,
			"jira_exists_check_enabled": true,
			"jira_assignee_check_enabled": true,
			"jira_status_check_enabled": true,
			"jira_allowed_statuses_as_string": "done"
		}}`)
	})

	opt := &SetJiraServiceOptions{
		URL:                          new("asd"),
		APIURL:                       new("asd"),
		Username:                     new("aas"),
		Password:                     new("asd"),
		Active:                       new(true),
		JiraIssuePrefix:              new("ASD"),
		JiraIssueRegex:               new("ASD"),
		JiraIssueTransitionAutomatic: new(true),
		JiraIssueTransitionID:        new("2,3"),
		CommitEvents:                 new(true),
		MergeRequestsEvents:          new(true),
		CommentOnEventEnabled:        new(true),
		IssuesEnabled:                new(true),
		ProjectKeys:                  new([]string{"as"}),
		UseInheritedSettings:         new(true),
		VulnerabilitiesEnabled:       new(true),
		VulnerabilitiesIssueType:     new(int64(123)),
		ProjectKey:                   new("as"),
		CustomizeJiraIssueEnabled:    new(true),
		JiraCheckEnabled:             new(true),
		JiraExistsCheckEnabled:       new(true),
		JiraAssigneeCheckEnabled:     new(true),
		JiraStatusCheckEnabled:       new(true),
		JiraAllowedStatusesAsString:  new("done"),
	}

	jira, resp, err := client.Services.SetJiraService(1, opt)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.NotNil(t, jira)
	assert.Equal(t, &JiraService{
		Service: Service{ID: 1},
		Properties: &JiraServiceProperties{
			URL:                          "asd",
			APIURL:                       "asd",
			Username:                     "aas",
			Password:                     "asd",
			Active:                       true,
			JiraIssuePrefix:              "ASD",
			JiraIssueRegex:               "ASD",
			JiraIssueTransitionAutomatic: true,
			JiraIssueTransitionID:        "2,3",
			CommitEvents:                 true,
			MergeRequestsEvents:          true,
			CommentOnEventEnabled:        true,
			IssuesEnabled:                true,
			ProjectKeys:                  []string{"as"},
			UseInheritedSettings:         true,
			VulnerabilitiesEnabled:       true,
			VulnerabilitiesIssueType:     123,
			ProjectKey:                   "as",
			CustomizeJiraIssueEnabled:    true,
			JiraCheckEnabled:             true,
			JiraExistsCheckEnabled:       true,
			JiraAssigneeCheckEnabled:     true,
			JiraStatusCheckEnabled:       true,
			JiraAllowedStatusesAsString:  "done",
		},
	}, jira)
}

func TestSetJiraServiceAuthTypeBasicAuth(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/integrations/jira", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		fmt.Fprint(w, `{"id":1, "properties": {}}`)
	})

	opt := &SetJiraServiceOptions{
		URL:          new("asd"),
		Username:     new("aas"),
		Password:     new("asd"),
		JiraAuthType: new(int64(0)),
	}

	_, resp, err := client.Services.SetJiraService(1, opt)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestSetJiraServiceAuthTypeTokenAuth(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/integrations/jira", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		fmt.Fprint(w, `{"id":1, "properties": {}}`)
	})

	opt := &SetJiraServiceOptions{
		URL:          new("asd"),
		Password:     new("asd"),
		JiraAuthType: new(int64(1)),
	}

	_, resp, err := client.Services.SetJiraService(1, opt)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestDeleteJiraService(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/integrations/jira", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodDelete)
	})

	resp, err := client.Services.DeleteJiraService(1)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestGetMatrixService(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/integrations/matrix", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `{"id":1}`)
	})

	want := &MatrixService{Service: Service{ID: 1}}

	service, resp, err := client.Services.GetMatrixService(1)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, want, service)
}

func TestSetMatrixService(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/integrations/matrix", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		testJSONBody(t, r, `{
			"hostname": "https://matrix.example.com",
			"room": "!roomid:matrix.example.com",
			"token": "mxp_test_token",
			"use_inherited_settings": false
		}`)
		fmt.Fprint(w, `{"id":1, "properties": {}}`)
	})

	opt := &SetMatrixServiceOptions{
		Hostname:             new("https://matrix.example.com"),
		Room:                 new("!roomid:matrix.example.com"),
		Token:                new("mxp_test_token"),
		UseInheritedSettings: new(false),
	}

	_, resp, err := client.Services.SetMatrixService(1, opt)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestDeleteMatrixService(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/integrations/matrix", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodDelete)
	})

	resp, err := client.Services.DeleteMatrixService(1)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestGetMattermostService(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/services/mattermost", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `{"id":1}`)
	})
	want := &MattermostService{Service: Service{ID: 1}}

	service, resp, err := client.Services.GetMattermostService(1)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, want, service)
}

func TestSetMattermostService(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/services/mattermost", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		fmt.Fprint(w, `{"id":1, "properties": {}}`)
	})

	opt := &SetMattermostServiceOptions{
		WebHook:  new("webhook_uri"),
		Username: new("username"),
		Channel:  new("#development"),
	}

	_, resp, err := client.Services.SetMattermostService(1, opt)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestDeleteMattermostService(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/services/mattermost", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodDelete)
	})

	resp, err := client.Services.DeleteMattermostService(1)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestGetMattermostSlashCommandsService(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/services/mattermost-slash-commands", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `{"id":1}`)
	})
	want := &MattermostSlashCommandsService{Service: Service{ID: 1}}

	service, resp, err := client.Services.GetMattermostSlashCommandsService(1)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, want, service)
}

func TestSetMattermostSlashCommandsService(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/services/mattermost-slash-commands", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		fmt.Fprint(w, `{"id":1, "properties": {}}`)
	})

	opt := &SetMattermostSlashCommandsServiceOptions{
		Token:    new("token"),
		Username: new("username"),
	}

	_, resp, err := client.Services.SetMattermostSlashCommandsService(1, opt)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestDeleteMattermostSlashCommandsService(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/services/mattermost-slash-commands", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodDelete)
	})

	resp, err := client.Services.DeleteMattermostSlashCommandsService(1)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestGetPackagistService(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a project with a Packagist integration
	mux.HandleFunc("/api/v4/projects/1/integrations/packagist", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `{
			"id": 1,
			"slug": "packagist",
			"active": true,
			"properties": {
				"username": "packagist-user",
				"server": "https://packagist.example.com"
			}
		}`)
	})

	want := &PackagistService{
		Service: Service{ID: 1, Slug: "packagist", Active: true},
		Properties: &PackagistServiceProperties{
			Username: "packagist-user",
			Server:   "https://packagist.example.com",
		},
	}

	// WHEN getting the Packagist integration
	service, resp, err := client.Services.GetPackagistService(1)

	// THEN the integration settings are returned
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, want, service)
}

func TestSetPackagistService(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a project that accepts Packagist integration settings
	mux.HandleFunc("/api/v4/projects/1/integrations/packagist", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		testJSONBody(t, r, `{
			"username": "packagist-user",
			"token": "packagist-token",
			"server": "https://packagist.example.com",
			"push_events": true,
			"merge_requests_events": false,
			"tag_push_events": true,
			"use_inherited_settings": false
		}`)
		fmt.Fprint(w, `{"id":1, "properties": {}}`)
	})

	opt := &SetPackagistServiceOptions{
		Username:             new("packagist-user"),
		Token:                new("packagist-token"),
		Server:               new("https://packagist.example.com"),
		PushEvents:           new(true),
		MergeRequestsEvents:  new(false),
		TagPushEvents:        new(true),
		UseInheritedSettings: new(false),
	}

	// WHEN setting up the Packagist integration
	_, resp, err := client.Services.SetPackagistService(1, opt)

	// THEN the request succeeds
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestDeletePackagistService(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a project with a Packagist integration
	mux.HandleFunc("/api/v4/projects/1/integrations/packagist", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodDelete)
	})

	// WHEN deleting the Packagist integration
	resp, err := client.Services.DeletePackagistService(1)

	// THEN the request succeeds
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestGetPipelinesEmailService(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/services/pipelines-email", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `{"id":1}`)
	})
	want := &PipelinesEmailService{Service: Service{ID: 1}}

	service, resp, err := client.Services.GetPipelinesEmailService(1)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, want, service)
}

func TestSetPipelinesEmailService(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/services/pipelines-email", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		fmt.Fprint(w, `{"id":1, "properties": {}}`)
	})

	opt := &SetPipelinesEmailServiceOptions{
		Recipients:                new("test@email.com"),
		NotifyOnlyBrokenPipelines: new(true),
		NotifyOnlyDefaultBranch:   new(false),
		AddPusher:                 nil,
		BranchesToBeNotified:      nil,
		PipelineEvents:            nil,
	}

	_, resp, err := client.Services.SetPipelinesEmailService(1, opt)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestDeletePipelinesEmailService(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/services/pipelines-email", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodDelete)
	})

	resp, err := client.Services.DeletePipelinesEmailService(1)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestGetRedmineService(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/integrations/redmine", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `{"id":1}`)
	})
	want := &RedmineService{Service: Service{ID: 1}}

	service, resp, err := client.Services.GetRedmineService(1)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, want, service)
}

func TestSetRedmineService(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/integrations/redmine", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		fmt.Fprint(w, `{"id":1, "properties": {}}`)
	})

	opt := &SetRedmineServiceOptions{new("t"), new("u"), new("a"), new(false)}

	_, resp, err := client.Services.SetRedmineService(1, opt)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestDeleteRedmineService(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/integrations/redmine", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodDelete)
	})

	resp, err := client.Services.DeleteRedmineService(1)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestGetSlackService(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/services/slack", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `{"id":1}`)
	})
	want := &SlackService{Service: Service{ID: 1}}

	service, resp, err := client.Services.GetSlackService(1)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, want, service)
}

func TestSetSlackService(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/services/slack", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		fmt.Fprint(w, `{"id":1, "properties": {}}`)
	})

	opt := &SetSlackServiceOptions{
		WebHook:  new("webhook_uri"),
		Username: new("username"),
		Channel:  new("#development"),
	}

	_, resp, err := client.Services.SetSlackService(1, opt)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestDeleteSlackService(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/services/slack", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodDelete)
	})

	resp, err := client.Services.DeleteSlackService(1)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestGetSlackSlashCommandsService(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/services/slack-slash-commands", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `{"id":1}`)
	})
	want := &SlackSlashCommandsService{Service: Service{ID: 1}}

	service, resp, err := client.Services.GetSlackSlashCommandsService(1)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, want, service)
}

func TestSetSlackSlashCommandsService(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/services/slack-slash-commands", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		fmt.Fprint(w, `{"id":1, "properties": {}}`)
	})

	opt := &SetSlackSlashCommandsServiceOptions{
		Token: new("token"),
	}

	_, resp, err := client.Services.SetSlackSlashCommandsService(1, opt)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestDeleteSlackSlashCommandsService(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/services/slack-slash-commands", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodDelete)
	})

	resp, err := client.Services.DeleteSlackSlashCommandsService(1)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestGetTelegramService(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/services/telegram", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `
			{
			  "id": 1,
			  "title": "Telegram",
			  "slug": "telegram",
			  "created_at": "2023-12-16T20:21:03.117Z",
			  "updated_at": "2023-12-16T20:22:19.140Z",
			  "active": true,
			  "commit_events": true,
			  "push_events": false,
			  "issues_events": false,
			  "incident_events": false,
			  "alert_events": true,
			  "confidential_issues_events": false,
			  "merge_requests_events": false,
			  "tag_push_events": false,
			  "deployment_events": false,
			  "note_events": false,
			  "confidential_note_events": false,
			  "pipeline_events": true,
			  "wiki_page_events": false,
			  "job_events": true,
			  "comment_on_event_enabled": true,
			  "vulnerability_events": false,
			  "properties": {
				"room": "-1000000000000",
				"notify_only_broken_pipelines": false,
				"branches_to_be_notified": "all"
			  }
			}
		`)
	})

	want := &TelegramService{
		Service: Service{
			ID:                       1,
			Title:                    "Telegram",
			Slug:                     "telegram",
			CreatedAt:                mustParseTime("2023-12-16T20:21:03.117Z"),
			UpdatedAt:                mustParseTime("2023-12-16T20:22:19.140Z"),
			Active:                   true,
			CommitEvents:             true,
			PushEvents:               false,
			IssuesEvents:             false,
			AlertEvents:              true,
			ConfidentialIssuesEvents: false,
			MergeRequestsEvents:      false,
			TagPushEvents:            false,
			DeploymentEvents:         false,
			NoteEvents:               false,
			ConfidentialNoteEvents:   false,
			PipelineEvents:           true,
			WikiPageEvents:           false,
			JobEvents:                true,
			CommentOnEventEnabled:    true,
			VulnerabilityEvents:      false,
		},
		Properties: &TelegramServiceProperties{
			Room:                      "-1000000000000",
			NotifyOnlyBrokenPipelines: false,
			BranchesToBeNotified:      "all",
		},
	}

	service, resp, err := client.Services.GetTelegramService(1)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, want, service)
}

func TestSetTelegramService(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/services/telegram", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		fmt.Fprint(w, `{"id":1, "properties": {}}`)
	})

	opt := &SetTelegramServiceOptions{
		Token:                     new("token"),
		Room:                      new("-1000"),
		NotifyOnlyBrokenPipelines: new(true),
		BranchesToBeNotified:      new("all"),
		PushEvents:                new(true),
		IssuesEvents:              new(true),
		ConfidentialIssuesEvents:  new(true),
		MergeRequestsEvents:       new(true),
		TagPushEvents:             new(true),
		NoteEvents:                new(true),
		ConfidentialNoteEvents:    new(true),
		PipelineEvents:            new(true),
		WikiPageEvents:            new(true),
	}

	_, resp, err := client.Services.SetTelegramService(1, opt)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestDeleteTelegramService(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/services/telegram", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodDelete)
	})

	resp, err := client.Services.DeleteTelegramService(1)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestGetYouTrackService(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/services/youtrack", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `{"id":1}`)
	})
	want := &YouTrackService{Service: Service{ID: 1}}

	service, resp, err := client.Services.GetYouTrackService(1)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, want, service)
}

func TestSetYouTrackService(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/services/youtrack", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		fmt.Fprint(w, `{"id":1, "properties": {}}`)
	})

	opt := &SetYouTrackServiceOptions{
		IssuesURL:   new("https://example.org/youtrack/issue/:id"),
		ProjectURL:  new("https://example.org/youtrack/projects/1"),
		Description: new("description"),
		PushEvents:  new(true),
	}

	_, resp, err := client.Services.SetYouTrackService(1, opt)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestDeleteYouTrackService(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/services/youtrack", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodDelete)
	})

	resp, err := client.Services.DeleteYouTrackService(1)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestGetExternalWikiService(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a project with External Wiki service
	// WHEN getting the External Wiki service
	mux.HandleFunc("/api/v4/projects/1/services/external-wiki", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `{
			"id": 1,
			"title": "External Wiki",
			"active": true,
			"properties": {
				"external_wiki_url": "https://wiki.example.com"
			}
		}`)
	})

	// THEN the External Wiki service should be returned
	service, resp, err := client.Services.GetExternalWikiService(1)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, int64(1), service.ID)
	assert.True(t, service.Active)
	assert.Equal(t, "https://wiki.example.com", service.Properties.ExternalWikiURL)
}

func TestSetExternalWikiService(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a project
	// WHEN setting the External Wiki service
	mux.HandleFunc("/api/v4/projects/1/services/external-wiki", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		fmt.Fprint(w, `{
			"id": 1,
			"title": "External Wiki",
			"active": true,
			"properties": {
				"external_wiki_url": "https://wiki.example.com"
			}
		}`)
	})

	opt := &SetExternalWikiServiceOptions{
		ExternalWikiURL: new("https://wiki.example.com"),
	}

	// THEN the External Wiki service should be set successfully
	service, resp, err := client.Services.SetExternalWikiService(1, opt)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, int64(1), service.ID)
}

func TestDeleteExternalWikiService(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a project with External Wiki service
	// WHEN deleting the External Wiki service
	mux.HandleFunc("/api/v4/projects/1/services/external-wiki", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodDelete)
		w.WriteHeader(http.StatusNoContent)
	})

	// THEN the External Wiki service should be deleted successfully
	resp, err := client.Services.DeleteExternalWikiService(1)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, http.StatusNoContent, resp.StatusCode)
}

func TestGetGithubService(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a project with GitHub service
	// WHEN getting the GitHub service
	mux.HandleFunc("/api/v4/projects/1/services/github", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `{
			"id": 1,
			"title": "GitHub",
			"active": true,
			"properties": {
				"repository_url": "https://github.com/user/repo",
				"static_context": true
			}
		}`)
	})

	// THEN the GitHub service should be returned
	service, resp, err := client.Services.GetGithubService(1)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, int64(1), service.ID)
	assert.True(t, service.Active)
	assert.Equal(t, "https://github.com/user/repo", service.Properties.RepositoryURL)
}

func TestSetGithubService(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a project
	// WHEN setting the GitHub service
	mux.HandleFunc("/api/v4/projects/1/services/github", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		fmt.Fprint(w, `{
			"id": 1,
			"title": "GitHub",
			"active": true,
			"properties": {
				"repository_url": "https://github.com/user/repo",
				"static_context": true
			}
		}`)
	})

	opt := &SetGithubServiceOptions{
		RepositoryURL: new("https://github.com/user/repo"),
		StaticContext: new(true),
	}

	// THEN the GitHub service should be set successfully
	service, resp, err := client.Services.SetGithubService(1, opt)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, int64(1), service.ID)
}

func TestDeleteGithubService(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a project with GitHub service
	// WHEN deleting the GitHub service
	mux.HandleFunc("/api/v4/projects/1/services/github", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodDelete)
		w.WriteHeader(http.StatusNoContent)
	})

	// THEN the GitHub service should be deleted successfully
	resp, err := client.Services.DeleteGithubService(1)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, http.StatusNoContent, resp.StatusCode)
}

func TestGetJenkinsCIService(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a project with Jenkins CI service
	// WHEN getting the Jenkins CI service
	mux.HandleFunc("/api/v4/projects/1/services/jenkins", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `{
			"id": 1,
			"title": "Jenkins CI",
			"active": true,
			"properties": {
				"jenkins_url": "https://jenkins.example.com",
				"project_name": "my-project"
			}
		}`)
	})

	// THEN the Jenkins CI service should be returned
	service, resp, err := client.Services.GetJenkinsCIService(1)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, int64(1), service.ID)
	assert.True(t, service.Active)
	assert.Equal(t, "https://jenkins.example.com", service.Properties.URL)
}

func TestSetJenkinsCIService(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a project
	// WHEN setting the Jenkins CI service
	mux.HandleFunc("/api/v4/projects/1/services/jenkins", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		fmt.Fprint(w, `{
			"id": 1,
			"title": "Jenkins CI",
			"active": true,
			"properties": {
				"jenkins_url": "https://jenkins.example.com",
				"project_name": "my-project"
			}
		}`)
	})

	opt := &SetJenkinsCIServiceOptions{
		URL:         new("https://jenkins.example.com"),
		ProjectName: new("my-project"),
	}

	// THEN the Jenkins CI service should be set successfully
	service, resp, err := client.Services.SetJenkinsCIService(1, opt)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, int64(1), service.ID)
}

func TestDeleteJenkinsCIService(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a project with Jenkins CI service
	// WHEN deleting the Jenkins CI service
	mux.HandleFunc("/api/v4/projects/1/services/jenkins", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodDelete)
		w.WriteHeader(http.StatusNoContent)
	})

	// THEN the Jenkins CI service should be deleted successfully
	resp, err := client.Services.DeleteJenkinsCIService(1)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, http.StatusNoContent, resp.StatusCode)
}

func TestGetMicrosoftTeamsService(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a project with Microsoft Teams service
	// WHEN getting the Microsoft Teams service
	mux.HandleFunc("/api/v4/projects/1/services/microsoft-teams", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `{
			"id": 1,
			"title": "Microsoft Teams",
			"active": true,
			"properties": {
				"webhook": "https://outlook.office.com/webhook/..."
			}
		}`)
	})

	// THEN the Microsoft Teams service should be returned
	service, resp, err := client.Services.GetMicrosoftTeamsService(1)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, int64(1), service.ID)
	assert.True(t, service.Active)
	assert.Equal(t, "https://outlook.office.com/webhook/...", service.Properties.WebHook)
}

func TestSetMicrosoftTeamsService(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a project
	// WHEN setting the Microsoft Teams service
	mux.HandleFunc("/api/v4/projects/1/services/microsoft-teams", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		fmt.Fprint(w, `{
			"id": 1,
			"title": "Microsoft Teams",
			"active": true,
			"properties": {
				"webhook": "https://outlook.office.com/webhook/..."
			}
		}`)
	})

	opt := &SetMicrosoftTeamsServiceOptions{
		WebHook: new("https://outlook.office.com/webhook/..."),
	}

	// THEN the Microsoft Teams service should be set successfully
	service, resp, err := client.Services.SetMicrosoftTeamsService(1, opt)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, int64(1), service.ID)
}

func TestDeleteMicrosoftTeamsService(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a project with Microsoft Teams service
	// WHEN deleting the Microsoft Teams service
	mux.HandleFunc("/api/v4/projects/1/services/microsoft-teams", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodDelete)
		w.WriteHeader(http.StatusNoContent)
	})

	// THEN the Microsoft Teams service should be deleted successfully
	resp, err := client.Services.DeleteMicrosoftTeamsService(1)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, http.StatusNoContent, resp.StatusCode)
}
