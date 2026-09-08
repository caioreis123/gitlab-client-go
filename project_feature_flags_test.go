package gitlab

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestListProjectFeatureFlags(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/333/feature_flags",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodGet)
			mustWriteHTTPResponse(t, w, "testdata/list_project_feature_flags.json")
		})

	actual, _, err := client.ProjectFeatureFlags.ListProjectFeatureFlags(333, &ListProjectFeatureFlagOptions{})
	require.NoError(t, err)

	expected := []*ProjectFeatureFlag{
		{
			Name:        "merge_train",
			Description: "This feature is about merge train",
			Active:      true,
			Version:     "new_version_flag",
			CreatedAt:   new(time.Date(2019, time.November, 4, 8, 13, 51, 0, time.UTC)),
			UpdatedAt:   new(time.Date(2019, time.November, 4, 8, 13, 11, 0, time.UTC)),
			Scopes:      []*ProjectFeatureFlagScope{},
			Strategies: []*ProjectFeatureFlagStrategy{
				{
					ID:   1,
					Name: "userWithId",
					Parameters: &ProjectFeatureFlagStrategyParameter{
						UserIDs: "user1",
					},
					Scopes: []*ProjectFeatureFlagScope{
						{
							ID:               1,
							EnvironmentScope: "production",
						},
					},
				},
			},
		},
		{
			Name:        "new_live_trace",
			Description: "This is a new live trace feature",
			Active:      true,
			Version:     "new_version_flag",
			CreatedAt:   new(time.Date(2019, time.November, 4, 8, 13, 10, 0, time.UTC)),
			UpdatedAt:   new(time.Date(2019, time.November, 4, 8, 13, 10, 0, time.UTC)),
			Scopes:      []*ProjectFeatureFlagScope{},
			Strategies: []*ProjectFeatureFlagStrategy{
				{
					ID:         2,
					Name:       "default",
					Parameters: &ProjectFeatureFlagStrategyParameter{},
					Scopes: []*ProjectFeatureFlagScope{
						{
							ID:               2,
							EnvironmentScope: "staging",
						},
					},
				},
			},
		},
	}

	assert.Len(t, actual, len(expected))
	assert.Equal(t, expected, actual)
}

func TestGetProjectFeatureFlag(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/feature_flags/testing", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		mustWriteHTTPResponse(t, w, "testdata/get_project_feature_flag.json")
	})

	actual, resp, err := client.ProjectFeatureFlags.GetProjectFeatureFlag(1, "testing")
	require.NoError(t, err)
	require.NotNil(t, resp)

	expected := &ProjectFeatureFlag{
		Name:      "awesome_feature",
		Active:    true,
		Version:   "new_version_flag",
		CreatedAt: new(time.Date(2020, time.May, 13, 19, 56, 33, 0, time.UTC)),
		UpdatedAt: new(time.Date(2020, time.May, 13, 19, 56, 33, 0, time.UTC)),
		Scopes:    []*ProjectFeatureFlagScope{},
		Strategies: []*ProjectFeatureFlagStrategy{
			{
				ID:         36,
				Name:       "default",
				Parameters: &ProjectFeatureFlagStrategyParameter{},
				Scopes: []*ProjectFeatureFlagScope{
					{
						ID:               37,
						EnvironmentScope: "production",
					},
				},
			},
			{
				ID:   24,
				Name: "flexibleRollout",
				Parameters: &ProjectFeatureFlagStrategyParameter{
					GroupID:    "default",
					Rollout:    "50",
					Stickiness: "default",
				},
				Scopes: []*ProjectFeatureFlagScope{
					{
						ID:               52,
						EnvironmentScope: "*",
					},
				},
			},
		},
	}

	assert.Equal(t, expected, actual)
}

func TestCreateProjectFeatureFlag(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/feature_flags/testing", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		mustWriteHTTPResponse(t, w, "testdata/create_project_feature_flag.json")
	})

	actual, _, err := client.ProjectFeatureFlags.UpdateProjectFeatureFlag(1, "testing", &UpdateProjectFeatureFlagOptions{})
	require.NoError(t, err)

	expected := &ProjectFeatureFlag{
		Name:      "awesome_feature",
		Active:    true,
		Version:   "new_version_flag",
		CreatedAt: new(time.Date(2020, time.May, 13, 19, 56, 33, 0, time.UTC)),
		UpdatedAt: new(time.Date(2020, time.May, 13, 19, 56, 33, 0, time.UTC)),
		Scopes:    []*ProjectFeatureFlagScope{},
		Strategies: []*ProjectFeatureFlagStrategy{
			{
				ID:         36,
				Name:       "default",
				Parameters: &ProjectFeatureFlagStrategyParameter{},
				Scopes: []*ProjectFeatureFlagScope{
					{
						ID:               37,
						EnvironmentScope: "production",
					},
				},
			},
		},
	}

	assert.Equal(t, expected, actual)
}

