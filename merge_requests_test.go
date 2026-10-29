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
	"net/url"
	"testing"
	"time"

	"github.com/google/go-querystring/query"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetMergeRequest(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	path := `/api/v4/projects/namespace%2Fname/merge_requests/123`

	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		mustWriteHTTPResponse(t, w, "testdata/get_merge_request.json")
	})

	mergeRequest, _, err := client.MergeRequests.GetMergeRequest("namespace/name", 123, &GetMergeRequestsOptions{})
	require.NoError(t, err)
	require.NotNil(t, mergeRequest)

	require.Equal(t, int64(33092005), mergeRequest.ID)
	require.Equal(t, "8e0b45049b6253b8984cde9241830d2851168142", mergeRequest.SHA)
	require.Equal(t, int64(14656), mergeRequest.IID)
	require.Equal(t, int64(278964), mergeRequest.ProjectID)
	require.Equal(t, "delete-designs-v2", mergeRequest.SourceBranch)
	require.Equal(t, int64(9), mergeRequest.TaskCompletionStatus.Count)
	require.Equal(t, int64(8), mergeRequest.TaskCompletionStatus.CompletedCount)
	require.Equal(t, "Add deletion support for designs", mergeRequest.Title)
	require.Equal(t, "## What does this MR do?\r\n\r\nThis adds the capability to destroy/hide designs.", mergeRequest.Description)
	require.Equal(t, "https://gitlab.com/gitlab-org/gitlab-ee/merge_requests/14656", mergeRequest.WebURL)
	require.Equal(t, "mergeable", mergeRequest.DetailedMergeStatus)
	require.Equal(t, &BasicUser{
		ID:        3614858,
		Name:      "Alex Kalderimis",
		Username:  "alexkalderimis",
		State:     "active",
		AvatarURL: "https://assets.gitlab-static.net/uploads/-/system/user/avatar/3614858/avatar.png",
		WebURL:    "https://gitlab.com/alexkalderimis",
	}, mergeRequest.Author)
	tk := BasicUser{
		ID:        2535118,
		Name:      "Thong Kuah",
		Username:  "tkuah",
		State:     "active",
		AvatarURL: "https://secure.gravatar.com/avatar/f7b51bdd49a4914d29504d7ff4c3f7b9?s=80&d=identicon",
		WebURL:    "https://gitlab.com/tkuah",
	}
	require.Equal(t, &tk, mergeRequest.Assignee)
	require.Equal(t, []*BasicUser{&tk}, mergeRequest.Assignees)
	require.Equal(t, []*BasicUser{&tk}, mergeRequest.Reviewers)
	require.Equal(t, Labels{
		"GitLab Enterprise Edition",
		"backend",
		"database",
		"database::reviewed",
		"design management",
		"feature",
		"frontend",
		"group::knowledge",
		"missed:12.1",
	}, mergeRequest.Labels)
	require.True(t, mergeRequest.Squash)
	require.Equal(t, int64(245), mergeRequest.UserNotesCount)
	pipelineBasic := PipelineInfo{
		ID:        77056819,
		SHA:       "8e0b45049b6253b8984cde9241830d2851168142",
		Ref:       "delete-designs-v2",
		Status:    "success",
		WebURL:    "https://gitlab.com/gitlab-org/gitlab-ee/pipelines/77056819",
		CreatedAt: new(time.Date(2019, time.August, 19, 9, 50, 58, 157000000, time.UTC)),
		UpdatedAt: new(time.Date(2019, time.August, 19, 19, 22, 29, 647000000, time.UTC)),
	}
	require.Equal(t, &pipelineBasic, mergeRequest.Pipeline)
	pipelineDetailed := Pipeline{
		ID:        77056819,
		SHA:       "8e0b45049b6253b8984cde9241830d2851168142",
		Ref:       "delete-designs-v2",
		Status:    "success",
		WebURL:    "https://gitlab.com/gitlab-org/gitlab-ee/pipelines/77056819",
		BeforeSHA: "3fe568caacb261b63090886f5b879ca0d9c6f4c3",
		Tag:       false,
		User: &BasicUser{
			ID:        3614858,
			Name:      "Alex Kalderimis",
			Username:  "alexkalderimis",
			State:     "active",
			AvatarURL: "https://assets.gitlab-static.net/uploads/-/system/user/avatar/3614858/avatar.png",
			WebURL:    "https://gitlab.com/alexkalderimis",
		},
		CreatedAt:  new(time.Date(2019, time.August, 19, 9, 50, 58, 157000000, time.UTC)),
		UpdatedAt:  new(time.Date(2019, time.August, 19, 19, 22, 29, 647000000, time.UTC)),
		StartedAt:  new(time.Date(2019, time.August, 19, 9, 51, 6, 545000000, time.UTC)),
		FinishedAt: new(time.Date(2019, time.August, 19, 19, 22, 29, 632000000, time.UTC)),
		Duration:   4916,
		Coverage:   "82.68",
		DetailedStatus: &DetailedStatus{
			Icon:        "status_warning",
			Text:        "passed",
			Label:       "passed with warnings",
			Group:       "success-with-warnings",
			Tooltip:     "passed",
			HasDetails:  true,
			DetailsPath: "/gitlab-org/gitlab-ee/pipelines/77056819",
			Favicon:     "https://gitlab.com/assets/ci_favicons/favicon_status_success-8451333011eee8ce9f2ab25dc487fe24a8758c694827a582f17f42b0a90446a2.png",
		},
	}
	require.Equal(t, &pipelineDetailed, mergeRequest.HeadPipeline)
	mrCreation := time.Date(2019, time.July, 11, 22, 34, 43, 500000000, time.UTC)
	require.Equal(t, &mrCreation, mergeRequest.CreatedAt)
	mrUpdate := time.Date(2019, time.August, 20, 9, 9, 56, 690000000, time.UTC)
	require.Equal(t, &mrUpdate, mergeRequest.UpdatedAt)
	require.True(t, mergeRequest.FirstContribution)
	require.True(t, mergeRequest.HasConflicts)
	require.True(t, mergeRequest.Draft)
}

