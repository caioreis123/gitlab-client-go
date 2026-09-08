package gitlab

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetWorkItemSavedView(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a GetWorkItemSavedView request for a namespace path and ID
	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		testGraphQLRequestBody(t, r, GraphQLQuery{
			Query: getSavedViewQuery,
			Variables: map[string]any{
				"fullPath": "gitlab-org/gitlab",
				"id":       "gid://gitlab/WorkItems::SavedViews::SavedView/1",
			},
		})

		response := `{
			"data": {
				"namespace": {
					"savedViews": {
						"nodes": [
							{
								"id": "gid://gitlab/WorkItems::SavedViews::SavedView/1",
								"name": "My Views",
								"description": "Nice view",
								"isPrivate": true,
								"subscribed": true,
								"filters": {"assigneeId": "123"},
								"sort": "updated_desc",
								"displaySettings": {"showDescription": true}
							}
						]
					}
				}
			}
		}`
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(response))
	})

	// WHEN GetWorkItemSavedView is called
	view, _, err := client.WorkItemSavedViews.GetWorkItemSavedView("gitlab-org/gitlab", 1)

	// THEN we expect the view to be returned without error and fields correctly populated
	require.NoError(t, err)
	assert.Equal(t, int64(1), view.ID)
	assert.Equal(t, "My Views", view.Name)
	assert.Equal(t, "Nice view", view.Description)
	assert.True(t, view.IsPrivate)
	assert.True(t, view.Subscribed)
	assert.Equal(t, "updated_desc", view.Sort)
	assert.JSONEq(t, `{"assigneeId": "123"}`, string(view.Filters))
	assert.JSONEq(t, `{"showDescription": true}`, string(view.DisplaySettings))
	assert.Equal(t, "gid://gitlab/WorkItems::SavedViews::SavedView/1", view.GID())
}

func TestGetWorkItemSavedViewGraphQLError(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a GetWorkItemSavedView request that returns a top-level GraphQL error
	setupGraphQLHandler(t, mux, func(w http.ResponseWriter, q GraphQLQuery) {
		_, _ = w.Write([]byte(`{"errors": [{"message": "insufficient permissions"}]}`))
	})

	// WHEN GetWorkItemSavedView is called
	view, _, err := client.WorkItemSavedViews.GetWorkItemSavedView("gitlab-org/gitlab", 1)

	// THEN the GraphQL error is surfaced, not swallowed as ErrNotFound
	require.Error(t, err)
	assert.NotEqual(t, ErrNotFound, err)
	assert.Contains(t, err.Error(), "insufficient permissions")
	assert.Nil(t, view)
}

func TestGetWorkItemSavedViewNamespaceNotFound(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a GetWorkItemSavedView request where the namespace does not exist and there are no GraphQL errors
	setupGraphQLHandler(t, mux, func(w http.ResponseWriter, q GraphQLQuery) {
		_, _ = w.Write([]byte(`{"data": {"namespace": null}}`))
	})

	// WHEN GetWorkItemSavedView is called
	view, _, err := client.WorkItemSavedViews.GetWorkItemSavedView("does-not-exist", 1)

	// THEN we still expect ErrNotFound
	require.ErrorIs(t, err, ErrNotFound)
	assert.Nil(t, view)
}

func TestGetWorkItemSavedViewNotFound(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a GetWorkItemSavedView request where the namespace exists but no matching saved view is found
	setupGraphQLHandler(t, mux, func(w http.ResponseWriter, q GraphQLQuery) {
		_, _ = w.Write([]byte(`{"data": {"namespace": {"savedViews": {"nodes": []}}}}`))
	})

	// WHEN GetWorkItemSavedView is called
	view, _, err := client.WorkItemSavedViews.GetWorkItemSavedView("gitlab-org/gitlab", 999)

	// THEN we expect ErrNotFound
	require.ErrorIs(t, err, ErrNotFound)
	assert.Nil(t, view)
}

func TestGetWorkItemSavedViewNullNode(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a GetWorkItemSavedView response whose nodes array contains a null entry
	setupGraphQLHandler(t, mux, func(w http.ResponseWriter, q GraphQLQuery) {
		_, _ = w.Write([]byte(`{"data": {"namespace": {"savedViews": {"nodes": [null]}}}}`))
	})

	// WHEN GetWorkItemSavedView is called
	view, _, err := client.WorkItemSavedViews.GetWorkItemSavedView("gitlab-org/gitlab", 1)

	// THEN we expect ErrNotFound rather than a nil view with a nil error
	require.ErrorIs(t, err, ErrNotFound)
	assert.Nil(t, view)
}

func TestGetWorkItemSavedViewEmptyNamespacePath(t *testing.T) {
	t.Parallel()
	_, client := setup(t)

	// GIVEN an empty namespacePath argument
	// WHEN GetWorkItemSavedView is called
	view, resp, err := client.WorkItemSavedViews.GetWorkItemSavedView("", 1)

	// THEN a clear client-side error is returned without making a request
	require.EqualError(t, err, "namespacePath is required")
	assert.Nil(t, view)
	assert.Nil(t, resp)
}

