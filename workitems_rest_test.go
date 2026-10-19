package gitlab

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWorkItemsREST_GetWorkItem(t *testing.T) {
	t.Parallel()

	// GIVEN a work item in a project
	mux, client := setup(t)
	mux.HandleFunc("/api/v4/namespaces/my-group%2Fmy-project/-/work_items/41", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testParam(t, r, "fields", "title_html,state,confidential,imported,hidden,lock_version,"+
			"created_at,updated_at,closed_at,author,work_item_type,namespace,reference,web_url,"+
			"web_path,create_note_email,duplicated_to_work_item_url,moved_to_work_item_url,"+
			"user_permissions,user_discussions_count")
		testParam(t, r, "features", "assignees,description,hierarchy,labels,milestone,start_and_due_date")
		mustWriteHTTPResponse(t, w, "testdata/get_work_item_rest.json")
	})

	// WHEN the work item is requested by full path and IID, with every
	// modeled field and feature
	wi, _, err := (&workItemsRESTService{client: client}).GetWorkItem("my-group/my-project", 41, &GetWorkItemRESTOptions{
		Fields:   AllWorkItemFields(),
		Features: AllWorkItemFeatures(),
	})

	// THEN the response is decoded into the work item
	require.NoError(t, err)

	createdAt := time.Date(2026, time.October, 1, 4, 3, 45, 547000000, time.UTC)
	dueDate := ISOTime(time.Date(2026, time.October, 15, 0, 0, 0, 0, time.UTC))
	projectNamespace := &WorkItemRESTNamespace{
		ID:       23,
		Name:     "My Project",
		Path:     "my-project",
		Kind:     "project",
		FullPath: "my-group/my-project",
		ParentID: int64(22),
		WebURL:   "https://gitlab.example.com/my-group/my-project",
	}
	avatarURL := "https://www.gravatar.com/avatar/8ccb6b2350f8190ddaf5a204b735886d763e67c9ad6b49787265394cf3f3ec8b?s=80&d=identicon"
	root := WorkItemRESTUser{
		ID:        1,
		Username:  "root",
		Name:      "Administrator",
		State:     "active",
		AvatarURL: avatarURL,
		WebURL:    "https://gitlab.example.com/root",
	}
	author := root
	author.WebPath = "/root"

	want := &WorkItemREST{
		ID:           624,
		IID:          41,
		GlobalID:     "gid://gitlab/WorkItem/624",
		Title:        "Add a regression test",
		TitleHTML:    "Add a regression test",
		State:        "opened",
		Confidential: new(false),
		Imported:     new(false),
		Hidden:       new(false),
		LockVersion:  new(int64(0)),
		CreatedAt:    &createdAt,
		UpdatedAt:    &createdAt,
		Author:       &author,
		WorkItemType: &WorkItemRESTType{ID: 5, Name: "Task", IconName: "work-item-task"},
		Namespace:    projectNamespace,
		Reference:    "my-group/my-project#41",
		WebURL:       "https://gitlab.example.com/my-group/my-project/-/work_items/41",
		WebPath:      "/my-group/my-project/-/work_items/41",
		UserPermissions: map[string]bool{
			"read_work_item":         true,
			"update_work_item":       true,
			"delete_work_item":       true,
			"admin_work_item":        true,
			"admin_parent_link":      true,
			"set_work_item_metadata": true,
			"create_note":            true,
			"admin_work_item_link":   true,
			"mark_note_as_internal":  true,
			"report_spam":            false,
			"move_work_item":         false,
			"clone_work_item":        false,
			"summarize_comments":     false,
		},
		UserDiscussionsCount: new(int64(0)),
		Features: &WorkItemRESTFeatures{
			Assignees: []WorkItemRESTUser{root},
			Description: &WorkItemRESTDescription{
				Description:          "Cover the session timeout.",
				DescriptionHTML:      `<p dir="auto">Cover the session timeout.</p>`,
				TaskCompletionStatus: &TasksCompletionStatus{},
			},
			Hierarchy: &WorkItemRESTHierarchy{
				Parent: &WorkItemRESTReference{
					ID:           623,
					GlobalID:     "gid://gitlab/WorkItem/623",
					IID:          40,
					Title:        "Fix the login timeout",
					TitleHTML:    "Fix the login timeout",
					State:        "opened",
					WorkItemType: &WorkItemRESTType{ID: 1, Name: "Issue", IconName: "work-item-issue"},
					Reference:    "my-group/my-project#40",
					WebURL:       "https://gitlab.example.com/my-group/my-project/-/work_items/40",
					WebPath:      "/my-group/my-project/-/work_items/40",
					Namespace:    projectNamespace,
				},
				HasParent: true,
			},
			Labels: &WorkItemRESTLabels{
				Labels: []*WorkItemRESTLabel{
					{ID: 1, Title: "bug", Description: "Bug reports", Color: "#FF0000", TextColor: "#FFFFFF"},
				},
			},
			StartAndDueDate: &WorkItemRESTStartAndDueDate{
				DueDate: &dueDate,
				IsFixed: true,
			},
		},
	}
	assert.Equal(t, want, wi)
}