func TestGetMergeRequestApprovals(t *testing.T) {
	t.Parallel()

	// GIVEN a mock HTTP server with merge request approvals response
	mux, client := setup(t)

	path := "/api/v4/projects/1/merge_requests/5/approvals"
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		mustWriteHTTPResponse(t, w, "testdata/get_merge_request_approvals.json")
	})

	// WHEN GetMergeRequestApprovals is called
	approvals, _, err := client.MergeRequests.GetMergeRequestApprovals(1, 5)

	// THEN the response is correctly parsed
	assert.NoError(t, err)
	assert.NotNil(t, approvals)

	// Verify basic fields
	assert.Equal(t, int64(5), approvals.ID)
	assert.Equal(t, int64(5), approvals.IID)
	assert.Equal(t, int64(1), approvals.ProjectID)
	assert.Equal(t, "Approvals API", approvals.Title)
	assert.Equal(t, "Test", approvals.Description)
	assert.Equal(t, "opened", approvals.State)
	assert.Equal(t, int64(2), approvals.ApprovalsRequired)
	assert.Equal(t, int64(1), approvals.ApprovalsLeft)
	assert.True(t, approvals.Approved)

	// Verify approved_by contains the approved_at field
	assert.Len(t, approvals.ApprovedBy, 1)
	assert.NotNil(t, approvals.ApprovedBy[0].User)
	assert.Equal(t, int64(1), approvals.ApprovedBy[0].User.ID)
	assert.Equal(t, "Administrator", approvals.ApprovedBy[0].User.Name)
	assert.Equal(t, "root", approvals.ApprovedBy[0].User.Username)

	// Verify approved_at timestamp is correctly parsed
	expectedApprovedAt := time.Date(2016, time.June, 9, 1, 45, 21, 720000000, time.UTC)
	assert.NotNil(t, approvals.ApprovedBy[0].ApprovedAt)
	assert.Equal(t, expectedApprovedAt, *approvals.ApprovedBy[0].ApprovedAt)
}

func TestListProjectMergeRequests(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	path := "/api/v4/projects/278964/merge_requests"

	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testParam(t, r, "assignee_id", "Any")
		testParam(t, r, "with_labels_details", "true")
		testParam(t, r, "with_merge_status_recheck", "true")
		mustWriteHTTPResponse(t, w, "testdata/get_merge_requests.json")
	})

	opts := ListProjectMergeRequestsOptions{
		AssigneeID:             AssigneeID(UserIDAny),
		WithLabelsDetails:      new(true),
		WithMergeStatusRecheck: new(true),
	}

	mergeRequests, _, err := client.MergeRequests.ListProjectMergeRequests(278964, &opts)

	require.NoError(t, err)
	require.Len(t, mergeRequests, 3)

	validStates := []string{"opened", "closed", "locked", "merged"}
	detailedMergeStatuses := []string{
		"blocked_status",
		"broken_status",
		"checking",
		"ci_must_pass",
		"ci_still_running",
		"discussions_not_resolved",
		"draft_status",
		"external_status_checks",
		"mergeable",
		"not_approved",
		"not_open",
		"policies_denied",
		"unchecked",
	}
	allCreatedBefore := time.Date(2019, time.August, 21, 0, 0, 0, 0, time.UTC)
	allCreatedAfter := time.Date(2019, time.August, 17, 0, 0, 0, 0, time.UTC)

	for _, mr := range mergeRequests {
		require.Equal(t, int64(278964), mr.ProjectID)
		require.Contains(t, validStates, mr.State)
		assert.Less(t, mr.CreatedAt.Unix(), allCreatedBefore.Unix())
		assert.Greater(t, mr.CreatedAt.Unix(), allCreatedAfter.Unix())
		assert.LessOrEqual(t, mr.CreatedAt.Unix(), mr.UpdatedAt.Unix())
		assert.LessOrEqual(t, mr.TaskCompletionStatus.CompletedCount, mr.TaskCompletionStatus.Count)
		require.Contains(t, detailedMergeStatuses, mr.DetailedMergeStatus)
	}
}