func TestListWorkItemSavedViews(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a ListWorkItemSavedViews request for a namespace path
	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		testGraphQLRequestBody(t, r, GraphQLQuery{
			Query: listSavedViewsQuery,
			Variables: map[string]any{
				"fullPath": "gitlab-org/gitlab",
				"first":    new(int64(100)),
			},
		})

		response := `{
			"data": {
				"namespace": {
					"savedViews": {
						"nodes": [
							{
								"id": "gid://gitlab/WorkItems::SavedViews::SavedView/1",
								"name": "My Views",
								"description": "Nice view",
								"isPrivate": true,
								"subscribed": true,
								"sort": "updated_desc",
								"displaySettings": {"showDescription": true}
							}
						]
					}
				}
			}
		}`
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(response))
	})

	// WHEN ListWorkItemSavedViews is called
	views, _, err := client.WorkItemSavedViews.ListWorkItemSavedViews("gitlab-org/gitlab", nil)

	// THEN we expect the views to be returned without error and fields correctly populated
	require.NoError(t, err)
	require.Len(t, views, 1)
	assert.Equal(t, int64(1), views[0].ID)
	assert.Equal(t, "My Views", views[0].Name)
	assert.Equal(t, "Nice view", views[0].Description)
	assert.True(t, views[0].IsPrivate)
	assert.True(t, views[0].Subscribed)
	assert.Equal(t, "updated_desc", views[0].Sort)
	assert.Empty(t, views[0].Filters)
	assert.JSONEq(t, `{"showDescription": true}`, string(views[0].DisplaySettings))

	// AND the query itself must never re-request filters (see ListWorkItemSavedViews's doc comment)
	assert.NotContains(t, listSavedViewsQuery, "filters")
}

func TestListWorkItemSavedViewsGraphQLError(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a ListWorkItemSavedViews request that returns a top-level GraphQL error
	setupGraphQLHandler(t, mux, func(w http.ResponseWriter, q GraphQLQuery) {
		_, _ = w.Write([]byte(`{"errors": [{"message": "insufficient permissions"}]}`))
	})

	// WHEN ListWorkItemSavedViews is called
	views, _, err := client.WorkItemSavedViews.ListWorkItemSavedViews("gitlab-org/gitlab", nil)

	// THEN the GraphQL error is surfaced, not swallowed as ErrNotFound
	require.Error(t, err)
	assert.NotEqual(t, ErrNotFound, err)
	assert.Contains(t, err.Error(), "insufficient permissions")
	assert.Nil(t, views)
}

func TestListWorkItemSavedViewsNamespaceNotFound(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a ListWorkItemSavedViews request where the namespace does not exist and there are no GraphQL errors
	setupGraphQLHandler(t, mux, func(w http.ResponseWriter, q GraphQLQuery) {
		_, _ = w.Write([]byte(`{"data": {"namespace": null}}`))
	})

	// WHEN ListWorkItemSavedViews is called
	views, _, err := client.WorkItemSavedViews.ListWorkItemSavedViews("does-not-exist", nil)

	// THEN we still expect ErrNotFound
	require.ErrorIs(t, err, ErrNotFound)
	assert.Nil(t, views)
}

func TestListWorkItemSavedViewsNullNode(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a ListWorkItemSavedViews response whose nodes array contains a null entry
	// alongside a valid one
	setupGraphQLHandler(t, mux, func(w http.ResponseWriter, q GraphQLQuery) {
		response := `{
			"data": {
				"namespace": {
					"savedViews": {
						"nodes": [
							null,
							{
								"id": "gid://gitlab/WorkItems::SavedViews::SavedView/1",
								"name": "My Views",
								"description": "",
								"isPrivate": true,
								"subscribed": true,
								"sort": "TITLE_ASC",
								"displaySettings": {}
							}
						]
					}
				}
			}
		}`
		_, _ = w.Write([]byte(response))
	})

	// WHEN ListWorkItemSavedViews is called
	views, _, err := client.WorkItemSavedViews.ListWorkItemSavedViews("gitlab-org/gitlab", nil)

	// THEN the null node is skipped rather than surfacing as a nil element
	require.NoError(t, err)
	require.Len(t, views, 1)
	assert.Equal(t, "My Views", views[0].Name)
}

func TestListWorkItemSavedViewsCustomFirst(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a ListWorkItemSavedViews request with a caller-specified First
	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		testGraphQLRequestBody(t, r, GraphQLQuery{
			Query: listSavedViewsQuery,
			Variables: map[string]any{
				"fullPath": "gitlab-org/gitlab",
				"first":    new(int64(10)),
			},
		})

		response := `{
			"data": {
				"namespace": {
					"savedViews": {
						"nodes": [],
						"pageInfo": {
							"endCursor": "",
							"hasNextPage": false,
							"startCursor": "",
							"hasPreviousPage": false
						}
					}
				}
			}
		}`
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(response))
	})

	// WHEN ListWorkItemSavedViews is called with First: 10
	_, _, err := client.WorkItemSavedViews.ListWorkItemSavedViews(
		"gitlab-org/gitlab",
		&ListWorkItemSavedViewsOptions{First: new(int64(10))},
	)

	// THEN the caller-specified First overrides the default of 100
	require.NoError(t, err)
}

func TestListWorkItemSavedViewsFirstAndLastTogether(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a ListWorkItemSavedViews request with both First and Last set
	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		testGraphQLRequestBody(t, r, GraphQLQuery{
			Query: listSavedViewsQuery,
			Variables: map[string]any{
				"fullPath": "gitlab-org/gitlab",
				"first":    new(int64(10)),
			},
		})

		response := `{
			"data": {
				"namespace": {
					"savedViews": {
						"nodes": [],
						"pageInfo": {
							"endCursor": "",
							"hasNextPage": false,
							"startCursor": "",
							"hasPreviousPage": false
						}
					}
				}
			}
		}`
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(response))
	})

	// WHEN ListWorkItemSavedViews is called with both First and Last set
	_, _, err := client.WorkItemSavedViews.ListWorkItemSavedViews(
		"gitlab-org/gitlab",
		&ListWorkItemSavedViewsOptions{First: new(int64(10)), Last: new(int64(5))},
	)

	// THEN only "first" is sent to the server, not "last"
	require.NoError(t, err)
}

