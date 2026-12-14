package gitlab

import (
	"bytes"
	"fmt"
	"mime/multipart"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/google/go-querystring/query"
	"github.com/stretchr/testify/assert"
)

func TestListGroups(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodGet)
			fmt.Fprint(w, `[{"id":1},{"id":2}]`)
		})

	groups, _, err := client.Groups.ListGroups(&ListGroupsOptions{})
	require.NoError(t, err)

	want := []*Group{{ID: 1}, {ID: 2}}
	assert.Equal(t, want, groups)
}

func TestListGroups_Filtering(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)

		testParam(t, r, "active", "true")
		testParam(t, r, "archived", "false")
		testParam(t, r, "marked_for_deletion_on", "2023-10-01")

		fmt.Fprint(w, `[{"id":1}]`)
	})

	active := true
	archived := false
	deletionDate := ISOTime(time.Date(2023, time.October, 1, 0, 0, 0, 0, time.UTC))

	opt := &ListGroupsOptions{
		Active:              &active,
		Archived:            &archived,
		MarkedForDeletionOn: &deletionDate,
	}

	groups, _, err := client.Groups.ListGroups(opt)
	require.NoError(t, err)

	want := []*Group{{ID: 1}}
	assert.Equal(t, want, groups)
}

func TestListGroups_CustomAttributesFiltering(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)

		testParam(t, r, "custom_attributes[location]", "Antarctica")
		testParam(t, r, "custom_attributes[role]", "Developer")
		testParam(t, r, "with_custom_attributes", "true")

		fmt.Fprint(w, `[
			{
				"id": 1,
				"custom_attributes": [
					{
						"key": "location",
						"value": "Antarctica"
					},
					{
						"key": "role",
						"value": "Developer"
					}
				]
			}
		]`)
	})

	withCustomAttributes := true
	opt := &ListGroupsOptions{
		WithCustomAttributes: &withCustomAttributes,
		CustomAttributes: CustomAttributesFilter{
			"location": "Antarctica",
			"role":     "Developer",
		},
	}

	groups, _, err := client.Groups.ListGroups(opt)
	require.NoError(t, err)

	want := []*Group{{
		ID: 1,
		CustomAttributes: []*CustomAttribute{
			{Key: "location", Value: "Antarctica"},
			{Key: "role", Value: "Developer"},
		},
	}}
	assert.Equal(t, want, groups)
}

// TestListGroups_CustomAttributesFiltering_Empty ensures that a nil or empty
// CustomAttributesFilter emits no custom_attributes query parameters (the
// omitempty tag is honored before EncodeValues is dispatched).
func TestListGroups_CustomAttributesFiltering_Empty(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)

		for key := range r.URL.Query() {
			assert.NotContains(t, key, "custom_attributes",
				"expected no custom_attributes params, got %q", key)
		}

		fmt.Fprint(w, `[{"id": 1}]`)
	})

	for name, opt := range map[string]*ListGroupsOptions{
		"nil filter":   {CustomAttributes: nil},
		"empty filter": {CustomAttributes: CustomAttributesFilter{}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			groups, _, err := client.Groups.ListGroups(opt)
			require.NoError(t, err)
			assert.Equal(t, []*Group{{ID: 1}}, groups)
		})
	}
}

// TestListSubGroups_CustomAttributesFiltering and its descendant-groups
// counterpart confirm the filter also applies to the ListSubGroupsOptions and
// ListDescendantGroupsOptions aliases of ListGroupsOptions.
func TestListSubGroups_CustomAttributesFiltering(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups/1/subgroups", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testParam(t, r, "custom_attributes[location]", "Antarctica")
		fmt.Fprint(w, `[{"id": 2}]`)
	})

	opt := &ListSubGroupsOptions{
		CustomAttributes: CustomAttributesFilter{"location": "Antarctica"},
	}
	groups, _, err := client.Groups.ListSubGroups(1, opt)
	require.NoError(t, err)
	assert.Equal(t, []*Group{{ID: 2}}, groups)
}

func TestListDescendantGroups_CustomAttributesFiltering(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups/1/descendant_groups", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testParam(t, r, "custom_attributes[location]", "Antarctica")
		fmt.Fprint(w, `[{"id": 2}]`)
	})

	opt := &ListDescendantGroupsOptions{
		CustomAttributes: CustomAttributesFilter{"location": "Antarctica"},
	}
	groups, _, err := client.Groups.ListDescendantGroups(1, opt)
	require.NoError(t, err)
	assert.Equal(t, []*Group{{ID: 2}}, groups)
}

func TestListGroups_Visibility(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)

		testParam(t, r, "visibility", "public")

		fmt.Fprint(w, `[{"id":1}]`)
	})

	opt := &ListGroupsOptions{
		Visibility: new(PublicVisibility),
	}

	groups, _, err := client.Groups.ListGroups(opt)

	require.NoError(t, err)

	want := []*Group{{ID: 1}}
	assert.Equal(t, want, groups)
}

func TestGetGroup(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups/g",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodGet)
			fmt.Fprint(w, `
			{
			"id": 1,
			"name": "g",
			"default_branch": "branch",
			"shared_with_groups": [
				{
				"group_id": 1,
				"group_name": "whiskers delicious",
				"member_role_id": 2
				}
			]
			}
		`)
		})

	group, _, err := client.Groups.GetGroup("g", &GetGroupOptions{})
	require.NoError(t, err)

	// Create the group shares struct to test.
	shares := []SharedWithGroup{
		{
			GroupID:      1,
			GroupName:    "whiskers delicious",
			MemberRoleID: 2,
		},
	}
	want := &Group{ID: 1, Name: "g", DefaultBranch: "branch", SharedWithGroups: shares}

	assert.Equal(t, want, group)
}

func TestGetGroup_FullResponseFields(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a GitLab API that returns a response containing every group field
	// the GitLab Groups API documents.
	mux.HandleFunc("/api/v4/groups/g",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodGet)
			fmt.Fprint(w, `{
				"id": 1,
				"name": "g",
				"organization_id": 7,
				"archived": true,
				"prevent_sharing_groups_outside_hierarchy": true,
				"enabled_git_access_protocol": "all",
				"duo_availability": "default_on",
				"experiment_features_enabled": true,
				"duo_features_enabled": true,
				"lock_duo_features_enabled": true,
				"math_rendering_limits_enabled": true,
				"lock_math_rendering_limits_enabled": true,
				"require_sha_for_merge": true,
				"lock_require_sha_for_merge": true,
				"crm_enabled": true
			}`)
		})

	// WHEN GetGroup is called
	group, _, err := client.Groups.GetGroup("g", &GetGroupOptions{})
	require.NoError(t, err)

	// THEN every newly-exposed field is unmarshaled onto the Group struct.
	want := &Group{
		ID:                                   1,
		Name:                                 "g",
		OrganizationID:                       7,
		Archived:                             true,
		PreventSharingGroupsOutsideHierarchy: true,
		EnabledGitAccessProtocol:             EnabledGitAccessProtocolAll,
		DuoAvailability:                      DuoAvailabilityDefaultOn,
		ExperimentFeaturesEnabled:            true,
		DuoFeaturesEnabled:                   true,
		LockDuoFeaturesEnabled:               true,
		MathRenderingLimitsEnabled:           true,
		LockMathRenderingLimitsEnabled:       true,
		RequireSHAForMerge:                   true,
		LockRequireSHAForMerge:               true,
		CRMEnabled:                           true,
	}
	assert.Equal(t, want, group)
}