func TestListProjectMergeRequestsAuthorUsername(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	path := "/api/v4/projects/278964/merge_requests"

	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testParam(t, r, "assignee_id", "Any")
		testParam(t, r, "author_username", "hfyngvason")
		testParam(t, r, "with_labels_details", "true")
		testParam(t, r, "with_merge_status_recheck", "true")
		mustWriteHTTPResponse(t, w, "testdata/get_merge_requests_author_username.json")
	})

	opts := ListProjectMergeRequestsOptions{
		AssigneeID:             AssigneeID(UserIDAny),
		AuthorUsername:         new("hfyngvason"),
		WithLabelsDetails:      new(true),
		WithMergeStatusRecheck: new(true),
	}

	mergeRequests, _, err := client.MergeRequests.ListProjectMergeRequests(278964, &opts)

	require.NoError(t, err)
	require.Len(t, mergeRequests, 1)

	validStates := []string{"opened", "closed", "locked", "merged"}
	detailedMergeStatuses := []string{
		"blocked_status",
		"broken_status",
		"checking",
		"ci_must_pass",
		"ci_still_running",
		"discussions_not_resolved",
		"draft_status",
		"external_status_checks",
		"mergeable",
		"not_approved",
		"not_open",
		"policies_denied",
		"unchecked",
	}
	allCreatedBefore := time.Date(2019, time.August, 21, 0, 0, 0, 0, time.UTC)
	allCreatedAfter := time.Date(2019, time.August, 17, 0, 0, 0, 0, time.UTC)

	for _, mr := range mergeRequests {
		require.Equal(t, int64(278964), mr.ProjectID)
		require.Contains(t, validStates, mr.State)
		assert.Less(t, mr.CreatedAt.Unix(), allCreatedBefore.Unix())
		assert.Greater(t, mr.CreatedAt.Unix(), allCreatedAfter.Unix())
		assert.LessOrEqual(t, mr.CreatedAt.Unix(), mr.UpdatedAt.Unix())
		assert.LessOrEqual(t, mr.TaskCompletionStatus.CompletedCount, mr.TaskCompletionStatus.Count)
		require.Contains(t, detailedMergeStatuses, mr.DetailedMergeStatus)
	}
}

func TestListProjectMergeRequestsNotAuthorUsername(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	path := "/api/v4/projects/278964/merge_requests"

	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testParam(t, r, "assignee_id", "Any")
		testParam(t, r, "not[author_username]", "hfyngvason")
		testParam(t, r, "with_labels_details", "true")
		testParam(t, r, "with_merge_status_recheck", "true")
		mustWriteHTTPResponse(t, w, "testdata/get_merge_requests_not_author_username.json")
	})

	opts := ListProjectMergeRequestsOptions{
		AssigneeID:             AssigneeID(UserIDAny),
		NotAuthorUsername:      new("hfyngvason"),
		WithLabelsDetails:      new(true),
		WithMergeStatusRecheck: new(true),
	}

	mergeRequests, _, err := client.MergeRequests.ListProjectMergeRequests(278964, &opts)

	require.NoError(t, err)
	require.Len(t, mergeRequests, 2)

	validStates := []string{"opened", "closed", "locked", "merged"}
	detailedMergeStatuses := []string{
		"blocked_status",
		"broken_status",
		"checking",
		"ci_must_pass",
		"ci_still_running",
		"discussions_not_resolved",
		"draft_status",
		"external_status_checks",
		"mergeable",
		"not_approved",
		"not_open",
		"policies_denied",
		"unchecked",
	}
	allCreatedBefore := time.Date(2019, time.August, 21, 0, 0, 0, 0, time.UTC)
	allCreatedAfter := time.Date(2019, time.August, 17, 0, 0, 0, 0, time.UTC)

	for _, mr := range mergeRequests {
		require.Equal(t, int64(278964), mr.ProjectID)
		require.Contains(t, validStates, mr.State)
		assert.Less(t, mr.CreatedAt.Unix(), allCreatedBefore.Unix())
		assert.Greater(t, mr.CreatedAt.Unix(), allCreatedAfter.Unix())
		assert.LessOrEqual(t, mr.CreatedAt.Unix(), mr.UpdatedAt.Unix())
		assert.LessOrEqual(t, mr.TaskCompletionStatus.CompletedCount, mr.TaskCompletionStatus.Count)
		require.Contains(t, detailedMergeStatuses, mr.DetailedMergeStatus)
	}
}

func TestCreateMergeRequestPipeline(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/merge_requests/1/pipelines", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		fmt.Fprint(w, `{"id":1, "status":"pending"}`)
	})

	pipeline, _, err := client.MergeRequests.CreateMergeRequestPipeline(1, 1)
	require.NoError(t, err)

	assert.Equal(t, int64(1), pipeline.ID)
	assert.Equal(t, "pending", pipeline.Status)
}

func TestGetMergeRequestParticipants(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/merge_requests/5/participants", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testURL(t, r, "/api/v4/projects/1/merge_requests/5/participants")

		fmt.Fprint(w, `[{"id":1,"name":"User1","username":"User1","state":"active","avatar_url":"","web_url":"https://localhost/User1"},
		{"id":2,"name":"User2","username":"User2","state":"active","avatar_url":"https://localhost/uploads/-/system/user/avatar/2/avatar.png","web_url":"https://localhost/User2"}]`)
	})

	mergeRequestParticipants, _, err := client.MergeRequests.GetMergeRequestParticipants("1", 5)
	require.NoError(t, err)

	want := []*BasicUser{
		{ID: 1, Name: "User1", Username: "User1", State: "active", AvatarURL: "", WebURL: "https://localhost/User1"},
		{ID: 2, Name: "User2", Username: "User2", State: "active", AvatarURL: "https://localhost/uploads/-/system/user/avatar/2/avatar.png", WebURL: "https://localhost/User2"},
	}

	assert.Equal(t, want, mergeRequestParticipants)
}