func TestListWorkItemSavedViewsLastAndBefore(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a ListWorkItemSavedViews request paging backward with Last and Before
	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		testGraphQLRequestBody(t, r, GraphQLQuery{
			Query: listSavedViewsQuery,
			Variables: map[string]any{
				"fullPath": "gitlab-org/gitlab",
				"last":     new(int64(5)),
				"before":   new("cursor-page-2"),
			},
		})

		response := `{
			"data": {
				"namespace": {
					"savedViews": {
						"nodes": [],
						"pageInfo": {
							"endCursor": "",
							"hasNextPage": true,
							"startCursor": "",
							"hasPreviousPage": false
						}
					}
				}
			}
		}`
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(response))
	})

	// WHEN ListWorkItemSavedViews is called with Last and Before, First left unset
	_, _, err := client.WorkItemSavedViews.ListWorkItemSavedViews(
		"gitlab-org/gitlab",
		&ListWorkItemSavedViewsOptions{Last: new(int64(5)), Before: new("cursor-page-2")},
	)

	// THEN "last" is sent and the default First: 100 does not override it
	require.NoError(t, err)
}

func TestListWorkItemSavedViewsAfterCursor(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a ListWorkItemSavedViews request paging to the next page with After
	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		testGraphQLRequestBody(t, r, GraphQLQuery{
			Query: listSavedViewsQuery,
			Variables: map[string]any{
				"fullPath": "gitlab-org/gitlab",
				"first":    new(int64(100)),
				"after":    new("cursor-page-1"),
			},
		})

		response := `{
			"data": {
				"namespace": {
					"savedViews": {
						"nodes": [],
						"pageInfo": {
							"endCursor": "",
							"hasNextPage": false,
							"startCursor": "",
							"hasPreviousPage": true
						}
					}
				}
			}
		}`
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(response))
	})

	// WHEN ListWorkItemSavedViews is called with After set, First left unset
	_, _, err := client.WorkItemSavedViews.ListWorkItemSavedViews(
		"gitlab-org/gitlab",
		&ListWorkItemSavedViewsOptions{After: new("cursor-page-1")},
	)

	// THEN the default First: 100 still applies alongside the caller's After
	require.NoError(t, err)
}

func TestListWorkItemSavedViewsPageInfo(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a ListWorkItemSavedViews response with more pages available
	setupGraphQLHandler(t, mux, func(w http.ResponseWriter, q GraphQLQuery) {
		response := `{
			"data": {
				"namespace": {
					"savedViews": {
						"nodes": [
							{
								"id": "gid://gitlab/WorkItems::SavedViews::SavedView/1",
								"name": "My Views",
								"description": "",
								"isPrivate": true,
								"subscribed": true,
								"sort": "TITLE_ASC",
								"displaySettings": {}
							}
						],
						"pageInfo": {
							"endCursor": "cursor-end",
							"hasNextPage": true,
							"startCursor": "cursor-start",
							"hasPreviousPage": false
						}
					}
				}
			}
		}`
		_, _ = w.Write([]byte(response))
	})

	// WHEN ListWorkItemSavedViews is called
	views, resp, err := client.WorkItemSavedViews.ListWorkItemSavedViews("gitlab-org/gitlab", nil)

	// THEN Response.PageInfo reflects the connection's pagination state
	require.NoError(t, err)
	require.Len(t, views, 1)
	assert.Equal(t, &PageInfo{
		EndCursor:       "cursor-end",
		HasNextPage:     true,
		StartCursor:     "cursor-start",
		HasPreviousPage: false,
	}, resp.PageInfo)
}

func TestListWorkItemSavedViewsEmptyNamespacePath(t *testing.T) {
	t.Parallel()
	_, client := setup(t)

	// GIVEN an empty namespacePath argument
	// WHEN ListWorkItemSavedViews is called
	views, resp, err := client.WorkItemSavedViews.ListWorkItemSavedViews("", nil)

	// THEN a clear client-side error is returned without making a request
	require.EqualError(t, err, "namespacePath is required")
	assert.Nil(t, views)
	assert.Nil(t, resp)
}

func TestCreateWorkItemSavedView(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a CreateWorkItemSavedView request with options
	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		testGraphQLRequestBody(t, r, GraphQLQuery{
			Query: createSavedViewMutation,
			Variables: map[string]any{
				"input": map[string]any{
					"namespacePath":   "gitlab-org/gitlab",
					"name":            "New View",
					"description":     "Desc",
					"isPrivate":       false,
					"filters":         map[string]any{},
					"sort":            "TITLE_ASC",
					"displaySettings": map[string]any{},
				},
			},
		})

		response := `{
			"data": {
				"workItemSavedViewCreate": {
					"savedView": {
						"id": "gid://gitlab/WorkItems::SavedViews::SavedView/2",
						"name": "New View",
						"description": "Desc",
						"isPrivate": false,
						"subscribed": false,
						"filters": {},
						"sort": "TITLE_ASC",
						"displaySettings": {}
					},
					"errors": []
				}
			}
		}`
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(response))
	})

	// WHEN CreateWorkItemSavedView is called
	view, _, err := client.WorkItemSavedViews.CreateWorkItemSavedView(
		"gitlab-org/gitlab",
		&CreateWorkItemSavedViewOptions{
			Name:            "New View",
			Description:     new("Desc"),
			IsPrivate:       new(false),
			Filters:         WorkItemSavedViewFilters{},
			Sort:            "TITLE_ASC",
			DisplaySettings: json.RawMessage(`{}`),
		},
	)

	// THEN we expect the created saved view to be returned without error
	require.NoError(t, err)
	assert.Equal(t, int64(2), view.ID)
	assert.Equal(t, "New View", view.Name)
	assert.Equal(t, "TITLE_ASC", view.Sort)
}