func TestListGroups_Statistics(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a GitLab API that returns both the per-group statistics and the
	// root storage statistics of a top-level group.
	mux.HandleFunc("/api/v4/groups",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodGet)
			testParam(t, r, "statistics", "true")
			fmt.Fprint(w, `[{
				"id": 1,
				"statistics": {
					"storage_size": 363,
					"repository_size": 33,
					"wiki_size": 100,
					"lfs_objects_size": 123,
					"job_artifacts_size": 57,
					"pipeline_artifacts_size": 0,
					"packages_size": 0,
					"snippets_size": 50,
					"uploads_size": 0
				},
				"root_storage_statistics": {
					"build_artifacts_size": 57,
					"container_registry_size": 5678,
					"container_registry_size_is_estimated": true,
					"dependency_proxy_size": 1234,
					"lfs_objects_size": 123,
					"packages_size": 0,
					"pipeline_artifacts_size": 0,
					"repository_size": 33,
					"snippets_size": 50,
					"storage_size": 363,
					"uploads_size": 0,
					"wiki_size": 100
				}
			}]`)
		})

	// WHEN ListGroups is called with statistics enabled
	groups, _, err := client.Groups.ListGroups(&ListGroupsOptions{Statistics: new(true)})
	require.NoError(t, err)

	// THEN both statistics objects are unmarshaled onto the Group struct.
	want := []*Group{{
		ID: 1,
		Statistics: &Statistics{
			StorageSize:      363,
			RepositorySize:   33,
			WikiSize:         100,
			LFSObjectsSize:   123,
			JobArtifactsSize: 57,
			SnippetsSize:     50,
		},
		RootStorageStatistics: &RootStorageStatistics{
			BuildArtifactsSize:               57,
			ContainerRegistrySize:            5678,
			ContainerRegistrySizeIsEstimated: true,
			DependencyProxySize:              1234,
			LFSObjectsSize:                   123,
			RepositorySize:                   33,
			SnippetsSize:                     50,
			StorageSize:                      363,
			WikiSize:                         100,
		},
	}}
	assert.Equal(t, want, groups)
}

func TestGetGroupWithFileTemplateId(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups/g",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodGet)
			fmt.Fprint(w, `{"id": 1, "name": "g","file_template_project_id": 12345}`)
		})

	group, _, err := client.Groups.GetGroup("g", &GetGroupOptions{})
	require.NoError(t, err)

	want := &Group{ID: 1, Name: "g", FileTemplateProjectID: 12345}
	assert.Equal(t, want, group)
}

func TestCreateGroup(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodPost)
			fmt.Fprint(w, `{"id": 1, "name": "g", "path": "g"}`)
		})

	opt := &CreateGroupOptions{
		Name: new("g"),
		Path: new("g"),
	}

	group, _, err := client.Groups.CreateGroup(opt, nil)
	require.NoError(t, err)

	want := &Group{ID: 1, Name: "g", Path: "g"}
	assert.Equal(t, want, group)
}

func TestCreateGroup_NilOptions(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodPost)
			fmt.Fprint(w, `{"id": 1}`)
		})

	// GIVEN nil options
	// WHEN creating a group
	group, _, err := client.Groups.CreateGroup(nil)

	// THEN no panic and the request is sent
	require.NoError(t, err)
	assert.Equal(t, &Group{ID: 1}, group)
}

func TestCreateGroup_EmptyAvatar(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodPost)
			assert.NotContains(t, r.Header.Get("Content-Type"), "multipart")
			fmt.Fprint(w, `{"id": 1}`)
		})

	// GIVEN an avatar without image or filename
	opt := &CreateGroupOptions{Name: new("g"), Path: new("g"), Avatar: &GroupAvatar{}}

	// WHEN creating a group
	group, _, err := client.Groups.CreateGroup(opt)

	// THEN no panic and no upload is attempted
	require.NoError(t, err)
	assert.Equal(t, &Group{ID: 1}, group)
}

func TestCreateGroup_FullAttributes(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN every non-deprecated, non-Avatar attribute on CreateGroupOptions.
	// Building once and reusing for both the request-body assertion and the
	// actual call guarantees the test stays in sync with the struct.
	opt := &CreateGroupOptions{
		Name:                            new("g"),
		Path:                            new("g"),
		DefaultBranch:                   new("main"),
		Description:                     new("a description"),
		MembershipLock:                  new(true),
		Visibility:                      new(PrivateVisibility),
		ShareWithGroupLock:              new(true),
		RequireTwoFactorAuth:            new(true),
		TwoFactorGracePeriod:            new(int64(48)),
		ProjectCreationLevel:            new(MaintainerProjectCreation),
		AutoDevopsEnabled:               new(true),
		SubGroupCreationLevel:           new(MaintainerSubGroupCreationLevelValue),
		EmailsEnabled:                   new(true),
		MentionsDisabled:                new(true),
		LFSEnabled:                      new(true),
		DefaultBranchProtectionDefaults: &DefaultBranchProtectionDefaultsOptions{CodeOwnerApprovalRequired: new(true)},
		RequestAccessEnabled:            new(true),
		ParentID:                        new(int64(2)),
		SharedRunnersMinutesLimit:       new(int64(100)),
		ExtraSharedRunnersMinutesLimit:  new(int64(50)),
		WikiAccessLevel:                 new(EnabledAccessControl),
		EnabledGitAccessProtocol:        new(EnabledGitAccessProtocolAll),
		OrganizationID:                  new(int64(7)),
		DuoAvailability:                 new(DuoAvailabilityDefaultOn),
		ExperimentFeaturesEnabled:       new(true),

		UniqueProjectDownloadLimit:                  new(int64(10)),
		UniqueProjectDownloadLimitIntervalInSeconds: new(int64(60)),
		UniqueProjectDownloadLimitAllowlist:         &[]string{"alice"},
		UniqueProjectDownloadLimitAlertlist:         &[]int64{42},
		AutoBanUserOnExcessiveProjectsDownload:      new(true),

		MathRenderingLimitsEnabled: new(true),

		CRMEnabled: new(true),

		WebBasedCommitSigningEnabled: new(true),
		AllowPersonalSnippets:        new(true),
	}

	// AND a GitLab API stub that asserts the request body carries that full
	// payload verbatim.
	mux.HandleFunc("/api/v4/groups",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodPost)
			testBodyJSON(t, r, opt)
			fmt.Fprint(w, `{"id": 1, "name": "g", "path": "g"}`)
		})

	// WHEN CreateGroup is called with that fully populated options struct.
	group, _, err := client.Groups.CreateGroup(opt, nil)
	require.NoError(t, err)

	// THEN the request body validation passes and a group is returned.
	want := &Group{ID: 1, Name: "g", Path: "g"}
	assert.Equal(t, want, group)
}

func TestCreateGroupWithDefaultBranch(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodPost)
			fmt.Fprint(w, `{"id": 1, "name": "g", "path": "g", "default_branch": "branch"}`)
		})

	opt := &CreateGroupOptions{
		Name:          new("g"),
		Path:          new("g"),
		DefaultBranch: new("branch"),
	}

	group, _, err := client.Groups.CreateGroup(opt, nil)
	require.NoError(t, err)

	want := &Group{ID: 1, Name: "g", Path: "g", DefaultBranch: "branch"}
	assert.Equal(t, want, group)
}

func TestCreateGroupDefaultBranchSettings(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodPost)
			testBodyJSON(t, r, &CreateGroupOptions{
				Name: new("g"),
				Path: new("g"),
				DefaultBranchProtectionDefaults: &DefaultBranchProtectionDefaultsOptions{
					AllowedToPush: []*GroupAccessLevel{
						{
							AccessLevel: new(MaintainerPermissions),
						},
					},
					AllowedToMerge: []*GroupAccessLevel{
						{
							AccessLevel: new(MaintainerPermissions),
						},
					},
					CodeOwnerApprovalRequired: new(true),
				},
			})

			fmt.Fprint(w, `
			{
				"id": 1,
				"name": "g",
				"path": "g",
				"default_branch_protection_defaults": {
					"allowed_to_push": [
						{
							"access_level": 40
						}
					],
					"allow_force_push": false,
					"allowed_to_merge": [
						{
							"access_level": 40
						}
					],
					"code_owner_approval_required": true
				}
			}
			`)
		})

	opt := &CreateGroupOptions{
		Name: new("g"),
		Path: new("g"),
		DefaultBranchProtectionDefaults: &DefaultBranchProtectionDefaultsOptions{
			AllowedToPush: []*GroupAccessLevel{
				{
					AccessLevel: new(AccessLevelValue(40)),
				},
			},
			AllowedToMerge: []*GroupAccessLevel{
				{
					AccessLevel: new(AccessLevelValue(40)),
				},
			},
			CodeOwnerApprovalRequired: new(true),
		},
	}

	group, _, err := client.Groups.CreateGroup(opt, nil)
	require.NoError(t, err)

	// Create the group that we want to get back
	want := &Group{
		ID:   1,
		Name: "g",
		Path: "g",
		DefaultBranchProtectionDefaults: &BranchProtectionDefaults{
			AllowedToMerge: []*GroupAccessLevel{
				{
					AccessLevel: new(MaintainerPermissions),
				},
			},
			AllowedToPush: []*GroupAccessLevel{
				{
					AccessLevel: new(MaintainerPermissions),
				},
			},
			CodeOwnerApprovalRequired: true,
		},
	}

	assert.Equal(t, want, group)
}