func TestGetMergeRequestReviewers(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/merge_requests/5/reviewers", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testURL(t, r, "/api/v4/projects/1/merge_requests/5/reviewers")

		fmt.Fprint(w, `[{"user":{"id":1,"name":"John Doe1","username":"user1","state":"active","avatar_url":"http://www.gravatar.com/avatar/c922747a93b40d1ea88262bf1aebee62?s=80&d=identicon","web_url":"http://localhost/user1"},"state":"unreviewed","created_at":"2022-07-27T17:03:27.684Z"},{"user":{"id":2,"name":"John Doe2","username":"user2","state":"active","avatar_url":"http://www.gravatar.com/avatar/10fc7f102be8de7657fb4d80898bbfe3?s=80&d=identicon","web_url":"http://localhost/user2"},"state":"reviewed","created_at":"2022-07-27T17:03:27.684Z"}]`)
	})

	mergeRequestReviewers, _, err := client.MergeRequests.GetMergeRequestReviewers("1", 5)
	require.NoError(t, err)

	createdAt := time.Date(2022, time.July, 27, 17, 3, 27, 684000000, time.UTC)
	user1 := BasicUser{ID: 1, Name: "John Doe1", Username: "user1", State: "active", AvatarURL: "http://www.gravatar.com/avatar/c922747a93b40d1ea88262bf1aebee62?s=80&d=identicon", WebURL: "http://localhost/user1"}
	user2 := BasicUser{ID: 2, Name: "John Doe2", Username: "user2", State: "active", AvatarURL: "http://www.gravatar.com/avatar/10fc7f102be8de7657fb4d80898bbfe3?s=80&d=identicon", WebURL: "http://localhost/user2"}

	assert.Len(t, mergeRequestReviewers, 2)
	assert.Equal(t, "unreviewed", mergeRequestReviewers[0].State)
	require.Equal(t, &user1, mergeRequestReviewers[0].User)
	require.Equal(t, &createdAt, mergeRequestReviewers[0].CreatedAt)
	assert.Equal(t, "reviewed", mergeRequestReviewers[1].State)
	require.Equal(t, &user2, mergeRequestReviewers[1].User)
	require.Equal(t, &createdAt, mergeRequestReviewers[1].CreatedAt)
}

func TestGetIssuesClosedOnMerge_Jira(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)
	mux.HandleFunc("/api/v4/projects/1/merge_requests/1/closes_issues", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `[{"id":"PROJECT-123","title":"Title of this issue"}]`)
	})

	issues, _, err := client.MergeRequests.GetIssuesClosedOnMerge(1, 1, nil)

	assert.NoError(t, err)
	assert.Len(t, issues, 1)
	assert.Equal(t, "PROJECT-123", issues[0].ExternalID)
	assert.Equal(t, "Title of this issue", issues[0].Title)
}

func TestListRelatedIssues(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)
	mux.HandleFunc("/api/v4/projects/1/merge_requests/1/related_issues", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `[{"id":"PROJECT-123","title":"Title of this issue"}]`)
	})

	issues, _, err := client.MergeRequests.ListRelatedIssues(1, 1, nil)

	assert.NoError(t, err)
	assert.Len(t, issues, 1)
	assert.Equal(t, "PROJECT-123", issues[0].ExternalID)
	assert.Equal(t, "Title of this issue", issues[0].Title)
}

func TestListMergeRequestDiffs(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/merge_requests/1/diffs", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		mustWriteHTTPResponse(t, w, "testdata/list_merge_request_diff.json")
	})

	opts := &ListMergeRequestDiffsOptions{
		ListOptions: ListOptions{Page: 1, PerPage: 2},
	}

	diffs, _, err := client.MergeRequests.ListMergeRequestDiffs(1, 1, opts)
	require.NoError(t, err)

	want := []*MergeRequestDiff{
		{
			OldPath:     "README",
			NewPath:     "README",
			AMode:       "100644",
			BMode:       "100644",
			Diff:        "@@ -1 +1 @@ -Title +README",
			NewFile:     false,
			RenamedFile: false,
			DeletedFile: false,
			Collapsed:   false,
			TooLarge:    false,
		},
		{
			OldPath:     "VERSION",
			NewPath:     "VERSION",
			AMode:       "100644",
			BMode:       "100644",
			Diff:        "@@ -1.9.7 +1.9.8",
			NewFile:     false,
			RenamedFile: false,
			DeletedFile: false,
			Collapsed:   false,
			TooLarge:    false,
		},
	}

	assert.Equal(t, want, diffs)
}

func TestShowMergeRequestRawDiffs(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/merge_requests/1/raw_diffs", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		mustWriteHTTPResponse(t, w, "testdata/show_merge_request_raw_diff.txt")
	})

	opts := &ShowMergeRequestRawDiffsOptions{}

	rawDiff, _, err := client.MergeRequests.ShowMergeRequestRawDiffs(1, 1, opts)
	require.NoError(t, err)

	want := `diff --git a/also_testing b/also_testing
index d4d510b..2a2c3b1 100644
--- a/also_testing
+++ b/also_testing
@@ -1,3 +1,2 @@
 aaaaaaaaaaaaaaaa
-bbbbbbbbbbbbbbbb
 cccccccccccccccc
diff --git a/testing b/testing
index c7c7da3..ce2cd85 100644
--- a/testing
+++ b/testing
@@ -1 +1,2 @@
 hello there
+i'm a test :)
`

	require.Equal(t, []byte(want), rawDiff)
}