func TestCreateWorkItemSavedViewGraphQLError(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a CreateWorkItemSavedView request that returns a top-level GraphQL error
	setupGraphQLHandler(t, mux, func(w http.ResponseWriter, q GraphQLQuery) {
		_, _ = w.Write([]byte(`{"errors": [{"message": "namespace not found"}]}`))
	})

	// WHEN CreateWorkItemSavedView is called
	view, _, err := client.WorkItemSavedViews.CreateWorkItemSavedView(
		"gitlab-org/gitlab",
		&CreateWorkItemSavedViewOptions{
			Name:            "New View",
			Sort:            "TITLE_ASC",
			Filters:         WorkItemSavedViewFilters{},
			DisplaySettings: json.RawMessage(`{}`),
		},
	)

	// THEN the GraphQL error is surfaced, not swallowed as ErrEmptyResponse
	require.Error(t, err)
	assert.NotEqual(t, ErrEmptyResponse, err)
	assert.Contains(t, err.Error(), "namespace not found")
	assert.Nil(t, view)
}

func TestCreateWorkItemSavedViewMutationError(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a CreateWorkItemSavedView request whose mutation payload reports an error
	setupGraphQLHandler(t, mux, func(w http.ResponseWriter, q GraphQLQuery) {
		response := `{
			"data": {
				"workItemSavedViewCreate": {
					"savedView": null,
					"errors": ["Name has already been taken"]
				}
			}
		}`
		_, _ = w.Write([]byte(response))
	})

	// WHEN CreateWorkItemSavedView is called
	view, _, err := client.WorkItemSavedViews.CreateWorkItemSavedView(
		"gitlab-org/gitlab",
		&CreateWorkItemSavedViewOptions{
			Name:            "New View",
			Sort:            "TITLE_ASC",
			Filters:         WorkItemSavedViewFilters{},
			DisplaySettings: json.RawMessage(`{}`),
		},
	)

	// THEN the mutation-level error message is returned, cleanly joined (not Go slice syntax)
	require.EqualError(t, err, "Name has already been taken")
	assert.Nil(t, view)
}

func TestCreateWorkItemSavedViewNilSavedView(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a CreateWorkItemSavedView response with no errors but a nil savedView
	setupGraphQLHandler(t, mux, func(w http.ResponseWriter, q GraphQLQuery) {
		response := `{
			"data": {
				"workItemSavedViewCreate": {
					"savedView": null,
					"errors": []
				}
			}
		}`
		_, _ = w.Write([]byte(response))
	})

	// WHEN CreateWorkItemSavedView is called
	view, _, err := client.WorkItemSavedViews.CreateWorkItemSavedView(
		"gitlab-org/gitlab",
		&CreateWorkItemSavedViewOptions{
			Name:            "New View",
			Sort:            "TITLE_ASC",
			Filters:         WorkItemSavedViewFilters{},
			DisplaySettings: json.RawMessage(`{}`),
		},
	)

	// THEN ErrEmptyResponse is returned instead of a nil view with no error
	require.ErrorIs(t, err, ErrEmptyResponse)
	assert.Nil(t, view)
}

func TestCreateWorkItemSavedViewWithFiltersAndDisplaySettings(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a CreateWorkItemSavedView request with Filters, DisplaySettings, and IsPrivate: true
	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		testGraphQLRequestBody(t, r, GraphQLQuery{
			Query: createSavedViewMutation,
			Variables: map[string]any{
				"input": map[string]any{
					"namespacePath": "gitlab-org/gitlab",
					"name":          "Filtered View",
					"isPrivate":     true,
					"filters": map[string]any{
						"authorUsername": "alice",
						"labelName":      []any{"bug", "urgent"},
					},
					"sort":            "TITLE_ASC",
					"displaySettings": map[string]any{"showDescription": true},
				},
			},
		})

		response := `{
			"data": {
				"workItemSavedViewCreate": {
					"savedView": {
						"id": "gid://gitlab/WorkItems::SavedViews::SavedView/3",
						"name": "Filtered View",
						"description": "",
						"isPrivate": true,
						"subscribed": false,
						"filters": {"authorUsername": "alice", "labelName": ["bug", "urgent"]},
						"sort": "TITLE_ASC",
						"displaySettings": {"showDescription": true}
					},
					"errors": []
				}
			}
		}`
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(response))
	})

	// WHEN CreateWorkItemSavedView is called with Filters, DisplaySettings, and IsPrivate: true
	view, _, err := client.WorkItemSavedViews.CreateWorkItemSavedView(
		"gitlab-org/gitlab",
		&CreateWorkItemSavedViewOptions{
			Name:      "Filtered View",
			IsPrivate: new(true),
			Filters: WorkItemSavedViewFilters{
				AuthorUsername: new("alice"),
				LabelName:      []string{"bug", "urgent"},
			},
			Sort:            "TITLE_ASC",
			DisplaySettings: json.RawMessage(`{"showDescription": true}`),
		},
	)

	// THEN the created view's Filters and DisplaySettings round-trip correctly
	require.NoError(t, err)
	assert.True(t, view.IsPrivate)
	assert.JSONEq(
		t,
		`{"authorUsername": "alice", "labelName": ["bug", "urgent"]}`,
		string(view.Filters),
	)
	assert.JSONEq(t, `{"showDescription": true}`, string(view.DisplaySettings))
}