func TestUpdateGroupDefaultBranchSettingsClearAllowedLists(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups/1",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodPut)
			// Explicitly setting the lists to an empty slice must send an
			// empty JSON array, not omit the field, so callers can clear a
			// previously configured rule rather than leaving it untouched.
			testBodyJSON(t, r, map[string]any{
				"default_branch_protection_defaults": map[string]any{
					"allowed_to_push":  []any{},
					"allowed_to_merge": []any{},
				},
			})

			fmt.Fprint(w, `
			{
				"id": 1,
				"default_branch_protection_defaults": {
					"allowed_to_push": [],
					"allowed_to_merge": []
				}
			}
			`)
		})

	opt := &UpdateGroupOptions{
		DefaultBranchProtectionDefaults: &DefaultBranchProtectionDefaultsOptions{
			AllowedToPush:  []*GroupAccessLevel{},
			AllowedToMerge: []*GroupAccessLevel{},
		},
	}

	group, _, err := client.Groups.UpdateGroup(1, opt)
	require.NoError(t, err)

	want := &Group{
		ID: 1,
		DefaultBranchProtectionDefaults: &BranchProtectionDefaults{
			AllowedToPush:  []*GroupAccessLevel{},
			AllowedToMerge: []*GroupAccessLevel{},
		},
	}

	assert.Equal(t, want, group)
}

func TestTransferGroup(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups/1/projects/2",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodPost)
			fmt.Fprintf(w, `{"id": 1}`)
		})

	group, _, err := client.Groups.TransferGroup(1, 2)
	require.NoError(t, err)

	want := &Group{ID: 1}
	assert.Equal(t, want, group)
}

func TestTransferSubGroup(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups/1/transfer",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodPost)
			fmt.Fprintf(w, `{"id": 1, "parent_id": 2}`)
		})

	opt := &TransferSubGroupOptions{
		GroupID: new(int64(2)),
	}

	group, _, err := client.Groups.TransferSubGroup(1, opt)
	require.NoError(t, err)

	want := &Group{ID: 1, ParentID: 2}
	assert.Equal(t, want, group)
}

func TestDeleteGroup(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups/1",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodDelete)
			w.WriteHeader(http.StatusAccepted)
		})

	resp, err := client.Groups.DeleteGroup(1, nil)
	require.NoError(t, err)

	require.NotNil(t, resp)
	assert.Equal(t, http.StatusAccepted, resp.StatusCode)
}

func TestDeleteGroup_WithPermanentDelete(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups/1",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodDelete)
			w.WriteHeader(http.StatusAccepted)
			testParam(t, r, "permanently_remove", "true")
			testParam(t, r, "full_path", "testPath")
		})

	resp, err := client.Groups.DeleteGroup(1, &DeleteGroupOptions{
		PermanentlyRemove: new(true),
		FullPath:          new("testPath"),
	})
	require.NoError(t, err)

	require.NotNil(t, resp)
	assert.Equal(t, http.StatusAccepted, resp.StatusCode)
}

func TestSearchGroup(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodGet)
			fmt.Fprint(w, `[{"id": 1, "name": "Foobar Group"}]`)
		})

	groups, _, err := client.Groups.SearchGroup("foobar")
	require.NoError(t, err)

	want := []*Group{{ID: 1, Name: "Foobar Group"}}
	assert.Equal(t, want, groups)
}

func TestUpdateGroup(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups/1",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodPut)
			fmt.Fprint(w, `{"id": 1}`)
		})

	group, _, err := client.Groups.UpdateGroup(1, &UpdateGroupOptions{})
	require.NoError(t, err)

	want := &Group{ID: 1}
	assert.Equal(t, want, group)
}

func TestUpdateGroup_NilOptions(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups/1",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodPut)
			fmt.Fprint(w, `{"id": 1}`)
		})

	// GIVEN nil options
	// WHEN updating a group
	group, _, err := client.Groups.UpdateGroup(1, nil)

	// THEN no panic and the request is sent
	require.NoError(t, err)
	assert.Equal(t, &Group{ID: 1}, group)
}

func TestUpdateGroupWithDefaultBranch(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups/1",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodPut)
			fmt.Fprint(w, `{"id": 1, "default_branch": "branch"}`)
		})

	opt := &UpdateGroupOptions{
		DefaultBranch: new("branch"),
	}

	group, _, err := client.Groups.UpdateGroup(1, opt)
	require.NoError(t, err)

	want := &Group{ID: 1, DefaultBranch: "branch"}
	assert.Equal(t, want, group)
}

func TestListGroupProjects(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups/22/projects",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodGet)
			fmt.Fprint(w, `[{"id":1},{"id":2}]`)
		})

	projects, _, err := client.Groups.ListGroupProjects(22,
		&ListGroupProjectsOptions{})
	require.NoError(t, err)

	want := []*Project{{ID: 1}, {ID: 2}}
	assert.Equal(t, want, projects)
}

func TestListGroupProjectsWithActive(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups/22/projects",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodGet)
			testURL(t, r, "/api/v4/groups/22/projects?active=true")
			fmt.Fprint(w, `[{"id":1},{"id":2}]`)
		})

	projects, _, err := client.Groups.ListGroupProjects(22,
		&ListGroupProjectsOptions{Active: new(true)})
	require.NoError(t, err)

	want := []*Project{{ID: 1}, {ID: 2}}
	assert.Equal(t, want, projects)
}

func TestListSubGroups(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups/1/subgroups",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodGet)
			fmt.Fprint(w, `[{"id": 1}, {"id": 2}]`)
		})

	groups, _, err := client.Groups.ListSubGroups(1, &ListSubGroupsOptions{})
	require.NoError(t, err)

	want := []*Group{{ID: 1}, {ID: 2}}
	assert.Equal(t, want, groups)
}

func TestListGroupLDAPLinks(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups/1/ldap_group_links",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodGet)
			fmt.Fprint(w, `[
	{
		"cn":"gitlab_group_example_30",
		"group_access":30,
		"provider":"example_ldap_provider",
		"member_role_id":2
	},
	{
		"cn":"gitlab_group_example_40",
		"group_access":40,
		"provider":"example_ldap_provider"
	}
]`)
		})

	links, resp, err := client.Groups.ListGroupLDAPLinks(1)
	assert.NoError(t, err)
	assert.NotNil(t, resp)

	want := []*LDAPGroupLink{
		{
			CN:           "gitlab_group_example_30",
			GroupAccess:  30,
			Provider:     "example_ldap_provider",
			MemberRoleID: 2,
		},
		{
			CN:          "gitlab_group_example_40",
			GroupAccess: 40,
			Provider:    "example_ldap_provider",
		},
	}
	assert.Equal(t, want, links)
}

func TestAddGroupLDAPLink(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups/1/ldap_group_links",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodPost)
			fmt.Fprint(w, `
{
	"cn":"gitlab_group_example_30",
	"group_access":30,
	"provider":"example_ldap_provider",
	"member_role_id":2
}`)
		})

	opt := &AddGroupLDAPLinkOptions{
		CN:           new("gitlab_group_example_30"),
		GroupAccess:  new(AccessLevelValue(30)),
		Provider:     new("example_ldap_provider"),
		MemberRoleID: new(int64(2)),
	}

	link, resp, err := client.Groups.AddGroupLDAPLink(1, opt)
	assert.NoError(t, err)
	assert.NotNil(t, resp)

	want := &LDAPGroupLink{
		CN:           "gitlab_group_example_30",
		GroupAccess:  30,
		Provider:     "example_ldap_provider",
		MemberRoleID: 2,
	}
	assert.Equal(t, want, link)
}

func TestAddGroupLDAPLinkFilter(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups/1/ldap_group_links",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodPost)
			fmt.Fprint(w, `
{
	"filter":"(memberOf=example_group_dn)",
	"group_access":30,
	"provider":"example_ldap_provider"
}`)
		})

	opt := &AddGroupLDAPLinkOptions{
		Filter:      new("(memberOf=example_group_dn)"),
		GroupAccess: new(AccessLevelValue(30)),
		Provider:    new("example_ldap_provider"),
	}

	link, resp, err := client.Groups.AddGroupLDAPLink(1, opt)
	assert.NoError(t, err)
	assert.NotNil(t, resp)

	want := &LDAPGroupLink{
		Filter:      "(memberOf=example_group_dn)",
		GroupAccess: 30,
		Provider:    "example_ldap_provider",
	}
	assert.Equal(t, want, link)
}