func TestIntSliceOrString(t *testing.T) {
	t.Parallel()
	t.Run("any", func(t *testing.T) {
		t.Parallel()

		opts := &ListMergeRequestsOptions{}
		opts.ApprovedByIDs = ApproverIDs(UserIDAny)
		q, err := query.Values(opts)
		assert.NoError(t, err)
		assert.Equal(t, "Any", q.Get("approved_by_ids"))
	})
	t.Run("none", func(t *testing.T) {
		t.Parallel()

		opts := &ListMergeRequestsOptions{}
		opts.ApprovedByIDs = ApproverIDs(UserIDNone)
		q, err := query.Values(opts)
		assert.NoError(t, err)
		assert.Equal(t, "None", q.Get("approved_by_ids"))
	})
	t.Run("ids", func(t *testing.T) {
		t.Parallel()

		opts := &ListMergeRequestsOptions{}
		opts.ApprovedByIDs = ApproverIDs([]int64{1, 2, 3})
		q, err := query.Values(opts)
		assert.NoError(t, err)
		includedIDs := q["approved_by_ids[]"]
		assert.Equal(t, []string{"1", "2", "3"}, includedIDs)
	})
}

func TestAssigneeIDMarshalling(t *testing.T) {
	t.Parallel()
	t.Run("any", func(t *testing.T) {
		t.Parallel()

		opts := &ListMergeRequestsOptions{}
		opts.AssigneeID = AssigneeID(UserIDAny)
		q, err := query.Values(opts)
		assert.NoError(t, err)
		assert.Equal(t, "Any", q.Get("assignee_id"))
		js, _ := json.Marshal(opts)
		assert.JSONEq(t, `{"assignee_id":"Any"}`, string(js))
	})
	t.Run("none", func(t *testing.T) {
		t.Parallel()

		opts := &ListMergeRequestsOptions{}
		opts.AssigneeID = AssigneeID(UserIDNone)
		q, err := query.Values(opts)
		assert.NoError(t, err)
		assert.Equal(t, "None", q.Get("assignee_id"))
		js, _ := json.Marshal(opts)
		assert.JSONEq(t, `{"assignee_id":"None"}`, string(js))
	})
	t.Run("id", func(t *testing.T) {
		t.Parallel()

		opts := &ListMergeRequestsOptions{}
		opts.AssigneeID = AssigneeID(5)
		q, err := query.Values(opts)
		assert.NoError(t, err)
		assert.Equal(t, "5", q.Get("assignee_id"))
		js, _ := json.Marshal(opts)
		assert.Equal(t, `{"assignee_id":5}`, string(js))
	})
}

func TestCreateMergeRequestDependency(t *testing.T) {
	t.Parallel()
	const project = "12345"
	const mergeRequest = 1

	tests := []struct {
		name     string
		opts     CreateMergeRequestDependencyOptions
		wantBody map[string]any
	}{
		{
			name: "blocking merge request by global ID",
			opts: CreateMergeRequestDependencyOptions{
				BlockingMergeRequestID: new(int64(2)),
			},
			wantBody: map[string]any{"blocking_merge_request_id": float64(2)},
		},
		{
			name: "blocking merge request by IID in the same project",
			opts: CreateMergeRequestDependencyOptions{
				BlockingMergeRequestIID: new(int64(5)),
			},
			wantBody: map[string]any{"blocking_merge_request_iid": float64(5)},
		},
		{
			name: "blocking merge request by IID in another project by ID",
			opts: CreateMergeRequestDependencyOptions{
				BlockingMergeRequestIID: new(int64(5)),
				BlockingProjectID:       int64(2),
			},
			wantBody: map[string]any{
				"blocking_merge_request_iid": float64(5),
				"blocking_project_id":        float64(2),
			},
		},
		{
			name: "blocking merge request by IID in another project by path",
			opts: CreateMergeRequestDependencyOptions{
				BlockingMergeRequestIID: new(int64(5)),
				BlockingProjectID:       "group/project",
			},
			wantBody: map[string]any{
				"blocking_merge_request_iid": float64(5),
				"blocking_project_id":        "group/project",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			mux, client := setup(t)

			// GIVEN a server that expects the given request body and returns
			// a created merge request dependency
			path := fmt.Sprintf("/%sprojects/%s/merge_requests/%d/blocks", apiVersionPath, project, mergeRequest)
			mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
				testMethod(t, r, http.MethodPost)
				testBodyJSON(t, r, tt.wantBody)
				w.WriteHeader(http.StatusCreated)

				fmt.Fprint(w, `{"id": 1, "blocking_merge_request": {"iid":12}, "project_id": 7}`)
			})

			// WHEN creating a merge request dependency with the given options
			dependencies, resp, err := client.MergeRequests.CreateMergeRequestDependency(project, mergeRequest, tt.opts, nil)

			// THEN the request succeeds and the dependency is returned
			require.NoError(t, err)
			require.NotNil(t, resp)
			assert.Equal(t, http.StatusCreated, resp.StatusCode)

			want := &MergeRequestDependency{
				ID: 1,
				BlockingMergeRequest: BlockingMergeRequest{
					Iid: 12,
				},
				ProjectID: 7,
			}
			assert.Equal(t, want, dependencies)
		})
	}
}

func TestGetMergeRequestDependencies(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)
	const project = "12345"
	const mergeRequest = 1

	path := fmt.Sprintf("/%sprojects/%s/merge_requests/%d/blocks", apiVersionPath, project, mergeRequest)
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		mustWriteHTTPResponse(t, w, "testdata/get_merge_request_dependencies.json")
	})

	dependencies, resp, err := client.MergeRequests.GetMergeRequestDependencies(project, mergeRequest, nil)
	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.Len(t, dependencies, 1)
}

