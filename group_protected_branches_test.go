package gitlab

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGroupListProtectedBranches(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups/1/protected_branches", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `[
	{
		"id":1,
		"name":"master",
		"push_access_levels":[{
			"id":1,
			"access_level":40,
			"access_level_description":"Maintainers",
			"user_id":null,
			"group_id":null
		},{
			"id":2,
			"access_level":30,
			"access_level_description":"User name",
			"user_id":123,
			"group_id":null
		}],
		"merge_access_levels":[{
			"id":1,
			"access_level":40,
			"access_level_description":"Maintainers",
			"user_id":null,
			"group_id":null
		}],
		"code_owner_approval_required":false
	}
]`)
	})
	opt := &ListGroupProtectedBranchesOptions{}
	protectedBranches, resp, err := client.GroupProtectedBranches.ListProtectedBranches("1", opt)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	want := []*GroupProtectedBranch{
		{
			ID:   1,
			Name: "master",
			PushAccessLevels: []*GroupBranchAccessDescription{
				{
					ID:                     1,
					AccessLevel:            40,
					AccessLevelDescription: "Maintainers",
				},
				{
					ID:                     2,
					AccessLevel:            30,
					AccessLevelDescription: "User name",
					UserID:                 123,
				},
			},
			MergeAccessLevels: []*GroupBranchAccessDescription{
				{
					ID:                     1,
					AccessLevel:            40,
					AccessLevelDescription: "Maintainers",
				},
			},
			AllowForcePush:            false,
			CodeOwnerApprovalRequired: false,
		},
	}
	assert.Equal(t, want, protectedBranches)
}

func TestGroupGetProtectedBranch(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups/1/protected_branches/main", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `{
			"id":1,
			"name":"main",
			"push_access_levels":[{
				"id":1,
				"access_level":40,
				"access_level_description":"Maintainers",
				"user_id":null,
				"group_id":null
			}],
			"merge_access_levels":[{
				"id":1,
				"access_level":40,
				"access_level_description":"Maintainers",
				"user_id":null,
				"group_id":null
			}],
			"code_owner_approval_required":false
		}`)
	})
	protectedBranch, resp, err := client.GroupProtectedBranches.GetProtectedBranch(1, "main")
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	want := &GroupProtectedBranch{
		ID:   1,
		Name: "main",
		PushAccessLevels: []*GroupBranchAccessDescription{
			{
				ID:                     1,
				AccessLevel:            40,
				AccessLevelDescription: "Maintainers",
			},
		},
		MergeAccessLevels: []*GroupBranchAccessDescription{
			{
				ID:                     1,
				AccessLevel:            40,
				AccessLevelDescription: "Maintainers",
			},
		},
		AllowForcePush:            false,
		CodeOwnerApprovalRequired: false,
	}
	assert.Equal(t, want, protectedBranch)
}

func TestGroupGetProtectedBranch_EscapesBranchName(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups/1/protected_branches/release%2F1%2E0", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testURL(t, r, "/api/v4/groups/1/protected_branches/release%2F1%2E0")
		fmt.Fprint(w, `{"id":1,"name":"release/1.0"}`)
	})
	protectedBranch, resp, err := client.GroupProtectedBranches.GetProtectedBranch(1, "release/1.0")
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, &GroupProtectedBranch{ID: 1, Name: "release/1.0"}, protectedBranch)
}

func TestGroupProtectRepositoryBranches(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups/1/protected_branches", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		fmt.Fprint(w, `
	{
		"id":1,
		"name":"master",
		"push_access_levels":[{
			"access_level":40,
			"access_level_description":"Maintainers"
		}],
		"merge_access_levels":[{
			"access_level":40,
			"access_level_description":"Maintainers"
		}],
		"allow_force_push":true,
		"code_owner_approval_required":true
	}`)
	})
	opt := &ProtectGroupRepositoryBranchesOptions{
		Name:                      new("master"),
		PushAccessLevel:           new(MaintainerPermissions),
		MergeAccessLevel:          new(MaintainerPermissions),
		AllowForcePush:            new(true),
		CodeOwnerApprovalRequired: new(true),
	}
	protectedBranches, resp, err := client.GroupProtectedBranches.ProtectRepositoryBranches("1", opt)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	want := &GroupProtectedBranch{
		ID:   1,
		Name: "master",
		PushAccessLevels: []*GroupBranchAccessDescription{
			{
				AccessLevel:            40,
				AccessLevelDescription: "Maintainers",
			},
		},
		MergeAccessLevels: []*GroupBranchAccessDescription{
			{
				AccessLevel:            40,
				AccessLevelDescription: "Maintainers",
			},
		},
		AllowForcePush:            true,
		CodeOwnerApprovalRequired: true,
	}
	assert.Equal(t, want, protectedBranches)
}

func TestGroupUnprotectRepositoryBranches(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups/1/protected_branches/main", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodDelete)
	})
	resp, err := client.GroupProtectedBranches.UnprotectRepositoryBranches("1", "main")
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestGroupUpdateProtectedBranch(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups/1/protected_branches/master", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPatch)
		testBodyJSON(t, r, map[string]bool{
			"code_owner_approval_required": true,
		})
		fmt.Fprintf(w, `{
			"name": "master",
			"code_owner_approval_required": true
		}`)
	})
	opt := &UpdateGroupProtectedBranchOptions{
		CodeOwnerApprovalRequired: new(true),
	}
	protectedBranch, resp, err := client.GroupProtectedBranches.UpdateProtectedBranch("1", "master", opt)
	assert.NoError(t, err)
	assert.NotNil(t, resp)

	want := &GroupProtectedBranch{
		Name:                      "master",
		CodeOwnerApprovalRequired: true,
	}
	assert.Equal(t, want, protectedBranch)
}

func TestGroupGetProtectedBranch_WithMemberRole(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a group protected branch whose access levels include a custom role
	mux.HandleFunc("/api/v4/groups/1/protected_branches/main", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `{
			"id":1,
			"name":"main",
			"push_access_levels":[{
				"id":1,
				"access_level":40,
				"access_level_description":"Maintainers"
			}],
			"merge_access_levels":[{
				"id":2,
				"access_level":30,
				"access_level_description":"Lead Developer",
				"member_role_id":42
			}],
			"unprotect_access_levels":[{
				"id":3,
				"access_level":30,
				"access_level_description":"Lead Developer",
				"member_role_id":43
			}]
		}`)
	})

	// WHEN getting the protected branch
	protectedBranch, resp, err := client.GroupProtectedBranches.GetProtectedBranch("1", "main")

	// THEN the member role id is decoded and entries without a role keep it at zero
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	want := &GroupProtectedBranch{
		ID:   1,
		Name: "main",
		PushAccessLevels: []*GroupBranchAccessDescription{
			{ID: 1, AccessLevel: 40, AccessLevelDescription: "Maintainers"},
		},
		MergeAccessLevels: []*GroupBranchAccessDescription{
			{ID: 2, AccessLevel: 30, AccessLevelDescription: "Lead Developer", MemberRoleID: 42},
		},
		UnprotectAccessLevels: []*GroupBranchAccessDescription{
			{ID: 3, AccessLevel: 30, AccessLevelDescription: "Lead Developer", MemberRoleID: 43},
		},
	}
	assert.Equal(t, want, protectedBranch)
}

func TestGroupProtectRepositoryBranches_WithMemberRole(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups/1/protected_branches", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		// THEN the member role id is sent next to the other access level entries
		testBodyJSON(t, r, map[string]any{
			"name": "main",
			"allowed_to_push": []any{
				map[string]any{"access_level": float64(40)},
			},
			"allowed_to_merge": []any{
				map[string]any{"member_role_id": float64(42)},
			},
			"allowed_to_unprotect": []any{
				map[string]any{"member_role_id": float64(43)},
			},
		})
		fmt.Fprint(w, `{
			"id":1,
			"name":"main",
			"push_access_levels":[{"id":1,"access_level":40,"access_level_description":"Maintainers"}],
			"merge_access_levels":[{"id":2,"access_level":30,"access_level_description":"Lead Developer","member_role_id":42}],
			"unprotect_access_levels":[{"id":3,"access_level":30,"access_level_description":"Lead Developer","member_role_id":43}]
		}`)
	})

	// GIVEN options that grant merge and unprotect to custom roles
	opt := &ProtectGroupRepositoryBranchesOptions{
		Name:               new("main"),
		AllowedToPush:      &[]*GroupBranchPermissionOptions{{AccessLevel: new(MaintainerPermissions)}},
		AllowedToMerge:     &[]*GroupBranchPermissionOptions{{MemberRoleID: new(int64(42))}},
		AllowedToUnprotect: &[]*GroupBranchPermissionOptions{{MemberRoleID: new(int64(43))}},
	}

	// WHEN protecting the branch
	protectedBranch, resp, err := client.GroupProtectedBranches.ProtectRepositoryBranches("1", opt)

	// THEN the response keeps the member role ids
	require.NoError(t, err)
	assert.NotNil(t, resp)
	require.Len(t, protectedBranch.PushAccessLevels, 1)
	require.Len(t, protectedBranch.MergeAccessLevels, 1)
	require.Len(t, protectedBranch.UnprotectAccessLevels, 1)
	assert.Equal(t, int64(0), protectedBranch.PushAccessLevels[0].MemberRoleID)
	assert.Equal(t, int64(42), protectedBranch.MergeAccessLevels[0].MemberRoleID)
	assert.Equal(t, int64(43), protectedBranch.UnprotectAccessLevels[0].MemberRoleID)
}

func TestGroupProtectRepositoryBranches_WithoutMemberRole(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups/1/protected_branches", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		// THEN member_role_id is not sent when no role is configured
		testBodyJSON(t, r, map[string]any{
			"name": "main",
			"allowed_to_merge": []any{
				map[string]any{"access_level": float64(40)},
			},
		})
		fmt.Fprint(w, `{"id":1,"name":"main"}`)
	})

	// GIVEN options without any member role
	opt := &ProtectGroupRepositoryBranchesOptions{
		Name:           new("main"),
		AllowedToMerge: &[]*GroupBranchPermissionOptions{{AccessLevel: new(MaintainerPermissions)}},
	}

	// WHEN protecting the branch
	_, resp, err := client.GroupProtectedBranches.ProtectRepositoryBranches("1", opt)

	// THEN the request succeeds
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestGroupUpdateProtectedBranch_WithMemberRole(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups/1/protected_branches/main", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPatch)
		// THEN the new role is created and the stale entry is destroyed in the same request
		testBodyJSON(t, r, map[string]any{
			"name": "main",
			"allowed_to_merge": []any{
				map[string]any{"member_role_id": float64(43)},
				map[string]any{"id": float64(12), "_destroy": true},
			},
		})
		fmt.Fprint(w, `{
			"id":1,
			"name":"main",
			"merge_access_levels":[{"id":13,"access_level":30,"access_level_description":"Lead Developer","member_role_id":43}]
		}`)
	})

	// GIVEN an update that replaces role 42 (entry 12) by role 43
	opt := &UpdateGroupProtectedBranchOptions{
		Name: new("main"),
		AllowedToMerge: &[]*GroupBranchPermissionOptions{
			{MemberRoleID: new(int64(43))},
			{ID: new(int64(12)), Destroy: new(true)},
		},
	}

	// WHEN updating the protected branch
	protectedBranch, resp, err := client.GroupProtectedBranches.UpdateProtectedBranch("1", "main", opt)

	// THEN the response carries only the new role
	require.NoError(t, err)
	assert.NotNil(t, resp)
	require.Len(t, protectedBranch.MergeAccessLevels, 1)
	assert.Equal(t, int64(43), protectedBranch.MergeAccessLevels[0].MemberRoleID)
}