func TestDeleteGroupLDAPLink(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)
	mux.HandleFunc("/api/v4/groups/1/ldap_group_links/gitlab_group_example_30", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodDelete)
		w.WriteHeader(http.StatusAccepted)
	})
	resp, err := client.Groups.DeleteGroupLDAPLink(1, "gitlab_group_example_30")
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestDeleteGroupLDAPLinkWithCNOrFilter(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)
	mux.HandleFunc("/api/v4/groups/1/ldap_group_links", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodDelete)
		w.WriteHeader(http.StatusAccepted)
	})
	opt := &DeleteGroupLDAPLinkWithCNOrFilterOptions{
		CN:       new("gitlab_group_example_30"),
		Provider: new("example_ldap_provider"),
	}

	resp, err := client.Groups.DeleteGroupLDAPLinkWithCNOrFilter(1, opt)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestListGroupSAMLLinks(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups/1/saml_group_links",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodGet)
			fmt.Fprint(w, `[
	{
		"access_level":30,
		"name":"gitlab_group_example_developer"
	},
	{
		"access_level":40,
		"name":"gitlab_group_example_maintainer"
	}
]`)
		})

	links, _, err := client.Groups.ListGroupSAMLLinks(1)
	require.NoError(t, err)

	want := []*SAMLGroupLink{
		{
			AccessLevel: DeveloperPermissions,
			Name:        "gitlab_group_example_developer",
		},
		{
			AccessLevel: MaintainerPermissions,
			Name:        "gitlab_group_example_maintainer",
		},
	}
	assert.Equal(t, want, links)
}

func TestListGroupSAMLLinksCustomRole(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups/1/saml_group_links",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodGet)
			fmt.Fprint(w, `[
	{
		"access_level":30,
		"name":"gitlab_group_example_developer",
		"member_role_id":123
	}
]`)
		})

	links, _, err := client.Groups.ListGroupSAMLLinks(1)
	require.NoError(t, err)

	want := []*SAMLGroupLink{
		{
			AccessLevel:  DeveloperPermissions,
			Name:         "gitlab_group_example_developer",
			MemberRoleID: 123,
		},
	}
	assert.Equal(t, want, links)
}

func TestGetGroupSAMLLink(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups/1/saml_group_links/gitlab_group_example_developer",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodGet)
			fmt.Fprint(w, `
{
	"access_level":30,
	"name":"gitlab_group_example_developer"
}`)
		})

	links, _, err := client.Groups.GetGroupSAMLLink(1, "gitlab_group_example_developer")
	require.NoError(t, err)

	want := &SAMLGroupLink{
		AccessLevel: DeveloperPermissions,
		Name:        "gitlab_group_example_developer",
	}
	assert.Equal(t, want, links)
}

func TestGetGroupSAMLLinkCustomRole(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups/1/saml_group_links/gitlab_group_example_developer",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodGet)
			fmt.Fprint(w, `
{
	"access_level":30,
	"name":"gitlab_group_example_developer",
	"member_role_id":123
}`)
		})

	links, _, err := client.Groups.GetGroupSAMLLink(1, "gitlab_group_example_developer")
	require.NoError(t, err)

	want := &SAMLGroupLink{
		AccessLevel:  DeveloperPermissions,
		Name:         "gitlab_group_example_developer",
		MemberRoleID: 123,
	}
	assert.Equal(t, want, links)
}

func TestAddGroupSAMLLink(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups/1/saml_group_links",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodPost)
			fmt.Fprint(w, `
{
	"access_level":30,
	"name":"gitlab_group_example_developer"
}`)
		})

	opt := &AddGroupSAMLLinkOptions{
		SAMLGroupName: new("gitlab_group_example_developer"),
		AccessLevel:   new(DeveloperPermissions),
	}

	link, _, err := client.Groups.AddGroupSAMLLink(1, opt)
	require.NoError(t, err)

	want := &SAMLGroupLink{
		AccessLevel: DeveloperPermissions,
		Name:        "gitlab_group_example_developer",
	}
	assert.Equal(t, want, link)
}

func TestAddGroupSAMLLinkCustomRole(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups/1/saml_group_links",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodPost)
			fmt.Fprint(w, `
{
	"access_level":30,
	"name":"gitlab_group_example_developer",
	"member_role_id":123
}`)
		})

	opt := &AddGroupSAMLLinkOptions{
		SAMLGroupName: new("gitlab_group_example_developer"),
		AccessLevel:   new(DeveloperPermissions),
		MemberRoleID:  new(int64(123)),
	}

	link, _, err := client.Groups.AddGroupSAMLLink(1, opt)
	require.NoError(t, err)

	want := &SAMLGroupLink{
		AccessLevel:  DeveloperPermissions,
		Name:         "gitlab_group_example_developer",
		MemberRoleID: 123,
	}
	assert.Equal(t, want, link)
}

func TestAddGroupSAMLLinkWithProvider(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups/1/saml_group_links",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodPost)
			fmt.Fprint(w, `
{
    "access_level":30,
    "name":"gitlab_group_example_developer",
    "provider":"example_saml_provider"
}`)
		})

	opt := &AddGroupSAMLLinkOptions{
		SAMLGroupName: new("gitlab_group_example_developer"),
		AccessLevel:   new(DeveloperPermissions),
		Provider:      new("example_saml_provider"),
	}

	link, _, err := client.Groups.AddGroupSAMLLink(1, opt)
	require.NoError(t, err)

	want := &SAMLGroupLink{
		AccessLevel: DeveloperPermissions,
		Name:        "gitlab_group_example_developer",
		Provider:    "example_saml_provider",
	}
	assert.Equal(t, want, link)
}

func TestGroupsService_ListGroupSharedProjects(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups/1/projects/shared", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		testURL(t, r, "/api/v4/groups/1/projects/shared?page=2&per_page=3")
		fmt.Fprint(w, `[
			{
				"id": 1,
				"description": "Foobar project",
				"name": "Foobar",
				"name_with_namespace": "Group / Foobar",
				"path": "foobar",
				"path_with_namespace": "group/foobar",
				"created_at": "2020-01-01T00:00:00.000Z"
			},
			{
				"id": 2,
				"description": "Shared project",
				"name": "Shared",
				"name_with_namespace": "Group / Shared",
				"path": "shared",
				"path_with_namespace": "group/shared",
				"created_at": "2020-01-01T00:00:00.000Z"
			}
		]`)
	})

	opt := &ListGroupSharedProjectsOptions{ListOptions: ListOptions{Page: 2, PerPage: 3}}
	projects, _, err := client.Groups.ListGroupSharedProjects(1, opt)
	require.NoError(t, err)

	want := []*Project{
		{
			ID:                1,
			Description:       "Foobar project",
			Name:              "Foobar",
			NameWithNamespace: "Group / Foobar",
			Path:              "foobar",
			PathWithNamespace: "group/foobar",
			CreatedAt:         new(time.Date(2020, time.January, 1, 0, 0, 0, 0, time.UTC)),
		},
		{
			ID:                2,
			Description:       "Shared project",
			Name:              "Shared",
			NameWithNamespace: "Group / Shared",
			Path:              "shared",
			PathWithNamespace: "group/shared",
			CreatedAt:         new(time.Date(2020, time.January, 1, 0, 0, 0, 0, time.UTC)),
		},
	}
	assert.Equal(t, want, projects)
}

func TestRestoreGroup(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)
	mux.HandleFunc("/api/v4/groups/1/restore",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodPost)
			fmt.Fprint(w, `{"id": 1, "name": "g"}`)
		})

	group, _, err := client.Groups.RestoreGroup(1)
	require.NoError(t, err)
	want := &Group{ID: 1, Name: "g"}
	assert.Equal(t, want, group)
}

func TestShareGroupWithGroup(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups/1/share",
		func(w http.ResponseWriter, r *http.Request) {
			testBodyJSON(t, r, map[string]any{
				"group_id":       float64(1),
				"group_access":   float64(30),
				"member_role_id": float64(1),
			})

			// Return group details
			testMethod(t, r, http.MethodPost)
			fmt.Fprint(w, `{"id": 1, "name": "g"}`)
		})

	group, _, err := client.Groups.ShareGroupWithGroup(1, &ShareGroupWithGroupOptions{
		GroupID:      new(int64(1)),
		GroupAccess:  new(DeveloperPermissions),
		MemberRoleID: new(int64(1)),
	})
	require.NoError(t, err)

	want := &Group{ID: 1, Name: "g"}
	assert.Equal(t, want, group)
}