func TestDeleteMergeRequestDependency(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)
	const project = "12345"
	const mergeRequest = 1
	const blockingMergeRequest = 2

	path := fmt.Sprintf("/%sprojects/%s/merge_requests/%d/blocks/%d", apiVersionPath, project, mergeRequest, blockingMergeRequest)
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodDelete)
		w.WriteHeader(http.StatusNoContent)
	})

	resp, err := client.MergeRequests.DeleteMergeRequestDependency(project, mergeRequest, blockingMergeRequest, nil)
	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.Equal(t, http.StatusNoContent, resp.StatusCode)
}

func TestAcceptMergeRequest(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)
	const project = "12345"
	const mergeRequest = 1

	path := fmt.Sprintf("/%sprojects/%s/merge_requests/%d/merge", apiVersionPath, project, mergeRequest)
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		fmt.Fprint(w, `{"id":1,"iid":1,"state":"merged","title":"Test MR","merge_commit_sha":"abc123"}`)
	})

	opts := &AcceptMergeRequestOptions{
		MergeCommitMessage: new("Custom merge message"),
		Squash:             new(true),
		AutoMerge:          new(true),
	}

	mr, resp, err := client.MergeRequests.AcceptMergeRequest(project, mergeRequest, opts)
	assert.NoError(t, err)
	assert.NotNil(t, resp)

	want := &MergeRequest{
		BasicMergeRequest: BasicMergeRequest{
			ID:             1,
			IID:            1,
			State:          "merged",
			Title:          "Test MR",
			MergeCommitSHA: "abc123",
		},
	}

	assert.Equal(t, want, mr)
}

func TestCancelMergeWhenPipelineSucceeds_ErrorStatus(t *testing.T) {
	t.Parallel()

	// GIVEN a merge request that is not set to auto-merge
	mux, client := setup(t)

	path := "/api/v4/projects/12345/merge_requests/1/cancel_merge_when_pipeline_succeeds"
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `{"status":"error"}`)
	})

	// WHEN CancelMergeWhenPipelineSucceeds is called
	mr, resp, err := client.MergeRequests.CancelMergeWhenPipelineSucceeds("12345", 1)

	// THEN no error and an empty merge request are returned
	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
	assert.Equal(t, &MergeRequest{}, mr)
}

func TestCancelAutoMerge(t *testing.T) {
	t.Parallel()

	// GIVEN a merge request with an active auto-merge
	mux, client := setup(t)

	path := "/api/v4/projects/12345/merge_requests/1/cancel_auto_merge"
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `{"id":1,"iid":1,"state":"opened","title":"Test MR"}`)
	})

	// WHEN CancelAutoMerge is called
	mr, resp, err := client.MergeRequests.CancelAutoMerge("12345", 1)

	// THEN the merge request is returned
	require.NoError(t, err)
	require.NotNil(t, resp)

	want := &MergeRequest{
		BasicMergeRequest: BasicMergeRequest{
			ID:    1,
			IID:   1,
			State: "opened",
			Title: "Test MR",
		},
	}
	assert.Equal(t, want, mr)
}

func TestCancelAutoMerge_Conflict(t *testing.T) {
	t.Parallel()

	// GIVEN a merge request that is not set to auto-merge
	mux, client := setup(t)

	path := "/api/v4/projects/12345/merge_requests/1/cancel_auto_merge"
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusConflict)
		fmt.Fprint(w, `{"message":"Can't cancel the automatic merge"}`)
	})

	// WHEN CancelAutoMerge is called
	mr, resp, err := client.MergeRequests.CancelAutoMerge("12345", 1)

	// THEN a 409 error is returned
	require.Error(t, err)
	assert.Nil(t, mr)
	require.NotNil(t, resp)
	assert.Equal(t, http.StatusConflict, resp.StatusCode)
	assert.True(t, HasStatusCode(err, http.StatusConflict))
}