func TestCreateProjectFeatureFlag_Strategies(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a project feature flag endpoint expecting strategies
	mux.HandleFunc("/api/v4/projects/1/feature_flags", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		testBodyJSON(t, r, map[string]any{
			"name":    "awesome_feature",
			"version": "new_version_flag",
			"strategies": []any{
				map[string]any{
					"name": "default",
					"scopes": []any{
						map[string]any{
							"environment_scope": "production",
						},
					},
				},
				map[string]any{
					"name":         "gitlabUserList",
					"user_list_id": float64(7),
				},
			},
		})
		mustWriteHTTPResponse(t, w, "testdata/create_project_feature_flag.json")
	})

	// WHEN creating a feature flag with strategies
	opt := &CreateProjectFeatureFlagOptions{
		Name:    new("awesome_feature"),
		Version: new("new_version_flag"),
		Strategies: &[]*CreateFeatureFlagStrategyOptions{
			{
				Name: new("default"),
				Scopes: &[]*CreateProjectFeatureFlagScopeOptions{
					{
						EnvironmentScope: new("production"),
					},
				},
			},
			{
				Name:       new("gitlabUserList"),
				UserListID: new(int64(7)),
			},
		},
	}

	actual, _, err := client.ProjectFeatureFlags.CreateProjectFeatureFlag(1, opt)
	require.NoError(t, err)

	// THEN the created feature flag is returned
	expected := &ProjectFeatureFlag{
		Name:      "awesome_feature",
		Active:    true,
		Version:   "new_version_flag",
		CreatedAt: new(time.Date(2020, time.May, 13, 19, 56, 33, 0, time.UTC)),
		UpdatedAt: new(time.Date(2020, time.May, 13, 19, 56, 33, 0, time.UTC)),
		Scopes:    []*ProjectFeatureFlagScope{},
		Strategies: []*ProjectFeatureFlagStrategy{
			{
				ID:         36,
				Name:       "default",
				Parameters: &ProjectFeatureFlagStrategyParameter{},
				Scopes: []*ProjectFeatureFlagScope{
					{
						ID:               37,
						EnvironmentScope: "production",
					},
				},
			},
		},
	}

	assert.Equal(t, expected, actual)
}

func TestUpdateProjectFeatureFlag(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/feature_flags/testing", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		mustWriteHTTPResponse(t, w, "testdata/update_project_feature_flag.json")
	})

	actual, _, err := client.ProjectFeatureFlags.UpdateProjectFeatureFlag(1, "testing", &UpdateProjectFeatureFlagOptions{})
	require.NoError(t, err)

	expected := &ProjectFeatureFlag{
		Name:      "awesome_feature",
		Active:    true,
		Version:   "new_version_flag",
		CreatedAt: new(time.Date(2020, time.May, 13, 20, 10, 32, 0, time.UTC)),
		UpdatedAt: new(time.Date(2020, time.May, 13, 20, 10, 32, 0, time.UTC)),
		Scopes:    []*ProjectFeatureFlagScope{},
		Strategies: []*ProjectFeatureFlagStrategy{
			{
				ID:   38,
				Name: "gradualRolloutUserId",
				Parameters: &ProjectFeatureFlagStrategyParameter{
					GroupID:    "default",
					Percentage: "25",
				},
				Scopes: []*ProjectFeatureFlagScope{
					{
						ID:               40,
						EnvironmentScope: "staging",
					},
				},
			},
			{
				ID:         37,
				Name:       "default",
				Parameters: &ProjectFeatureFlagStrategyParameter{},
				Scopes: []*ProjectFeatureFlagScope{
					{
						ID:               39,
						EnvironmentScope: "production",
					},
				},
			},
		},
	}

	assert.Equal(t, expected, actual)
}