func TestUnshareGroupFromGroup(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)
	mux.HandleFunc("/api/v4/groups/1/share/2",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodDelete)
			w.WriteHeader(http.StatusNoContent)
		})

	r, err := client.Groups.UnshareGroupFromGroup(1, 2)
	require.NoError(t, err)
	require.NotNil(t, r)
	assert.Equal(t, http.StatusNoContent, r.StatusCode)
}

func TestDeleteGroupSharedProject(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a server that unshares project 2 from group 1
	mux.HandleFunc("/api/v4/groups/1/shared_projects/2", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodDelete)
		w.WriteHeader(http.StatusNoContent)
	})

	// WHEN deleting the shared project
	resp, err := client.Groups.DeleteGroupSharedProject(1, 2)

	// THEN no error is returned
	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.Equal(t, http.StatusNoContent, resp.StatusCode)
}

func TestDeleteGroupSharedProject_InvalidGroupID(t *testing.T) {
	t.Parallel()
	_, client := setup(t)

	// GIVEN an invalid group ID type
	// WHEN deleting the shared project
	resp, err := client.Groups.DeleteGroupSharedProject(1.01, 2)

	// THEN an invalid ID error is returned
	require.ErrorIs(t, err, ErrInvalidIDType)
	assert.Nil(t, resp)
}

func TestDeleteGroupSharedProject_RequestOptionError(t *testing.T) {
	t.Parallel()
	_, client := setup(t)

	// GIVEN a request option that fails
	// WHEN deleting the shared project
	resp, err := client.Groups.DeleteGroupSharedProject(1, 2, errorOption)

	// THEN the error is returned
	require.ErrorIs(t, err, errRequestOptionFunc)
	assert.Nil(t, resp)
}

func TestDeleteGroupSharedProject_NotFound(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a server that does not know the shared project
	mux.HandleFunc("/api/v4/groups/1/shared_projects/3", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodDelete)
		w.WriteHeader(http.StatusNotFound)
	})

	// WHEN deleting the shared project
	resp, err := client.Groups.DeleteGroupSharedProject(1, 3)

	// THEN a 404 error is returned
	require.Error(t, err)
	require.NotNil(t, resp)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
}

func TestUpdateGroupWithIPRestrictionRanges(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)
	const ipRange = "192.168.0.0/24"

	mux.HandleFunc("/api/v4/groups/1",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodPut)
			testBodyJSON(t, r, map[string]any{
				"ip_restriction_ranges": ipRange,
			})

			fmt.Fprintf(w, `{"id": 1, "ip_restriction_ranges" : "%v"}`, ipRange)
		})

	group, _, err := client.Groups.UpdateGroup(1, &UpdateGroupOptions{
		IPRestrictionRanges: new(ipRange),
	})
	require.NoError(t, err)

	want := &Group{ID: 1, IPRestrictionRanges: ipRange}
	assert.Equal(t, want, group)
}

func TestGetGroupWithEmailsEnabled(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups/1",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodGet)

			// Modified from https://docs.gitlab.com/api/groups/#details-of-a-group
			fmt.Fprint(w, `
			{
				"id": 1,
				"name": "test",
				"path": "test",
				"emails_enabled": true,
				"description": "Aliquid qui quis dignissimos distinctio ut commodi voluptas est.",
				"visibility": "public",
				"avatar_url": null,
				"web_url": "https://gitlab.example.com/groups/test",
				"request_access_enabled": false,
				"repository_storage": "default",
				"full_name": "test",
				"full_path": "test",
				"runners_token": "ba324ca7b1c77fc20bb9",
				"file_template_project_id": 1,
				"parent_id": null,
				"enabled_git_access_protocol": "all",
				"created_at": "2020-01-15T12:36:29.590Z",
				"prevent_sharing_groups_outside_hierarchy": false,
				"ip_restriction_ranges": null,
				"math_rendering_limits_enabled": true,
				"lock_math_rendering_limits_enabled": false
			  }`)
		})

	group, _, err := client.Groups.GetGroup(1, &GetGroupOptions{})
	require.NoError(t, err)

	assert.True(t, group.EmailsEnabled)
}

func TestCreateGroupWithEmailsEnabled(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodPost)
			testBodyJSON(t, r, map[string]bool{"emails_enabled": true})
			// Response is tested via the "GET" test, only test the actual request here.
			fmt.Fprint(w, `
			{}`)
		})

	_, _, err := client.Groups.CreateGroup(&CreateGroupOptions{EmailsEnabled: new(true)})
	require.NoError(t, err)
}

func TestUpdateGroupWithEmailsEnabled(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups/1",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodPut)
			testBodyJSON(t, r, map[string]bool{"emails_enabled": true})
			// Response is tested via the "GET" test, only test the actual request here.
			fmt.Fprint(w, `
			{}`)
		})

	_, _, err := client.Groups.UpdateGroup(1, &UpdateGroupOptions{EmailsEnabled: new(true)})
	require.NoError(t, err)
}