func TestCreateWorkItemSavedViewWithNestedFilters(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a CreateWorkItemSavedView request exercising Not, Or, HierarchyFilters,
	// Status, and CustomField, the nested sub-filters of WorkItemSavedViewFilters
	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		testGraphQLRequestBody(t, r, GraphQLQuery{
			Query: createSavedViewMutation,
			Variables: map[string]any{
				"input": map[string]any{
					"namespacePath": "gitlab-org/gitlab",
					"name":          "Nested Filters View",
					"filters": map[string]any{
						"not": map[string]any{
							"labelName": []any{"wontfix"},
						},
						"or": map[string]any{
							"authorUsernames": []any{"alice", "bob"},
						},
						"hierarchyFilters": map[string]any{
							"parentWildcardId": "NONE",
						},
						"status": map[string]any{
							"name": "In progress",
						},
						"customField": []any{
							map[string]any{
								"customFieldId": "gid://gitlab/Issuables::CustomField/1",
								"selectedOptionIds": []any{
									"gid://gitlab/Issuables::CustomFieldSelectOption/1",
								},
							},
						},
					},
					"sort":            "TITLE_ASC",
					"displaySettings": map[string]any{},
				},
			},
		})

		response := `{
			"data": {
				"workItemSavedViewCreate": {
					"savedView": {
						"id": "gid://gitlab/WorkItems::SavedViews::SavedView/4",
						"name": "Nested Filters View",
						"description": "",
						"isPrivate": false,
						"subscribed": false,
						"filters": {},
						"sort": "TITLE_ASC",
						"displaySettings": {}
					},
					"errors": []
				}
			}
		}`
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(response))
	})

	// WHEN CreateWorkItemSavedView is called with nested Not/Or/HierarchyFilters/Status/CustomField
	view, _, err := client.WorkItemSavedViews.CreateWorkItemSavedView(
		"gitlab-org/gitlab",
		&CreateWorkItemSavedViewOptions{
			Name: "Nested Filters View",
			Filters: WorkItemSavedViewFilters{
				Not: &WorkItemSavedViewNegatedFilters{
					LabelName: []string{"wontfix"},
				},
				Or: &WorkItemSavedViewUnionedFilters{
					AuthorUsernames: []string{"alice", "bob"},
				},
				HierarchyFilters: &WorkItemHierarchyFilter{
					ParentWildcardID: new("NONE"),
				},
				Status: &WorkItemStatusFilter{
					Name: new("In progress"),
				},
				CustomField: []WorkItemCustomFieldFilter{
					{
						CustomFieldID: new("gid://gitlab/Issuables::CustomField/1"),
						SelectedOptionIDs: []string{
							"gid://gitlab/Issuables::CustomFieldSelectOption/1",
						},
					},
				},
			},
			Sort:            "TITLE_ASC",
			DisplaySettings: json.RawMessage(`{}`),
		},
	)

	// THEN we expect the created saved view to be returned without error
	require.NoError(t, err)
	assert.Equal(t, "Nested Filters View", view.Name)
}

func TestCreateWorkItemSavedViewNilOptions(t *testing.T) {
	t.Parallel()
	_, client := setup(t)

	// GIVEN a nil options argument
	// WHEN CreateWorkItemSavedView is called
	view, resp, err := client.WorkItemSavedViews.CreateWorkItemSavedView("gitlab-org/gitlab", nil)

	// THEN a clear client-side error is returned without making a request
	require.EqualError(t, err, "opt is required")
	assert.Nil(t, view)
	assert.Nil(t, resp)
}

func TestCreateWorkItemSavedViewEmptyNamespacePath(t *testing.T) {
	t.Parallel()
	_, client := setup(t)

	// GIVEN an empty namespacePath argument
	// WHEN CreateWorkItemSavedView is called
	view, resp, err := client.WorkItemSavedViews.CreateWorkItemSavedView(
		"",
		&CreateWorkItemSavedViewOptions{
			Name:            "New View",
			Sort:            "TITLE_ASC",
			Filters:         WorkItemSavedViewFilters{},
			DisplaySettings: json.RawMessage(`{}`),
		},
	)

	// THEN a clear client-side error is returned without making a request
	require.EqualError(t, err, "namespacePath is required")
	assert.Nil(t, view)
	assert.Nil(t, resp)
}

func TestCreateWorkItemSavedViewMissingName(t *testing.T) {
	t.Parallel()
	_, client := setup(t)

	// GIVEN options with no Name, which the GraphQL server requires
	// WHEN CreateWorkItemSavedView is called
	view, resp, err := client.WorkItemSavedViews.CreateWorkItemSavedView(
		"gitlab-org/gitlab",
		&CreateWorkItemSavedViewOptions{
			Sort:            "TITLE_ASC",
			Filters:         WorkItemSavedViewFilters{},
			DisplaySettings: json.RawMessage(`{}`),
		},
	)

	// THEN a clear client-side error is returned without making a request
	require.EqualError(t, err, "opt.Name is required")
	assert.Nil(t, view)
	assert.Nil(t, resp)
}

func TestCreateWorkItemSavedViewMissingSort(t *testing.T) {
	t.Parallel()
	_, client := setup(t)

	// GIVEN options with no Sort, which the GraphQL server requires
	// WHEN CreateWorkItemSavedView is called
	view, resp, err := client.WorkItemSavedViews.CreateWorkItemSavedView(
		"gitlab-org/gitlab",
		&CreateWorkItemSavedViewOptions{
			Name:            "New View",
			Filters:         WorkItemSavedViewFilters{},
			DisplaySettings: json.RawMessage(`{}`),
		},
	)

	// THEN a clear client-side error is returned without making a request
	require.EqualError(t, err, "opt.Sort is required")
	assert.Nil(t, view)
	assert.Nil(t, resp)
}

