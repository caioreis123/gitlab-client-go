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
	"github.com/stretchr/testify/require"
)

func TestListProtectedBranches(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/protected_branches", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `[
	{
		"id":1,
		"name":"master",
		"push_access_levels":[{
			"id":1,
			"access_level":40,
			"access_level_description":"Maintainers",
			"deploy_key_id":null,
			"user_id":null,
			"group_id":null
		},{
			"id":2,
			"access_level":30,
			"access_level_description":"User name",
			"deploy_key_id":null,
			"user_id":123,
			"group_id":null
		},{
			"id":3,
			"access_level":40,
			"access_level_description":"deploy key",
			"deploy_key_id":456,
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
	}
]`)
	})
	opt := &ListProtectedBranchesOptions{}
	protectedBranches, resp, err := client.ProtectedBranches.ListProtectedBranches("1", opt)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	want := []*ProtectedBranch{
		{
			ID:   1,
			Name: "master",
			PushAccessLevels: []*BranchAccessDescription{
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
				{
					ID:                     3,
					AccessLevel:            40,
					AccessLevelDescription: "deploy key",
					DeployKeyID:            456,
				},
			},
			MergeAccessLevels: []*BranchAccessDescription{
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

func TestListProtectedBranches_WithoutCodeOwnerApproval(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/protected_branches", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `[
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
		}]
	}
]`)
	})
	opt := &ListProtectedBranchesOptions{}
	protectedBranches, resp, err := client.ProtectedBranches.ListProtectedBranches("1", opt)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	want := []*ProtectedBranch{
		{
			ID:   1,
			Name: "master",
			PushAccessLevels: []*BranchAccessDescription{
				{
					AccessLevel:            40,
					AccessLevelDescription: "Maintainers",
				},
			},
			MergeAccessLevels: []*BranchAccessDescription{
				{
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

func TestGetProtectedBranch(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/protected_branches/main", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `{
			"id":1,
			"name":"main",
			"push_access_levels":[{
				"id":1,
				"access_level":40,
				"access_level_description":"Maintainers",
				"deploy_key_id":null,
				"user_id":null,
				"group_id":null
			},{
				"id":2,
				"access_level":30,
				"access_level_description":"User name",
				"deploy_key_id":null,
				"user_id":123,
				"group_id":null
			},{
				"id":3,
				"access_level":40,
				"access_level_description":"deploy key",
				"deploy_key_id":456,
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
	protectedBranch, resp, err := client.ProtectedBranches.GetProtectedBranch(1, "main")
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	want := &ProtectedBranch{
		ID:   1,
		Name: "main",
		PushAccessLevels: []*BranchAccessDescription{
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
			{
				ID:                     3,
				AccessLevel:            40,
				AccessLevelDescription: "deploy key",
				DeployKeyID:            456,
			},
		},
		MergeAccessLevels: []*BranchAccessDescription{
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

func TestProtectRepositoryBranches(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/protected_branches", func(w http.ResponseWriter, r *http.Request) {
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
	opt := &ProtectRepositoryBranchesOptions{
		Name:                      new("master"),
		PushAccessLevel:           new(MaintainerPermissions),
		MergeAccessLevel:          new(MaintainerPermissions),
		AllowForcePush:            new(true),
		CodeOwnerApprovalRequired: new(true),
	}
	protectedBranches, resp, err := client.ProtectedBranches.ProtectRepositoryBranches("1", opt)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	want := &ProtectedBranch{
		ID:   1,
		Name: "master",
		PushAccessLevels: []*BranchAccessDescription{
			{
				AccessLevel:            40,
				AccessLevelDescription: "Maintainers",
			},
		},
		MergeAccessLevels: []*BranchAccessDescription{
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

func TestUnprotectRepositoryBranches(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/protected_branches/main", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodDelete)
	})
	resp, err := client.ProtectedBranches.UnprotectRepositoryBranches("1", "main")
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestUpdateRepositoryBranches(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/protected_branches/master", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPatch)
		testBodyJSON(t, r, map[string]bool{
			"code_owner_approval_required": true,
		})
		fmt.Fprintf(w, `{
			"name": "master",
			"code_owner_approval_required": true
		}`)
	})
	opt := &UpdateProtectedBranchOptions{
		CodeOwnerApprovalRequired: new(true),
	}
	protectedBranch, resp, err := client.ProtectedBranches.UpdateProtectedBranch("1", "master", opt)
	assert.NoError(t, err)
	assert.NotNil(t, resp)

	want := &ProtectedBranch{
		Name:                      "master",
		CodeOwnerApprovalRequired: true,
	}
	assert.Equal(t, want, protectedBranch)
}

func TestGetProtectedBranch_WithMemberRole(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a protected branch whose access levels include a custom role
	mux.HandleFunc("/api/v4/projects/1/protected_branches/main", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `{
			"id":1,
			"name":"main",
			"push_access_levels":[{
				"id":1,
				"access_level":30,
				"access_level_description":"Lead Developer",
				"member_role_id":4
			}],
			"merge_access_levels":[{
				"id":2,
				"access_level":30,
				"access_level_description":"Lead Developer",
				"member_role_id":4
			},{
				"id":3,
				"access_level":40,
				"access_level_description":"Maintainers"
			}],
			"unprotect_access_levels":[{
				"id":4,
				"access_level":30,
				"access_level_description":"Lead Developer",
				"member_role_id":5
			}]
		}`)
	})

	// WHEN getting the protected branch
	protectedBranch, resp, err := client.ProtectedBranches.GetProtectedBranch(1, "main")

	// THEN the member role id is decoded and entries without a role keep it at zero
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	want := &ProtectedBranch{
		ID:   1,
		Name: "main",
		PushAccessLevels: []*BranchAccessDescription{
			{ID: 1, AccessLevel: 30, AccessLevelDescription: "Lead Developer", MemberRoleID: 4},
		},
		MergeAccessLevels: []*BranchAccessDescription{
			{ID: 2, AccessLevel: 30, AccessLevelDescription: "Lead Developer", MemberRoleID: 4},
			{ID: 3, AccessLevel: 40, AccessLevelDescription: "Maintainers"},
		},
		UnprotectAccessLevels: []*BranchAccessDescription{
			{ID: 4, AccessLevel: 30, AccessLevelDescription: "Lead Developer", MemberRoleID: 5},
		},
	}
	assert.Equal(t, want, protectedBranch)
}

func TestProtectRepositoryBranches_WithMemberRole(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/protected_branches", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		// THEN the member role id is sent next to the other access level entries
		testBodyJSON(t, r, map[string]any{
			"name": "main",
			"allowed_to_push": []any{
				map[string]any{"access_level": float64(40)},
				map[string]any{"member_role_id": float64(4)},
			},
			"allowed_to_merge": []any{
				map[string]any{"member_role_id": float64(4)},
			},
			"allowed_to_unprotect": []any{
				map[string]any{"member_role_id": float64(5)},
			},
		})
		fmt.Fprint(w, `{
			"id":1,
			"name":"main",
			"push_access_levels":[{"id":1,"access_level":40,"access_level_description":"Maintainers"},{"id":2,"access_level":30,"access_level_description":"Lead Developer","member_role_id":4}],
			"merge_access_levels":[{"id":3,"access_level":30,"access_level_description":"Lead Developer","member_role_id":4}],
			"unprotect_access_levels":[{"id":4,"access_level":30,"access_level_description":"Lead Developer","member_role_id":5}]
		}`)
	})

	// GIVEN options that grant push, merge and unprotect to custom roles
	opt := &ProtectRepositoryBranchesOptions{
		Name: new("main"),
		AllowedToPush: &[]*BranchPermissionOptions{
			{AccessLevel: new(MaintainerPermissions)},
			{MemberRoleID: new(int64(4))},
		},
		AllowedToMerge:     &[]*BranchPermissionOptions{{MemberRoleID: new(int64(4))}},
		AllowedToUnprotect: &[]*BranchPermissionOptions{{MemberRoleID: new(int64(5))}},
	}

	// WHEN protecting the branch
	protectedBranch, resp, err := client.ProtectedBranches.ProtectRepositoryBranches("1", opt)

	// THEN the response keeps the member role ids
	require.NoError(t, err)
	assert.NotNil(t, resp)
	require.Len(t, protectedBranch.PushAccessLevels, 2)
	require.Len(t, protectedBranch.MergeAccessLevels, 1)
	require.Len(t, protectedBranch.UnprotectAccessLevels, 1)
	assert.Equal(t, int64(4), protectedBranch.PushAccessLevels[1].MemberRoleID)
	assert.Equal(t, int64(4), protectedBranch.MergeAccessLevels[0].MemberRoleID)
	assert.Equal(t, int64(5), protectedBranch.UnprotectAccessLevels[0].MemberRoleID)
}

func TestProtectRepositoryBranches_WithoutMemberRole(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/protected_branches", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		// THEN member_role_id is not sent when no role is configured
		testBodyJSON(t, r, map[string]any{
			"name": "main",
			"allowed_to_merge": []any{
				map[string]any{"user_id": float64(7)},
				map[string]any{"access_level": float64(40)},
			},
		})
		fmt.Fprint(w, `{"id":1,"name":"main"}`)
	})

	// GIVEN options without any member role
	opt := &ProtectRepositoryBranchesOptions{
		Name: new("main"),
		AllowedToMerge: &[]*BranchPermissionOptions{
			{UserID: new(int64(7))},
			{AccessLevel: new(MaintainerPermissions)},
		},
	}

	// WHEN protecting the branch
	_, resp, err := client.ProtectedBranches.ProtectRepositoryBranches("1", opt)

	// THEN the request succeeds
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestUpdateProtectedBranch_WithMemberRole(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/protected_branches/main", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPatch)
		// THEN the new role is created and the stale entry is destroyed in the same request
		testBodyJSON(t, r, map[string]any{
			"name": "main",
			"allowed_to_merge": []any{
				map[string]any{"member_role_id": float64(5)},
				map[string]any{"id": float64(12), "_destroy": true},
			},
		})
		fmt.Fprint(w, `{
			"id":1,
			"name":"main",
			"merge_access_levels":[{"id":13,"access_level":30,"access_level_description":"Lead Developer","member_role_id":5}]
		}`)
	})

	// GIVEN an update that replaces role 4 (entry 12) by role 5
	opt := &UpdateProtectedBranchOptions{
		Name: new("main"),
		AllowedToMerge: &[]*BranchPermissionOptions{
			{MemberRoleID: new(int64(5))},
			{ID: new(int64(12)), Destroy: new(true)},
		},
	}

	// WHEN updating the protected branch
	protectedBranch, resp, err := client.ProtectedBranches.UpdateProtectedBranch("1", "main", opt)

	// THEN the response carries only the new role
	require.NoError(t, err)
	assert.NotNil(t, resp)
	require.Len(t, protectedBranch.MergeAccessLevels, 1)
	assert.Equal(t, int64(5), protectedBranch.MergeAccessLevels[0].MemberRoleID)
}