func TestGetGroupPushRules(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups/1/push_rule", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `{
			"id": 1,
			"commit_message_regex": "Fixes \\d+\\..*",
			"commit_message_negative_regex": "ssh\\:\\/\\/",
			"branch_name_regex": "(feat|fix)\\/*",
			"deny_delete_tag": false,
			"member_check": false,
			"prevent_secrets": false,
			"author_email_regex": "@company.com$",
			"file_name_regex": "(jar|exe)$",
			"max_file_size": 5,
			"commit_committer_check": false,
			"commit_committer_name_check": false,
			"reject_unsigned_commits": false,
			"reject_non_dco_commits": false
		  }`)
	})

	rule, _, err := client.Groups.GetGroupPushRules(1)
	require.NoError(t, err)

	want := &GroupPushRules{
		ID:                         1,
		CommitMessageRegex:         "Fixes \\d+\\..*",
		CommitMessageNegativeRegex: "ssh\\:\\/\\/",
		BranchNameRegex:            "(feat|fix)\\/*",
		DenyDeleteTag:              false,
		MemberCheck:                false,
		PreventSecrets:             false,
		AuthorEmailRegex:           "@company.com$",
		FileNameRegex:              "(jar|exe)$",
		MaxFileSize:                5,
		CommitCommitterCheck:       false,
		CommitCommitterNameCheck:   false,
		RejectUnsignedCommits:      false,
		RejectNonDCOCommits:        false,
	}

	assert.Equal(t, want, rule)
}

func TestAddGroupPushRules(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups/1/push_rule", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		fmt.Fprint(w, `{
			"id": 1,
			"commit_message_regex": "Fixes \\d+\\..*",
			"commit_message_negative_regex": "ssh\\:\\/\\/",
			"branch_name_regex": "(feat|fix)\\/*",
			"deny_delete_tag": false,
			"member_check": false,
			"prevent_secrets": false,
			"author_email_regex": "@company.com$",
			"file_name_regex": "(jar|exe)$",
			"max_file_size": 5,
			"commit_committer_check": false,
			"commit_committer_name_check": false,
			"reject_unsigned_commits": false,
			"reject_non_dco_commits": false
		  }`)
	})

	opt := &AddGroupPushRuleOptions{
		CommitMessageRegex:         new("Fixes \\d+\\..*"),
		CommitMessageNegativeRegex: new("ssh\\:\\/\\/"),
		BranchNameRegex:            new("(feat|fix)\\/*"),
		DenyDeleteTag:              new(false),
		MemberCheck:                new(false),
		PreventSecrets:             new(false),
		AuthorEmailRegex:           new("@company.com$"),
		FileNameRegex:              new("(jar|exe)$"),
		MaxFileSize:                new(int64(5)),
		CommitCommitterCheck:       new(false),
		CommitCommitterNameCheck:   new(false),
		RejectUnsignedCommits:      new(false),
		RejectNonDCOCommits:        new(false),
	}

	rule, _, err := client.Groups.AddGroupPushRule(1, opt)
	require.NoError(t, err)

	want := &GroupPushRules{
		ID:                         1,
		CommitMessageRegex:         "Fixes \\d+\\..*",
		CommitMessageNegativeRegex: "ssh\\:\\/\\/",
		BranchNameRegex:            "(feat|fix)\\/*",
		DenyDeleteTag:              false,
		MemberCheck:                false,
		PreventSecrets:             false,
		AuthorEmailRegex:           "@company.com$",
		FileNameRegex:              "(jar|exe)$",
		MaxFileSize:                5,
		CommitCommitterCheck:       false,
		CommitCommitterNameCheck:   false,
		RejectUnsignedCommits:      false,
		RejectNonDCOCommits:        false,
	}

	assert.Equal(t, want, rule)
}

func TestEditGroupPushRules(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups/1/push_rule", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		fmt.Fprint(w, `{
			"id": 1,
			"commit_message_regex": "Fixes \\d+\\..*",
			"commit_message_negative_regex": "ssh\\:\\/\\/",
			"branch_name_regex": "(feat|fix)\\/*",
			"deny_delete_tag": false,
			"member_check": false,
			"prevent_secrets": false,
			"author_email_regex": "@company.com$",
			"file_name_regex": "(jar|exe)$",
			"max_file_size": 5,
			"commit_committer_check": false,
			"commit_committer_name_check": false,
			"reject_unsigned_commits": false,
			"reject_non_dco_commits": false
		  }`)
	})

	opt := &EditGroupPushRuleOptions{
		CommitMessageRegex:         new("Fixes \\d+\\..*"),
		CommitMessageNegativeRegex: new("ssh\\:\\/\\/"),
		BranchNameRegex:            new("(feat|fix)\\/*"),
		DenyDeleteTag:              new(false),
		MemberCheck:                new(false),
		PreventSecrets:             new(false),
		AuthorEmailRegex:           new("@company.com$"),
		FileNameRegex:              new("(jar|exe)$"),
		MaxFileSize:                new(int64(5)),
		CommitCommitterCheck:       new(false),
		CommitCommitterNameCheck:   new(false),
		RejectUnsignedCommits:      new(false),
		RejectNonDCOCommits:        new(false),
	}

	rule, _, err := client.Groups.EditGroupPushRule(1, opt)
	require.NoError(t, err)

	want := &GroupPushRules{
		ID:                         1,
		CommitMessageRegex:         "Fixes \\d+\\..*",
		CommitMessageNegativeRegex: "ssh\\:\\/\\/",
		BranchNameRegex:            "(feat|fix)\\/*",
		DenyDeleteTag:              false,
		MemberCheck:                false,
		PreventSecrets:             false,
		AuthorEmailRegex:           "@company.com$",
		FileNameRegex:              "(jar|exe)$",
		MaxFileSize:                5,
		CommitCommitterCheck:       false,
		CommitCommitterNameCheck:   false,
		RejectUnsignedCommits:      false,
		RejectNonDCOCommits:        false,
	}

	assert.Equal(t, want, rule)
}

func TestUpdateGroupWithAllowedEmailDomainsList(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)
	const domain = "example.com"

	mux.HandleFunc("/api/v4/groups/1",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodPut)
			testBodyJSON(t, r, map[string]string{"allowed_email_domains_list": domain})

			fmt.Fprintf(w, `{"id": 1, "allowed_email_domains_list" : "%v"}`, domain)
		})

	group, _, err := client.Groups.UpdateGroup(1, &UpdateGroupOptions{
		AllowedEmailDomainsList: new(domain),
	})
	require.NoError(t, err)

	want := &Group{ID: 1, AllowedEmailDomainsList: domain}
	assert.Equal(t, want, group)
}

func TestUpdateGroupWithDuoAvailabilityAlwaysOn(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups/1",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodPut)
			testBodyJSON(t, r, map[string]string{"duo_availability": "always_on"})
			fmt.Fprint(w, `{}`)
		})

	_, _, err := client.Groups.UpdateGroup(1, &UpdateGroupOptions{
		DuoAvailability: new(DuoAvailabilityAlwaysOn),
	})
	require.NoError(t, err)
}

func TestCreateGroup_DuoRemoteFlowsAndAISettings(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodPost)
			testBodyJSON(t, r, map[string]any{
				"name":                          "g",
				"path":                          "g",
				"duo_remote_flows_availability": false,
				"ai_settings_attributes": map[string]any{
					"duo_agent_platform_enabled":        true,
					"prompt_injection_protection_level": "interrupt",
					"minimum_access_level_execute":      float64(30),
				},
			})
			fmt.Fprint(w, `{"id": 1}`)
		})

	_, _, err := client.Groups.CreateGroup(&CreateGroupOptions{
		Name:                       new("g"),
		Path:                       new("g"),
		DuoRemoteFlowsAvailability: new(false),
		AISettingsAttributes: &GroupAISettingsAttributesOptions{
			DuoAgentPlatformEnabled:        new(true),
			PromptInjectionProtectionLevel: new(PromptInjectionProtectionLevelInterrupt),
			MinimumAccessLevelExecute:      new(DeveloperPermissions),
		},
	})
	require.NoError(t, err)
}

func TestUpdateGroup_SettingsAndLocks(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups/1",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodPut)
			testBodyJSON(t, r, map[string]any{
				"built_in_project_templates_enabled":        true,
				"lock_built_in_project_templates_enabled":   true,
				"service_access_tokens_expiration_enforced": false,
				"duo_remote_flows_availability":             true,
				"require_sha_for_merge":                     true,
				"lock_require_sha_for_merge":                false,
				"ai_audit_events_storage_enabled":           true,
				"lock_ai_audit_events_storage_enabled":      true,
				"ai_governance_enabled":                     true,
				"lock_ai_governance_enabled":                false,
			})
			fmt.Fprint(w, `{"id": 1}`)
		})

	_, _, err := client.Groups.UpdateGroup(1, &UpdateGroupOptions{
		BuiltInProjectTemplatesEnabled:        new(true),
		LockBuiltInProjectTemplatesEnabled:    new(true),
		ServiceAccessTokensExpirationEnforced: new(false),
		DuoRemoteFlowsAvailability:            new(true),
		RequireSHAForMerge:                    new(true),
		LockRequireSHAForMerge:                new(false),
		AIAuditEventsStorageEnabled:           new(true),
		LockAIAuditEventsStorageEnabled:       new(true),
		AIGovernanceEnabled:                   new(true),
		LockAIGovernanceEnabled:               new(false),
	})
	require.NoError(t, err)
}

func TestUpdateGroup_AISettingsAttributes(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups/1",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodPut)
			testBodyJSON(t, r, map[string]any{
				"ai_settings_attributes": map[string]any{
					"ai_catalog_restricted_to_group_hierarchy": true,
					"ai_usage_data_collection_enabled":         false,
					"allow_all_unix_sockets":                   false,
					"allow_project_extension":                  true,
					"duo_agent_platform_enabled":               true,
					"duo_workflow_file_attachments_enabled":    true,
					"duo_workflow_mcp_enabled":                 true,
					"foundational_agents_default_enabled":      false,
					"include_recommended_allowed":              true,
					"prompt_injection_protection_level":        "log_only",
					"require_sandbox":                          true,
					"web_search_enabled":                       false,
					"minimum_access_level_enable_on_projects":  float64(40),
					"minimum_access_level_execute":             float64(10),
					"minimum_access_level_execute_async":       float64(30),
					"minimum_access_level_manage":              float64(50),
				},
			})
			fmt.Fprint(w, `{"id": 1}`)
		})

	_, _, err := client.Groups.UpdateGroup(1, &UpdateGroupOptions{
		AISettingsAttributes: &GroupAISettingsAttributesOptions{
			AICatalogRestrictedToGroupHierarchy: new(true),
			AIUsageDataCollectionEnabled:        new(false),
			AllowAllUnixSockets:                 new(false),
			AllowProjectExtension:               new(true),
			DuoAgentPlatformEnabled:             new(true),
			DuoWorkflowFileAttachmentsEnabled:   new(true),
			DuoWorkflowMCPEnabled:               new(true),
			FoundationalAgentsDefaultEnabled:    new(false),
			IncludeRecommendedAllowed:           new(true),
			PromptInjectionProtectionLevel:      new(PromptInjectionProtectionLevelLogOnly),
			RequireSandbox:                      new(true),
			WebSearchEnabled:                    new(false),
			MinimumAccessLevelEnableOnProjects:  new(MaintainerPermissions),
			MinimumAccessLevelExecute:           new(GuestPermissions),
			MinimumAccessLevelExecuteAsync:      new(DeveloperPermissions),
			MinimumAccessLevelManage:            new(OwnerPermissions),
		},
	})
	require.NoError(t, err)
}

func TestUpdateGroup_AISettingsAttributesWithAvatar(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups/1",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodPut)
			testFormBody(t, r, "duo_remote_flows_availability", "true")
			testFormBody(t, r, "ai_settings_attributes[duo_workflow_mcp_enabled]", "false")
			testFormBody(t, r, "ai_settings_attributes[prompt_injection_protection_level]", "no_checks")
			testFormBody(t, r, "ai_settings_attributes[minimum_access_level_manage]", "40")
			fmt.Fprint(w, `{"id": 1}`)
		})

	_, _, err := client.Groups.UpdateGroup(1, &UpdateGroupOptions{
		Avatar:                     &GroupAvatar{Image: new(bytes.Buffer), Filename: "avatar.png"},
		DuoRemoteFlowsAvailability: new(true),
		AISettingsAttributes: &GroupAISettingsAttributesOptions{
			DuoWorkflowMCPEnabled:          new(false),
			PromptInjectionProtectionLevel: new(PromptInjectionProtectionLevelNoChecks),
			MinimumAccessLevelManage:       new(MaintainerPermissions),
		},
	})
	require.NoError(t, err)
}

func TestCreateGroupDefaultBranchSettingsWithAvatar(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodPost)

			testFormBody(t, r, "name", "g")
			testFormBody(t, r, "path", "g")
			testFormBody(t, r, "default_branch_protection_defaults[allowed_to_push][][access_level]", "40")
			testFormBody(t, r, "default_branch_protection_defaults[allowed_to_merge][][access_level]", "40")
			testFormBody(
				t,
				r,
				"default_branch_protection_defaults[code_owner_approval_required]",
				"true",
			)

			fmt.Fprint(w, `
			{
				"id": 1,
				"name": "g",
				"path": "g",
				"default_branch_protection_defaults": {
					"allowed_to_push": [
						{
							"access_level": 40
						}
					],
					"allow_force_push": false,
					"allowed_to_merge": [
						{
							"access_level": 40
						}
					],
					"code_owner_approval_required": true
				},
				"avatar_url":"http://localhost/uploads/-/system/group/avatar/999/avatar.png"
			}
			`)
		})

	avatar := new(bytes.Buffer)
	groupAvatar := &GroupAvatar{
		Image:    avatar,
		Filename: "avatar.png",
	}
	opt := &CreateGroupOptions{
		Name:   new("g"),
		Path:   new("g"),
		Avatar: groupAvatar,
		DefaultBranchProtectionDefaults: &DefaultBranchProtectionDefaultsOptions{
			AllowedToPush: []*GroupAccessLevel{
				{
					AccessLevel: new(AccessLevelValue(40)),
				},
			},
			AllowedToMerge: []*GroupAccessLevel{
				{
					AccessLevel: new(AccessLevelValue(40)),
				},
			},
			CodeOwnerApprovalRequired: new(true),
		},
	}

	var _ query.Encoder = &DefaultBranchProtectionDefaultsOptions{}

	group, _, err := client.Groups.CreateGroup(opt, nil)
	require.NoError(t, err)

	// Create the group that we want to get back
	want := &Group{
		ID:        1,
		Name:      "g",
		Path:      "g",
		AvatarURL: "http://localhost/uploads/-/system/group/avatar/999/avatar.png",
		DefaultBranchProtectionDefaults: &BranchProtectionDefaults{
			AllowedToMerge: []*GroupAccessLevel{
				{
					AccessLevel: new(MaintainerPermissions),
				},
			},
			AllowedToPush: []*GroupAccessLevel{
				{
					AccessLevel: new(MaintainerPermissions),
				},
			},
			CodeOwnerApprovalRequired: true,
		},
	}

	assert.Equal(t, want, group)
}

// Test to ensure an error occurs when providing an avatar and multiple
// allowed to push / allowed to merge access levels during group creation
func TestCreateGroupMultipleDefaultBranchSettingsWithAvatarShouldError(t *testing.T) {
	t.Parallel()
	_, client := setup(t)

	avatar := new(bytes.Buffer)
	groupAvatar := &GroupAvatar{
		Image:    avatar,
		Filename: "avatar.png",
	}
	opt := &CreateGroupOptions{
		Name:   new("g"),
		Path:   new("g"),
		Avatar: groupAvatar,
		DefaultBranchProtectionDefaults: &DefaultBranchProtectionDefaultsOptions{
			AllowedToPush: []*GroupAccessLevel{
				{
					AccessLevel: new(AccessLevelValue(40)),
				},
				{
					AccessLevel: new(AccessLevelValue(30)),
				},
			},
			AllowedToMerge: []*GroupAccessLevel{
				{
					AccessLevel: new(AccessLevelValue(40)),
				},
				{
					AccessLevel: new(AccessLevelValue(30)),
				},
			},
		},
	}

	var _ query.Encoder = &DefaultBranchProtectionDefaultsOptions{}

	group, _, err := client.Groups.CreateGroup(opt, nil)
	assert.Error(t, err)
	assert.Equal(t, "multiple access levels for allowed_to_merge or allowed_to_push are not permitted when an Avatar is also specified as it will result in unexpected behavior", err.Error())
	assert.Nil(t, group)
}

// Test to ensure an error occurs when providing an avatar and multiple
// allowed to push / allowed to merge access levels during group update
func TestUpdateGroupMultipleDefaultBranchSettingsWithAvatarShouldError(t *testing.T) {
	t.Parallel()
	_, client := setup(t)

	avatar := new(bytes.Buffer)
	groupAvatar := &GroupAvatar{
		Image:    avatar,
		Filename: "avatar.png",
	}
	opt := &UpdateGroupOptions{
		Name:   new("g"),
		Path:   new("g"),
		Avatar: groupAvatar,
		DefaultBranchProtectionDefaults: &DefaultBranchProtectionDefaultsOptions{
			AllowedToPush: []*GroupAccessLevel{
				{
					AccessLevel: new(AccessLevelValue(40)),
				},
				{
					AccessLevel: new(AccessLevelValue(30)),
				},
			},
			AllowedToMerge: []*GroupAccessLevel{
				{
					AccessLevel: new(AccessLevelValue(40)),
				},
				{
					AccessLevel: new(AccessLevelValue(30)),
				},
			},
		},
	}

	var _ query.Encoder = &DefaultBranchProtectionDefaultsOptions{}

	group, _, err := client.Groups.UpdateGroup(1, opt)
	assert.Error(t, err)
	assert.Equal(t, "multiple access levels for allowed_to_merge or allowed_to_push are not permitted when an Avatar is also specified as it will result in unexpected behavior", err.Error())
	assert.Nil(t, group)
}

func TestCreateGroupWithAvatar(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodPost)

			testFormBody(t, r, "name", "g")
			testFormBody(t, r, "path", "g")

			fmt.Fprint(w, `
			{
				"id": 1,
				"name": "g",
				"path": "g",
				"avatar_url":"http://localhost/uploads/-/system/group/avatar/999/avatar.png"
			}
			`)
		})

	avatar := new(bytes.Buffer)
	groupAvatar := &GroupAvatar{
		Image:    avatar,
		Filename: "avatar.png",
	}
	opt := &CreateGroupOptions{
		Name:   new("g"),
		Path:   new("g"),
		Avatar: groupAvatar,
	}

	group, _, err := client.Groups.CreateGroup(opt, nil)
	require.NoError(t, err)

	// Create the group that we want to get back
	want := &Group{
		ID:        1,
		Name:      "g",
		Path:      "g",
		AvatarURL: "http://localhost/uploads/-/system/group/avatar/999/avatar.png",
	}

	assert.Equal(t, want, group)
}

func TestGroup_MergeSettings(t *testing.T) {
	t.Parallel()

	// Test GetGroup with merge settings
	t.Run("GetGroup includes merge settings", func(t *testing.T) {
		t.Parallel()

		mux, client := setup(t) // Create a new mux for each subtest

		mux.HandleFunc("/api/v4/groups/1", func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodGet)
			fmt.Fprint(w, `{
				"id": 1,
				"name": "Test Group",
				"path": "test-group",
				"only_allow_merge_if_pipeline_succeeds": true,
				"allow_merge_on_skipped_pipeline": false,
				"only_allow_merge_if_all_discussions_are_resolved": true
			}`)
		})

		group, _, err := client.Groups.GetGroup(1, nil)
		require.NoError(t, err)

		assert.True(t, group.OnlyAllowMergeIfPipelineSucceeds)
		assert.False(t, group.AllowMergeOnSkippedPipeline)
		assert.True(t, group.OnlyAllowMergeIfAllDiscussionsAreResolved)
	})

	// Test UpdateGroup with merge settings
	t.Run("UpdateGroup with merge settings", func(t *testing.T) {
		t.Parallel()

		mux, client := setup(t) // Create a new mux for each subtest

		mux.HandleFunc("/api/v4/groups/1", func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodPut)

			testBodyJSON(t, r, map[string]bool{
				"only_allow_merge_if_pipeline_succeeds":            false,
				"allow_merge_on_skipped_pipeline":                  true,
				"only_allow_merge_if_all_discussions_are_resolved": false,
			})

			fmt.Fprint(w, `{
				"id": 1,
				"name": "Updated Group",
				"path": "updated-group",
				"only_allow_merge_if_pipeline_succeeds": false,
				"allow_merge_on_skipped_pipeline": true,
				"only_allow_merge_if_all_discussions_are_resolved": false
			}`)
		})

		opt := &UpdateGroupOptions{
			OnlyAllowMergeIfPipelineSucceeds:          new(false),
			AllowMergeOnSkippedPipeline:               new(true),
			OnlyAllowMergeIfAllDiscussionsAreResolved: new(false),
		}

		group, _, err := client.Groups.UpdateGroup(1, opt)
		require.NoError(t, err)

		assert.False(t, group.OnlyAllowMergeIfPipelineSucceeds)
		assert.True(t, group.AllowMergeOnSkippedPipeline)
		assert.False(t, group.OnlyAllowMergeIfAllDiscussionsAreResolved)
	})
}

func TestArchiveGroup(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)
	mux.HandleFunc("/api/v4/groups/1/archive",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodPost)
			fmt.Fprint(w, `{"id": 1, "name": "g"}`)
		})

	_, err := client.Groups.ArchiveGroup(1)
	require.NoError(t, err)
}

func TestUnarchiveGroup(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)
	mux.HandleFunc("/api/v4/groups/1/unarchive",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodPost)
			fmt.Fprint(w, `{"id": 1, "name": "g"}`)
		})

	_, err := client.Groups.UnarchiveGroup(1)
	require.NoError(t, err)
}

func TestListSAMLUsers(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN the SAML users endpoint returns one user and the request carries
	// the filter query parameters.
	mux.HandleFunc("/api/v4/groups/1/saml_users",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodGet)
			testParam(t, r, "username", "alice")
			testParam(t, r, "active", "true")
			fmt.Fprint(w, `[{"id": 7, "username": "alice"}]`)
		})

	// WHEN ListSAMLUsers is called with filters.
	users, _, err := client.Groups.ListSAMLUsers(1, &ListSAMLUsersOptions{
		Username: new("alice"),
		Active:   new(true),
	})
	require.NoError(t, err)

	// THEN the returned slice contains the parsed user.
	want := []*User{{ID: 7, Username: "alice"}}
	assert.Equal(t, want, users)
}

func TestListGroupsSharedWith(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN the shared-groups endpoint returns one group and the request
	// carries the search filter.
	mux.HandleFunc("/api/v4/groups/1/groups/shared",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodGet)
			testParam(t, r, "search", "foo")
			fmt.Fprint(w, `[{"id": 2, "name": "shared"}]`)
		})

	// WHEN ListGroupsSharedWith is called.
	groups, _, err := client.Groups.ListGroupsSharedWith(1, &ListGroupsSharedWithOptions{
		Search: new("foo"),
	})
	require.NoError(t, err)

	// THEN the response is unmarshaled into Group slice.
	want := []*Group{{ID: 2, Name: "shared"}}
	assert.Equal(t, want, groups)
}

func TestListInvitedGroups(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN the invited-groups endpoint returns one group and the request
	// carries the relation filter.
	mux.HandleFunc("/api/v4/groups/1/invited_groups",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodGet)
			testParam(t, r, "relation", "direct,inherited")
			fmt.Fprint(w, `[{"id": 3, "name": "invited"}]`)
		})

	// WHEN ListInvitedGroups is called.
	groups, _, err := client.Groups.ListInvitedGroups(1, &ListInvitedGroupsOptions{
		Relation: &[]string{"direct", "inherited"},
	})
	require.NoError(t, err)

	// THEN the response is unmarshaled into Group slice.
	want := []*Group{{ID: 3, Name: "invited"}}
	assert.Equal(t, want, groups)
}

func TestListTransferLocations(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN the transfer-locations endpoint returns one parent candidate.
	mux.HandleFunc("/api/v4/groups/1/transfer_locations",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodGet)
			testParam(t, r, "search", "parent")
			fmt.Fprint(w, `[{"id": 9, "name": "Parent", "full_path": "parent", "web_url": "https://gitlab.example.com/groups/parent"}]`)
		})

	// WHEN ListTransferLocations is called.
	locations, _, err := client.Groups.ListTransferLocations(1, &ListTransferLocationsOptions{
		Search: new("parent"),
	})
	require.NoError(t, err)

	// THEN the response is unmarshaled into TransferLocation slice.
	want := []*TransferLocation{{
		ID:       9,
		Name:     "Parent",
		FullPath: "parent",
		WebURL:   "https://gitlab.example.com/groups/parent",
	}}
	assert.Equal(t, want, locations)
}

func TestSyncGroupWithLDAP(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN the LDAP sync endpoint responds with 202 Accepted.
	mux.HandleFunc("/api/v4/groups/1/ldap_sync",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodPost)
			w.WriteHeader(http.StatusAccepted)
		})

	// WHEN SyncGroupWithLDAP is called.
	resp, err := client.Groups.SyncGroupWithLDAP(1)
	require.NoError(t, err)

	// THEN the response carries the 202 status.
	require.NotNil(t, resp)
	assert.Equal(t, http.StatusAccepted, resp.StatusCode)
}

func TestCreateGroup_AvatarWithDownloadLimitLists(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a server that records the multipart form of a group creation
	var form *multipart.Form
	mux.HandleFunc("/api/v4/groups", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		assert.NoError(t, r.ParseMultipartForm(32<<20))
		form = r.MultipartForm
		fmt.Fprint(w, `{"id":1}`)
	})

	opt := &CreateGroupOptions{
		Name:                                new("g"),
		Path:                                new("g"),
		UniqueProjectDownloadLimitAllowlist: &[]string{"alice", "bob"},
		UniqueProjectDownloadLimitAlertlist: &[]int64{3, 4},
		Avatar:                              &GroupAvatar{Filename: "avatar.png", Image: bytes.NewReader([]byte("avatar data"))},
	}

	// WHEN the group is created with an avatar and two values in each list
	_, _, err := client.Groups.CreateGroup(opt)

	// THEN the avatar and every value of both lists are sent as array fields
	require.NoError(t, err)
	assert.Equal(t, []string{"alice", "bob"}, form.Value["unique_project_download_limit_allowlist[]"])
	assert.Equal(t, []string{"3", "4"}, form.Value["unique_project_download_limit_alertlist[]"])
	assert.Equal(t, "avatar.png", form.File["avatar"][0].Filename)
}

func TestUpdateGroup_AvatarWithSingleAlertlistUser(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a server that records the multipart form of a group update
	var form *multipart.Form
	mux.HandleFunc("/api/v4/groups/1", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		assert.NoError(t, r.ParseMultipartForm(32<<20))
		form = r.MultipartForm
		fmt.Fprint(w, `{"id":1}`)
	})

	opt := &UpdateGroupOptions{
		UniqueProjectDownloadLimitAlertlist: &[]int64{3},
		Avatar:                              &GroupAvatar{Filename: "avatar.png", Image: bytes.NewReader([]byte("avatar data"))},
	}

	// WHEN the group is updated with an avatar and a single user ID in the alert list
	_, _, err := client.Groups.UpdateGroup(1, opt)

	// THEN the ID is still sent as an array field, because the API rejects a scalar
	require.NoError(t, err)
	assert.Equal(t, []string{"3"}, form.Value["unique_project_download_limit_alertlist[]"])
	assert.NotContains(t, form.Value, "unique_project_download_limit_alertlist")
}