func TestUpdateProjectFeatureFlag_GitLabUserListAndDestroy(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/feature_flags/testing", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		testBodyJSON(t, r, map[string]any{
			"strategies": []any{
				map[string]any{
					"name":         "gitlabUserList",
					"user_list_id": float64(7),
				},
				map[string]any{
					"id":       float64(38),
					"_destroy": true,
				},
			},
		})
		mustWriteHTTPResponse(t, w, "testdata/update_project_feature_flag_gitlab_user_list.json")
	})

	opt := &UpdateProjectFeatureFlagOptions{
		Strategies: &[]*UpdateFeatureFlagStrategyOptions{
			{
				Name:       new("gitlabUserList"),
				UserListID: new(int64(7)),
			},
			{
				ID:      new(int64(38)),
				Destroy: new(true),
			},
		},
	}

	actual, _, err := client.ProjectFeatureFlags.UpdateProjectFeatureFlag(1, "testing", opt)
	require.NoError(t, err)

	expected := &ProjectFeatureFlag{
		Name:      "awesome_feature",
		Active:    true,
		Version:   "new_version_flag",
		CreatedAt: new(time.Date(2020, time.May, 13, 20, 10, 32, 0, time.UTC)),
		UpdatedAt: new(time.Date(2020, time.May, 13, 20, 10, 32, 0, time.UTC)),
		Scopes:    []*ProjectFeatureFlagScope{},
		Strategies: []*ProjectFeatureFlagStrategy{
			{
				ID:         39,
				Name:       "gitlabUserList",
				Parameters: &ProjectFeatureFlagStrategyParameter{},
				Scopes:     []*ProjectFeatureFlagScope{},
				UserList: &FeatureFlagUserList{
					ID:       7,
					IID:      1,
					Name:     "my_user_list",
					UserXIDs: "user1,user2,user3",
				},
			},
		},
	}

	assert.Equal(t, expected, actual)
}

func TestUpdateProjectFeatureFlag_ScopeDestroy(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/feature_flags/testing", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		testBodyJSON(t, r, map[string]any{
			"strategies": []any{
				map[string]any{
					"id": float64(36),
					"scopes": []any{
						map[string]any{
							"id":       float64(37),
							"_destroy": true,
						},
					},
				},
			},
		})
		mustWriteHTTPResponse(t, w, "testdata/update_project_feature_flag_scope_destroy.json")
	})

	opt := &UpdateProjectFeatureFlagOptions{
		Strategies: &[]*UpdateFeatureFlagStrategyOptions{
			{
				ID: new(int64(36)),
				Scopes: &[]*UpdateProjectFeatureFlagScopeOptions{
					{
						ID:      new(int64(37)),
						Destroy: new(true),
					},
				},
			},
		},
	}

	actual, _, err := client.ProjectFeatureFlags.UpdateProjectFeatureFlag(1, "testing", opt)
	require.NoError(t, err)

	expected := &ProjectFeatureFlag{
		Name:      "awesome_feature",
		Active:    true,
		Version:   "new_version_flag",
		CreatedAt: new(time.Date(2020, time.May, 13, 20, 10, 32, 0, time.UTC)),
		UpdatedAt: new(time.Date(2020, time.May, 13, 20, 10, 32, 0, time.UTC)),
		Scopes:    []*ProjectFeatureFlagScope{},
		Strategies: []*ProjectFeatureFlagStrategy{
			{
				ID:         36,
				Name:       "default",
				Parameters: &ProjectFeatureFlagStrategyParameter{},
				Scopes:     []*ProjectFeatureFlagScope{},
			},
		},
	}

	assert.Equal(t, expected, actual)
}

func TestUpdateProjectFeatureFlag_ScopeCreate(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/feature_flags/testing", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		testBodyJSON(t, r, map[string]any{
			"strategies": []any{
				map[string]any{
					"id": float64(36),
					"scopes": []any{
						map[string]any{
							"environment_scope": "staging",
						},
					},
				},
			},
		})
		mustWriteHTTPResponse(t, w, "testdata/update_project_feature_flag_scope_create.json")
	})

	opt := &UpdateProjectFeatureFlagOptions{
		Strategies: &[]*UpdateFeatureFlagStrategyOptions{
			{
				ID: new(int64(36)),
				Scopes: &[]*UpdateProjectFeatureFlagScopeOptions{
					{
						EnvironmentScope: new("staging"),
					},
				},
			},
		},
	}

	actual, _, err := client.ProjectFeatureFlags.UpdateProjectFeatureFlag(1, "testing", opt)
	require.NoError(t, err)

	expected := &ProjectFeatureFlag{
		Name:      "awesome_feature",
		Active:    true,
		Version:   "new_version_flag",
		CreatedAt: new(time.Date(2020, time.May, 13, 20, 10, 32, 0, time.UTC)),
		UpdatedAt: new(time.Date(2020, time.May, 13, 20, 10, 32, 0, time.UTC)),
		Scopes:    []*ProjectFeatureFlagScope{},
		Strategies: []*ProjectFeatureFlagStrategy{
			{
				ID:         36,
				Name:       "default",
				Parameters: &ProjectFeatureFlagStrategyParameter{},
				Scopes: []*ProjectFeatureFlagScope{
					{
						ID:               41,
						EnvironmentScope: "staging",
					},
				},
			},
		},
	}

	assert.Equal(t, expected, actual)
}

func TestDeleteProjectFeatureFlag(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/feature_flags/testing", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodDelete)
	})

	_, err := client.ProjectFeatureFlags.DeleteProjectFeatureFlag(1, "testing")
	require.NoError(t, err)
}