func TestCreateWorkItemSavedViewMissingDisplaySettings(t *testing.T) {
	t.Parallel()
	_, client := setup(t)

	// GIVEN options with no DisplaySettings, which the GraphQL server requires
	// WHEN CreateWorkItemSavedView is called
	view, resp, err := client.WorkItemSavedViews.CreateWorkItemSavedView(
		"gitlab-org/gitlab",
		&CreateWorkItemSavedViewOptions{
			Name:    "New View",
			Sort:    "TITLE_ASC",
			Filters: WorkItemSavedViewFilters{},
		},
	)

	// THEN a clear client-side error is returned without making a request
	require.EqualError(t, err, "opt.DisplaySettings is required")
	assert.Nil(t, view)
	assert.Nil(t, resp)
}

func TestCreateWorkItemSavedViewEmptyDisplaySettings(t *testing.T) {
	t.Parallel()
	_, client := setup(t)

	// GIVEN a non-nil but empty DisplaySettings, which is not valid JSON
	// WHEN CreateWorkItemSavedView is called
	view, resp, err := client.WorkItemSavedViews.CreateWorkItemSavedView(
		"gitlab-org/gitlab",
		&CreateWorkItemSavedViewOptions{
			Name:            "New View",
			Sort:            "TITLE_ASC",
			Filters:         WorkItemSavedViewFilters{},
			DisplaySettings: json.RawMessage(""),
		},
	)

	// THEN a clear client-side error is returned without making a request
	require.EqualError(t, err, "opt.DisplaySettings is required")
	assert.Nil(t, view)
	assert.Nil(t, resp)
}

func TestUpdateWorkItemSavedView(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN an UpdateWorkItemSavedView request for an existing view
	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		testGraphQLRequestBody(t, r, GraphQLQuery{
			Query: updateSavedViewMutation,
			Variables: map[string]any{
				"input": map[string]any{
					"id":   "gid://gitlab/WorkItems::SavedViews::SavedView/2",
					"name": "Updated View",
				},
			},
		})

		response := `{
			"data": {
				"workItemSavedViewUpdate": {
					"savedView": {
						"id": "gid://gitlab/WorkItems::SavedViews::SavedView/2",
						"name": "Updated View",
						"description": "Desc",
						"isPrivate": false,
						"subscribed": false,
						"filters": null,
						"sort": "TITLE_ASC",
						"displaySettings": null
					},
					"errors": []
				}
			}
		}`
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(response))
	})

	// WHEN UpdateWorkItemSavedView is called
	view, _, err := client.WorkItemSavedViews.UpdateWorkItemSavedView(
		2,
		&UpdateWorkItemSavedViewOptions{
			Name: new("Updated View"),
		},
	)

	// THEN we expect the updated saved view to be returned
	require.NoError(t, err)
	assert.Equal(t, "Updated View", view.Name)
}

func TestUpdateWorkItemSavedViewGraphQLError(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN an UpdateWorkItemSavedView request that returns a top-level GraphQL error
	setupGraphQLHandler(t, mux, func(w http.ResponseWriter, q GraphQLQuery) {
		_, _ = w.Write([]byte(`{"errors": [{"message": "saved view not found"}]}`))
	})

	// WHEN UpdateWorkItemSavedView is called
	view, _, err := client.WorkItemSavedViews.UpdateWorkItemSavedView(
		2,
		&UpdateWorkItemSavedViewOptions{
			Name: new("Updated View"),
		},
	)

	// THEN the GraphQL error is surfaced, not swallowed as ErrEmptyResponse
	require.Error(t, err)
	assert.NotEqual(t, ErrEmptyResponse, err)
	assert.Contains(t, err.Error(), "saved view not found")
	assert.Nil(t, view)
}

func TestUpdateWorkItemSavedViewMutationError(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN an UpdateWorkItemSavedView request whose mutation payload reports an error
	setupGraphQLHandler(t, mux, func(w http.ResponseWriter, q GraphQLQuery) {
		response := `{
			"data": {
				"workItemSavedViewUpdate": {
					"savedView": null,
					"errors": ["Name has already been taken"]
				}
			}
		}`
		_, _ = w.Write([]byte(response))
	})

	// WHEN UpdateWorkItemSavedView is called
	view, _, err := client.WorkItemSavedViews.UpdateWorkItemSavedView(
		2,
		&UpdateWorkItemSavedViewOptions{
			Name: new("Updated View"),
		},
	)

	// THEN the mutation-level error message is returned, cleanly joined
	require.EqualError(t, err, "Name has already been taken")
	assert.Nil(t, view)
}

func TestUpdateWorkItemSavedViewNilSavedView(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN an UpdateWorkItemSavedView response with no errors but a nil savedView
	setupGraphQLHandler(t, mux, func(w http.ResponseWriter, q GraphQLQuery) {
		response := `{
			"data": {
				"workItemSavedViewUpdate": {
					"savedView": null,
					"errors": []
				}
			}
		}`
		_, _ = w.Write([]byte(response))
	})

	// WHEN UpdateWorkItemSavedView is called
	view, _, err := client.WorkItemSavedViews.UpdateWorkItemSavedView(
		2,
		&UpdateWorkItemSavedViewOptions{
			Name: new("Updated View"),
		},
	)

	// THEN ErrEmptyResponse is returned instead of a nil view with no error
	require.ErrorIs(t, err, ErrEmptyResponse)
	assert.Nil(t, view)
}