func TestWorkItemsREST_GetWorkItem_SelectedFields(t *testing.T) {
	t.Parallel()

	// GIVEN a work item in a project, where only some fields are requested
	mux, client := setup(t)
	mux.HandleFunc("/api/v4/namespaces/my-group%2Fmy-project/-/work_items/41", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testParam(t, r, "fields", "state,confidential")
		testParam(t, r, "features", "assignees")
		fmt.Fprint(w, `{
			"id": 624, "global_id": "gid://gitlab/WorkItem/624", "iid": 41, "title": "Add a regression test",
			"state": "opened", "confidential": false, "features": {"assignees": []}
		}`)
	})

	// WHEN the work item is requested with typed field and feature names
	wi, _, err := (&workItemsRESTService{client: client}).GetWorkItem("my-group/my-project", 41, &GetWorkItemRESTOptions{
		Fields:   []WorkItemFieldValue{WorkItemFieldState, WorkItemFieldConfidential},
		Features: []WorkItemFeatureValue{WorkItemFeatureAssignees},
	})

	// THEN the requested fields are set, including false and empty values,
	// and the pointer fields that were not requested are nil
	require.NoError(t, err)
	assert.Equal(t, &WorkItemREST{
		ID:           624,
		GlobalID:     "gid://gitlab/WorkItem/624",
		IID:          41,
		Title:        "Add a regression test",
		State:        "opened",
		Confidential: new(false),
		Features:     &WorkItemRESTFeatures{Assignees: []WorkItemRESTUser{}},
	}, wi)
	assert.Nil(t, wi.Hidden)
	assert.Nil(t, wi.UserDiscussionsCount)
	assert.Nil(t, wi.Features.Labels)
}

func TestWorkItemREST_MarshalJSON_OmitsFieldsNotReturned(t *testing.T) {
	t.Parallel()

	// GIVEN a work item decoded from a response with only some fields
	var wi WorkItemREST
	err := json.Unmarshal([]byte(`{
		"id": 624, "global_id": "gid://gitlab/WorkItem/624", "iid": 41, "title": "Add a regression test",
		"state": "opened", "confidential": false, "user_discussions_count": 0,
		"closed_at": null, "features": {"assignees": []}
	}`), &wi)
	require.NoError(t, err)

	// WHEN the work item is encoded as JSON again
	out, err := json.Marshal(wi)
	require.NoError(t, err)

	// THEN only the returned fields are encoded, keeping false, 0 and empty
	// lists, and closed_at is omitted because null decodes to nil
	assert.JSONEq(t, `{
		"id": 624, "global_id": "gid://gitlab/WorkItem/624", "iid": 41, "title": "Add a regression test",
		"state": "opened", "confidential": false, "user_discussions_count": 0,
		"features": {"assignees": []}
	}`, string(out))
}