func TestListGroupMergeRequests(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)
	const groupID = "12345"

	path := fmt.Sprintf("/%sgroups/%s/merge_requests", apiVersionPath, groupID)
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testFormBody(t, r, "scope", "all")
		testFormBody(t, r, "target_branch", "main")
		testFormBody(t, r, "state", "merged")
		testFormBody(t, r, "with_labels_details", "true")

		mustWriteHTTPResponse(t, w, "testdata/list_group_merge_requests.json")
	})

	opts := ListGroupMergeRequestsOptions{
		Scope:             new("all"),
		TargetBranch:      new("main"),
		State:             new("merged"),
		WithLabelsDetails: new(true),
	}

	mrs, resp, err := client.MergeRequests.ListGroupMergeRequests(groupID, &opts)
	require.NoError(t, err)
	require.NotNil(t, resp)
	require.Len(t, mrs, 1)

	mr := mrs[0]

	assert.Equal(t, Labels{
		"dependencies",
		"dependency-type::patch",
		"maintenance::dependency",
		"type::maintenance",
	}, mr.Labels)

	assert.Equal(t, []*LabelDetails{
		{
			ID:              30201862,
			Name:            "dependencies",
			Description:     "Merge requests from Renovate (https://gitlab.com/gitlab-com/gl-infra/renovate/renovate-ci/)",
			DescriptionHTML: "Merge requests from Renovate (<a href=\"https://gitlab.com/gitlab-com/gl-infra/renovate/renovate-ci/\">https://gitlab.com/gitlab-com/gl-infra/renovate/renovate-ci/</a>)",
			TextColor:       "#FFFFFF",
			Color:           "#6699cc",
		},
		{
			ID:              39246230,
			Name:            "dependency-type::patch",
			Description:     "Renovate patch version upgrade",
			DescriptionHTML: "Renovate patch version upgrade",
			TextColor:       "#FFFFFF",
			Color:           "#6699cc",
		},
		{
			ID:              24287561,
			Name:            "maintenance::dependency",
			Description:     "Dependency updates and their version upgrades",
			DescriptionHTML: "Dependency updates and their version upgrades",
			TextColor:       "#FFFFFF",
			Color:           "#7f8c8d",
		},
		{
			ID:              23853047,
			Name:            "type::maintenance",
			Description:     "Upkeeping efforts and catch-up corrective improvements that are not Feature nor Bugs. Read more at https://handbook.gitlab.com/handbook/product/groups/product-analysis/engineering/metrics/#work-type-classification",
			DescriptionHTML: "Upkeeping efforts and catch-up corrective improvements that are not Feature nor Bugs. Read more at <a href=\"https://handbook.gitlab.com/handbook/product/groups/product-analysis/engineering/metrics/#work-type-classification\" rel=\"nofollow noreferrer noopener\" target=\"_blank\">https://handbook.gitlab.com/handbook/product/groups/product-analysis/engineering/metrics/#work-type-classification</a>",
			TextColor:       "#FFFFFF",
			Color:           "#330066",
		},
	}, mr.LabelDetails)
}

func TestListGroupMergeRequests_search(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)
	const groupID = "12345"

	path := fmt.Sprintf("/%sgroups/%s/merge_requests", apiVersionPath, groupID)
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testFormBody(t, r, "search", "Renovate")
		testFormBody(t, r, "in", "title,description")
		testFormBody(t, r, "state", "merged")
		testFormBody(t, r, "with_labels_details", "true")

		mustWriteHTTPResponse(t, w, "testdata/list_group_merge_requests.json")
	})

	opts := ListGroupMergeRequestsOptions{
		Search:            new("Renovate"),
		In:                new("title,description"),
		State:             new("merged"),
		WithLabelsDetails: new(true),
	}

	mrs, resp, err := client.MergeRequests.ListGroupMergeRequests(groupID, &opts)
	require.NoError(t, err)
	require.NotNil(t, resp)
	require.Len(t, mrs, 1)

	mr := mrs[0]

	assert.Contains(t, mr.Description, "Renovate")
}