func TestUpdateWorkItemSavedViewWithFiltersAndDisplaySettings(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN an UpdateWorkItemSavedView request with Filters, DisplaySettings, and IsPrivate: true
	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		testGraphQLRequestBody(t, r, GraphQLQuery{
			Query: updateSavedViewMutation,
			Variables: map[string]any{
				"input": map[string]any{
					"id":              "gid://gitlab/WorkItems::SavedViews::SavedView/2",
					"isPrivate":       true,
					"filters":         map[string]any{"authorUsername": "bob"},
					"displaySettings": map[string]any{"showDescription": false},
				},
			},
		})

		response := `{
			"data": {
				"workItemSavedViewUpdate": {
					"savedView": {
						"id": "gid://gitlab/WorkItems::SavedViews::SavedView/2",
						"name": "Updated View",
						"description": "",
						"isPrivate": true,
						"subscribed": false,
						"filters": {"authorUsername": "bob"},
						"sort": "TITLE_ASC",
						"displaySettings": {"showDescription": false}
					},
					"errors": []
				}
			}
		}`
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(response))
	})

	// WHEN UpdateWorkItemSavedView is called with Filters, DisplaySettings, and IsPrivate: true
	view, _, err := client.WorkItemSavedViews.UpdateWorkItemSavedView(
		2,
		&UpdateWorkItemSavedViewOptions{
			IsPrivate:       new(true),
			Filters:         &WorkItemSavedViewFilters{AuthorUsername: new("bob")},
			DisplaySettings: json.RawMessage(`{"showDescription": false}`),
		},
	)

	// THEN the updated view's Filters and DisplaySettings round-trip correctly
	require.NoError(t, err)
	assert.True(t, view.IsPrivate)
	assert.JSONEq(t, `{"authorUsername": "bob"}`, string(view.Filters))
	assert.JSONEq(t, `{"showDescription": false}`, string(view.DisplaySettings))
}

func TestUpdateWorkItemSavedViewNilOptions(t *testing.T) {
	t.Parallel()
	_, client := setup(t)

	// GIVEN a nil options argument
	// WHEN UpdateWorkItemSavedView is called
	view, resp, err := client.WorkItemSavedViews.UpdateWorkItemSavedView(2, nil)

	// THEN a clear client-side error is returned without making a request
	require.EqualError(t, err, "opt is required")
	assert.Nil(t, view)
	assert.Nil(t, resp)
}

func TestDeleteWorkItemSavedView(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a DeleteWorkItemSavedView request for an existing view
	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		testGraphQLRequestBody(t, r, GraphQLQuery{
			Query: deleteSavedViewMutation,
			Variables: map[string]any{
				"input": map[string]any{
					"id": "gid://gitlab/WorkItems::SavedViews::SavedView/2",
				},
			},
		})

		response := `{
			"data": {
				"workItemSavedViewDelete": {
					"errors": []
				}
			}
		}`
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(response))
	})

	// WHEN DeleteWorkItemSavedView is called
	_, err := client.WorkItemSavedViews.DeleteWorkItemSavedView(2)

	// THEN we expect no error
	require.NoError(t, err)
}

func TestDeleteWorkItemSavedViewGraphQLError(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a DeleteWorkItemSavedView request that returns a top-level GraphQL error
	setupGraphQLHandler(t, mux, func(w http.ResponseWriter, q GraphQLQuery) {
		_, _ = w.Write([]byte(`{"errors": [{"message": "saved view not found"}]}`))
	})

	// WHEN DeleteWorkItemSavedView is called
	_, err := client.WorkItemSavedViews.DeleteWorkItemSavedView(2)

	// THEN the GraphQL error is surfaced, not swallowed as ErrEmptyResponse
	require.Error(t, err)
	assert.NotEqual(t, ErrEmptyResponse, err)
	assert.Contains(t, err.Error(), "saved view not found")
}

func TestDeleteWorkItemSavedViewMutationError(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a DeleteWorkItemSavedView request whose mutation payload reports an error
	setupGraphQLHandler(t, mux, func(w http.ResponseWriter, q GraphQLQuery) {
		response := `{
			"data": {
				"workItemSavedViewDelete": {
					"errors": ["You don't have permission to delete this saved view"]
				}
			}
		}`
		_, _ = w.Write([]byte(response))
	})

	// WHEN DeleteWorkItemSavedView is called
	_, err := client.WorkItemSavedViews.DeleteWorkItemSavedView(2)

	// THEN the mutation-level error message is returned, cleanly joined
	require.EqualError(t, err, "You don't have permission to delete this saved view")
}

func TestDeleteWorkItemSavedViewNilResponse(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a DeleteWorkItemSavedView response with a nil workItemSavedViewDelete payload
	setupGraphQLHandler(t, mux, func(w http.ResponseWriter, q GraphQLQuery) {
		response := `{
			"data": {
				"workItemSavedViewDelete": null
			}
		}`
		_, _ = w.Write([]byte(response))
	})

	// WHEN DeleteWorkItemSavedView is called
	_, err := client.WorkItemSavedViews.DeleteWorkItemSavedView(2)

	// THEN ErrEmptyResponse is returned instead of a nil error
	require.ErrorIs(t, err, ErrEmptyResponse)
}

func TestSubscribeWorkItemSavedView(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a SubscribeWorkItemSavedView request
	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		testGraphQLRequestBody(t, r, GraphQLQuery{
			Query: subscribeSavedViewMutation,
			Variables: map[string]any{
				"input": map[string]any{
					"id": "gid://gitlab/WorkItems::SavedViews::SavedView/2",
				},
			},
		})

		response := `{
			"data": {
				"workItemSavedViewSubscribe": {
					"savedView": {
						"id": "gid://gitlab/WorkItems::SavedViews::SavedView/2",
						"name": "View",
						"description": "Desc",
						"isPrivate": false,
						"subscribed": true,
						"filters": null,
						"sort": "TITLE_ASC",
						"displaySettings": null
					},
					"errors": []
				}
			}
		}`
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(response))
	})

	// WHEN SubscribeWorkItemSavedView is called
	view, _, err := client.WorkItemSavedViews.SubscribeWorkItemSavedView(2)

	// THEN we expect the view to be returned as subscribed
	require.NoError(t, err)
	assert.True(t, view.Subscribed)
}