func TestWorkItemREST_PointerFieldsDistinguishZeroValueFromNotReturned(t *testing.T) {
	t.Parallel()

	// GIVEN a response without the pointer fields, and a response where each
	// pointer field has its zero value. These fields are pointers because
	// false or 0 is a valid answer.
	var notReturned, returned WorkItemREST
	require.NoError(t, json.Unmarshal([]byte(`{"id": 1}`), &notReturned))
	require.NoError(t, json.Unmarshal([]byte(`{
		"id": 1,
		"confidential": false,
		"imported": false,
		"hidden": false,
		"lock_version": 0,
		"user_discussions_count": 0
	}`), &returned))

	// THEN each field is nil when it was not returned
	assert.Nil(t, notReturned.Confidential)
	assert.Nil(t, notReturned.Imported)
	assert.Nil(t, notReturned.Hidden)
	assert.Nil(t, notReturned.LockVersion)
	assert.Nil(t, notReturned.UserDiscussionsCount)

	// AND each field points to its zero value when it was returned
	assert.Equal(t, new(false), returned.Confidential)
	assert.Equal(t, new(false), returned.Imported)
	assert.Equal(t, new(false), returned.Hidden)
	assert.Equal(t, new(int64(0)), returned.LockVersion)
	assert.Equal(t, new(int64(0)), returned.UserDiscussionsCount)
}

func TestWorkItemsREST_GetWorkItem_DefaultFields(t *testing.T) {
	t.Parallel()

	// GIVEN a work item in a group, requested without options
	mux, client := setup(t)
	mux.HandleFunc("/api/v4/namespaces/7/-/work_items/3", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testURL(t, r, "/api/v4/namespaces/7/-/work_items/3")
		fmt.Fprint(w, `{"id": 99, "global_id": "gid://gitlab/WorkItem/99", "iid": 3, "title": "Q1 planning"}`)
	})

	// WHEN the work item is requested by numeric namespace ID
	wi, _, err := (&workItemsRESTService{client: client}).GetWorkItem(7, 3, nil)

	// THEN only the default fields are set
	require.NoError(t, err)
	assert.Equal(t, &WorkItemREST{ID: 99, GlobalID: "gid://gitlab/WorkItem/99", IID: 3, Title: "Q1 planning"}, wi)
}

func TestWorkItemsREST_GetWorkItem_EmptyFeaturesAreNotSent(t *testing.T) {
	t.Parallel()

	// GIVEN a request that selects fields but no features
	mux, client := setup(t)
	mux.HandleFunc("/api/v4/namespaces/7/-/work_items/3", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testParam(t, r, "fields", "state")
		assert.False(t, r.URL.Query().Has("features"), "an empty Features slice must not send a features parameter")
		fmt.Fprint(w, `{"id": 99, "global_id": "gid://gitlab/WorkItem/99", "iid": 3, "title": "Q1 planning", "state": "opened"}`)
	})

	// WHEN Features is an empty, non-nil slice
	_, _, err := (&workItemsRESTService{client: client}).GetWorkItem(7, 3, &GetWorkItemRESTOptions{
		Fields:   []WorkItemFieldValue{WorkItemFieldState},
		Features: []WorkItemFeatureValue{},
	})

	// THEN the request carries fields but no features parameter
	require.NoError(t, err)
}

func TestWorkItemsREST_GetWorkItem_NotFound(t *testing.T) {
	t.Parallel()

	// GIVEN the work items REST API returns 404, as it does when the
	// work_item_rest_api feature flag is disabled
	mux, client := setup(t)
	mux.HandleFunc("/api/v4/namespaces/my-group%2Fmy-project/-/work_items/41", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		w.WriteHeader(http.StatusNotFound)
	})

	// WHEN the work item is requested
	wi, resp, err := (&workItemsRESTService{client: client}).GetWorkItem("my-group/my-project", 41, nil)

	// THEN a 404 error is returned
	require.Error(t, err)
	assert.Nil(t, wi)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
}