func TestListMergeRequests_filters(t *testing.T) {
	t.Parallel()

	mergedAfter := mustParseTime("2019-03-15T08:00:00Z")
	mergedBefore := mustParseTime("2019-03-16T08:00:00Z")

	tests := []struct {
		name string
		path string
		want url.Values
		call func(client *Client) ([]*BasicMergeRequest, *Response, error)
	}{
		{
			name: "global",
			path: "/api/v4/merge_requests",
			want: url.Values{
				"assignee_username[]":      {"alice", "bob"},
				"deployed_after":           {"2019-03-15T08:00:00Z"},
				"deployed_before":          {"2019-03-16T08:00:00Z"},
				"environment":              {"production"},
				"merged_after":             {"2019-03-15T08:00:00Z"},
				"merged_before":            {"2019-03-16T08:00:00Z"},
				"merge_user_id":            {"7"},
				"merge_user_username":      {"carol"},
				"not[assignee_id]":         {"None"},
				"not[assignee_username][]": {"dave"},
				"not[author_id]":           {"8"},
				"not[milestone]":           {"v1"},
				"not[my_reaction_emoji]":   {"thumbsup"},
				"not[reviewer_id]":         {"9"},
				"not[reviewer_username]":   {"erin"},
			},
			call: func(client *Client) ([]*BasicMergeRequest, *Response, error) {
				return client.MergeRequests.ListMergeRequests(&ListMergeRequestsOptions{
					AssigneeUsername:    &[]string{"alice", "bob"},
					DeployedAfter:       mergedAfter,
					DeployedBefore:      mergedBefore,
					Environment:         new("production"),
					MergedAfter:         mergedAfter,
					MergedBefore:        mergedBefore,
					MergeUserID:         new(int64(7)),
					MergeUserUsername:   new("carol"),
					NotAssigneeID:       AssigneeID(UserIDNone),
					NotAssigneeUsername: &[]string{"dave"},
					NotAuthorID:         new(int64(8)),
					NotMilestone:        new("v1"),
					NotMyReactionEmoji:  new("thumbsup"),
					NotReviewerID:       new(int64(9)),
					NotReviewerUsername: new("erin"),
				})
			},
		},
		{
			name: "project",
			path: "/api/v4/projects/1/merge_requests",
			want: url.Values{
				"assignee_username[]":      {"alice", "bob"},
				"in":                       {"title"},
				"merged_after":             {"2019-03-15T08:00:00Z"},
				"merged_before":            {"2019-03-16T08:00:00Z"},
				"merge_user_id":            {"7"},
				"merge_user_username":      {"carol"},
				"not[assignee_id]":         {"None"},
				"not[assignee_username][]": {"dave"},
				"not[author_id]":           {"8"},
				"not[milestone]":           {"v1"},
				"not[my_reaction_emoji]":   {"thumbsup"},
				"not[reviewer_id]":         {"9"},
				"not[reviewer_username]":   {"erin"},
			},
			call: func(client *Client) ([]*BasicMergeRequest, *Response, error) {
				return client.MergeRequests.ListProjectMergeRequests(1, &ListProjectMergeRequestsOptions{
					AssigneeUsername:    &[]string{"alice", "bob"},
					In:                  new("title"),
					MergedAfter:         mergedAfter,
					MergedBefore:        mergedBefore,
					MergeUserID:         new(int64(7)),
					MergeUserUsername:   new("carol"),
					NotAssigneeID:       AssigneeID(UserIDNone),
					NotAssigneeUsername: &[]string{"dave"},
					NotAuthorID:         new(int64(8)),
					NotMilestone:        new("v1"),
					NotMyReactionEmoji:  new("thumbsup"),
					NotReviewerID:       new(int64(9)),
					NotReviewerUsername: new("erin"),
				})
			},
		},
		{
			name: "group",
			path: "/api/v4/groups/1/merge_requests",
			want: url.Values{
				"assignee_username[]":      {"alice", "bob"},
				"deployed_after":           {"2019-03-15T08:00:00Z"},
				"deployed_before":          {"2019-03-16T08:00:00Z"},
				"environment":              {"production"},
				"merged_after":             {"2019-03-15T08:00:00Z"},
				"merged_before":            {"2019-03-16T08:00:00Z"},
				"merge_user_id":            {"7"},
				"merge_user_username":      {"carol"},
				"not[assignee_id]":         {"None"},
				"not[assignee_username][]": {"dave"},
				"not[author_id]":           {"8"},
				"not[milestone]":           {"v1"},
				"not[my_reaction_emoji]":   {"thumbsup"},
				"not[reviewer_id]":         {"9"},
				"not[reviewer_username]":   {"erin"},
				"source_project_id":        {"10"},
			},
			call: func(client *Client) ([]*BasicMergeRequest, *Response, error) {
				return client.MergeRequests.ListGroupMergeRequests(1, &ListGroupMergeRequestsOptions{
					AssigneeUsername:    &[]string{"alice", "bob"},
					DeployedAfter:       mergedAfter,
					DeployedBefore:      mergedBefore,
					Environment:         new("production"),
					MergedAfter:         mergedAfter,
					MergedBefore:        mergedBefore,
					MergeUserID:         new(int64(7)),
					MergeUserUsername:   new("carol"),
					NotAssigneeID:       AssigneeID(UserIDNone),
					NotAssigneeUsername: &[]string{"dave"},
					NotAuthorID:         new(int64(8)),
					NotMilestone:        new("v1"),
					NotMyReactionEmoji:  new("thumbsup"),
					NotReviewerID:       new(int64(9)),
					NotReviewerUsername: new("erin"),
					SourceProjectID:     new(int64(10)),
				})
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			mux, client := setup(t)

			// GIVEN a list endpoint that only answers when all filters are sent
			mux.HandleFunc(tt.path, func(w http.ResponseWriter, r *http.Request) {
				testMethod(t, r, http.MethodGet)
				assert.Equal(t, tt.want, r.URL.Query())
				mustWriteHTTPResponse(t, w, "testdata/list_group_merge_requests.json")
			})

			// WHEN listing with the new filters
			mrs, resp, err := tt.call(client)

			// THEN the request carries every filter
			require.NoError(t, err)
			require.NotNil(t, resp)
			assert.Len(t, mrs, 1)
		})
	}
}

func TestCreateMergeRequest_milestoneAndMergeAfter(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/merge_requests", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		testBodyJSON(t, r, map[string]any{
			"title":         "New MR",
			"source_branch": "feature",
			"target_branch": "main",
			"milestone":     "v1.0",
			"merge_after":   "2019-03-15T08:00:00Z",
		})
		mustWriteHTTPResponse(t, w, "testdata/get_merge_request.json")
	})

	// GIVEN options with milestone title and merge_after
	opt := &CreateMergeRequestOptions{
		Title:        new("New MR"),
		SourceBranch: new("feature"),
		TargetBranch: new("main"),
		Milestone:    new("v1.0"),
		MergeAfter:   mustParseTime("2019-03-15T08:00:00Z"),
	}

	// WHEN creating the merge request
	mr, resp, err := client.MergeRequests.CreateMergeRequest(1, opt)

	// THEN both attributes are sent
	require.NoError(t, err)
	require.NotNil(t, resp)
	require.NotNil(t, mr)
}

func TestUpdateMergeRequest_milestoneAndMergeAfter(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/merge_requests/2", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		testBodyJSON(t, r, map[string]any{
			"milestone":   "v1.0",
			"merge_after": "2019-03-15T08:00:00Z",
		})
		mustWriteHTTPResponse(t, w, "testdata/get_merge_request.json")
	})

	// GIVEN options with milestone title and merge_after
	opt := &UpdateMergeRequestOptions{
		Milestone:  new("v1.0"),
		MergeAfter: mustParseTime("2019-03-15T08:00:00Z"),
	}

	// WHEN updating the merge request
	mr, resp, err := client.MergeRequests.UpdateMergeRequest(1, 2, opt)

	// THEN both attributes are sent
	require.NoError(t, err)
	require.NotNil(t, resp)
	require.NotNil(t, mr)
}