func TestSubscribeWorkItemSavedViewGraphQLError(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a SubscribeWorkItemSavedView request that returns a top-level GraphQL error
	setupGraphQLHandler(t, mux, func(w http.ResponseWriter, q GraphQLQuery) {
		_, _ = w.Write([]byte(`{"errors": [{"message": "saved view not found"}]}`))
	})

	// WHEN SubscribeWorkItemSavedView is called
	view, _, err := client.WorkItemSavedViews.SubscribeWorkItemSavedView(2)

	// THEN the GraphQL error is surfaced, not swallowed as ErrEmptyResponse
	require.Error(t, err)
	assert.NotEqual(t, ErrEmptyResponse, err)
	assert.Contains(t, err.Error(), "saved view not found")
	assert.Nil(t, view)
}

func TestSubscribeWorkItemSavedViewMutationError(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a SubscribeWorkItemSavedView request whose mutation payload reports an error
	setupGraphQLHandler(t, mux, func(w http.ResponseWriter, q GraphQLQuery) {
		response := `{
			"data": {
				"workItemSavedViewSubscribe": {
					"savedView": null,
					"errors": ["Already subscribed"]
				}
			}
		}`
		_, _ = w.Write([]byte(response))
	})

	// WHEN SubscribeWorkItemSavedView is called
	view, _, err := client.WorkItemSavedViews.SubscribeWorkItemSavedView(2)

	// THEN the mutation-level error message is returned, cleanly joined
	require.EqualError(t, err, "Already subscribed")
	assert.Nil(t, view)
}

func TestSubscribeWorkItemSavedViewNilSavedView(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a SubscribeWorkItemSavedView response with no errors but a nil savedView
	setupGraphQLHandler(t, mux, func(w http.ResponseWriter, q GraphQLQuery) {
		response := `{
			"data": {
				"workItemSavedViewSubscribe": {
					"savedView": null,
					"errors": []
				}
			}
		}`
		_, _ = w.Write([]byte(response))
	})

	// WHEN SubscribeWorkItemSavedView is called
	view, _, err := client.WorkItemSavedViews.SubscribeWorkItemSavedView(2)

	// THEN ErrEmptyResponse is returned instead of a nil view with no error
	require.ErrorIs(t, err, ErrEmptyResponse)
	assert.Nil(t, view)
}

func TestUnsubscribeWorkItemSavedView(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN an UnsubscribeWorkItemSavedView request
	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		testGraphQLRequestBody(t, r, GraphQLQuery{
			Query: unsubscribeSavedViewMutation,
			Variables: map[string]any{
				"input": map[string]any{
					"id": "gid://gitlab/WorkItems::SavedViews::SavedView/2",
				},
			},
		})

		response := `{
			"data": {
				"workItemSavedViewUnsubscribe": {
					"savedView": {
						"id": "gid://gitlab/WorkItems::SavedViews::SavedView/2",
						"name": "View",
						"description": "Desc",
						"isPrivate": false,
						"subscribed": false,
						"filters": null,
						"sort": "TITLE_ASC",
						"displaySettings": null
					},
					"errors": []
				}
			}
		}`
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(response))
	})

	// WHEN UnsubscribeWorkItemSavedView is called
	view, _, err := client.WorkItemSavedViews.UnsubscribeWorkItemSavedView(2)

	// THEN we expect the view to be returned as unsubscribed
	require.NoError(t, err)
	assert.False(t, view.Subscribed)
}

func TestUnsubscribeWorkItemSavedViewGraphQLError(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN an UnsubscribeWorkItemSavedView request that returns a top-level GraphQL error
	setupGraphQLHandler(t, mux, func(w http.ResponseWriter, q GraphQLQuery) {
		_, _ = w.Write([]byte(`{"errors": [{"message": "saved view not found"}]}`))
	})

	// WHEN UnsubscribeWorkItemSavedView is called
	view, _, err := client.WorkItemSavedViews.UnsubscribeWorkItemSavedView(2)

	// THEN the GraphQL error is surfaced, not swallowed as ErrEmptyResponse
	require.Error(t, err)
	assert.NotEqual(t, ErrEmptyResponse, err)
	assert.Contains(t, err.Error(), "saved view not found")
	assert.Nil(t, view)
}

func TestUnsubscribeWorkItemSavedViewMutationError(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN an UnsubscribeWorkItemSavedView request whose mutation payload reports an error
	setupGraphQLHandler(t, mux, func(w http.ResponseWriter, q GraphQLQuery) {
		response := `{
			"data": {
				"workItemSavedViewUnsubscribe": {
					"savedView": null,
					"errors": ["Not subscribed"]
				}
			}
		}`
		_, _ = w.Write([]byte(response))
	})

	// WHEN UnsubscribeWorkItemSavedView is called
	view, _, err := client.WorkItemSavedViews.UnsubscribeWorkItemSavedView(2)

	// THEN the mutation-level error message is returned, cleanly joined
	require.EqualError(t, err, "Not subscribed")
	assert.Nil(t, view)
}

func TestUnsubscribeWorkItemSavedViewNilSavedView(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN an UnsubscribeWorkItemSavedView response with no errors but a nil savedView
	setupGraphQLHandler(t, mux, func(w http.ResponseWriter, q GraphQLQuery) {
		response := `{
			"data": {
				"workItemSavedViewUnsubscribe": {
					"savedView": null,
					"errors": []
				}
			}
		}`
		_, _ = w.Write([]byte(response))
	})

	// WHEN UnsubscribeWorkItemSavedView is called
	view, _, err := client.WorkItemSavedViews.UnsubscribeWorkItemSavedView(2)

	// THEN ErrEmptyResponse is returned instead of a nil view with no error
	require.ErrorIs(t, err, ErrEmptyResponse)
	assert.Nil(t, view)
}
