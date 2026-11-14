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
	"bytes"
	"fmt"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetUser(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	path := "/api/v4/users/1"

	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		mustWriteHTTPResponse(t, w, "testdata/get_user.json")
	})

	user, _, err := client.Users.GetUser(1, &GetUserOptions{})
	assert.NoError(t, err)

	want := &User{
		ID:           1,
		Username:     "john_smith",
		Name:         "John Smith",
		State:        "active",
		WebURL:       "http://localhost:3000/john_smith",
		CreatedAt:    new(time.Date(2012, time.May, 23, 8, 0, 58, 0, time.UTC)),
		Bio:          "Bio of John Smith",
		Location:     "USA",
		PublicEmail:  "john@example.com",
		Skype:        "john_smith",
		Linkedin:     "john_smith",
		Twitter:      "john_smith",
		WebsiteURL:   "john_smith.example.com",
		Organization: "Smith Inc",
		JobTitle:     "Operations Specialist",
		AvatarURL:    "http://localhost:3000/uploads/user/avatar/1/cd8.jpeg",
	}
	assert.Equal(t, want, user)
}

func TestGetUserSCIMIdentities(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a user with multiple SCIM identities (one active, one inactive)
	mux.HandleFunc("/api/v4/users/5", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		mustWriteHTTPResponse(t, w, "testdata/get_user_with_scim_identities.json")
	})

	// WHEN retrieving the user
	user, _, err := client.Users.GetUser(5, &GetUserOptions{})

	// THEN the SCIM identities are correctly unmarshaled
	assert.NoError(t, err)
	assert.NotNil(t, user)
	assert.Len(t, user.SCIMIdentities, 2)
	assert.Equal(t, &SCIMIdentity{ExternUID: "scim-uid-abc123", GroupID: 10, Active: true}, user.SCIMIdentities[0])
	assert.Equal(t, &SCIMIdentity{ExternUID: "scim-uid-old456", GroupID: 20, Active: false}, user.SCIMIdentities[1])
	// AND the regular identities are still correctly unmarshaled
	assert.Len(t, user.Identities, 1)
	assert.Equal(t, &UserIdentity{Provider: "saml", ExternUID: "saml-uid-abc123"}, user.Identities[0])
}

func TestGetUserNoSCIMIdentities(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a user with no scim_identities field in the response
	mux.HandleFunc("/api/v4/users/1", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		mustWriteHTTPResponse(t, w, "testdata/get_user.json")
	})

	// WHEN retrieving the user
	user, _, err := client.Users.GetUser(1, &GetUserOptions{})

	// THEN SCIMIdentities is nil (not an empty slice)
	assert.NoError(t, err)
	assert.NotNil(t, user)
	assert.Nil(t, user.SCIMIdentities)
}

func TestGetUserAdmin(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	path := "/api/v4/users/1"

	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		mustWriteHTTPResponse(t, w, "testdata/get_user_admin.json")
	})

	user, _, err := client.Users.GetUser(1, &GetUserOptions{})
	assert.NoError(t, err)

	lastActivityOn := ISOTime(time.Date(2012, time.May, 23, 0, 0, 0, 0, time.UTC))
	currentSignInIP := net.ParseIP("8.8.8.8")
	lastSignInIP := net.ParseIP("2001:db8::68")

	want := &User{
		ID:               1,
		Username:         "john_smith",
		Email:            "john@example.com",
		Name:             "John Smith",
		State:            "active",
		WebURL:           "http://localhost:3000/john_smith",
		CreatedAt:        new(time.Date(2012, time.May, 23, 8, 0, 58, 0, time.UTC)),
		Bio:              "Bio of John Smith",
		Location:         "USA",
		PublicEmail:      "john@example.com",
		Skype:            "john_smith",
		Linkedin:         "john_smith",
		Twitter:          "john_smith",
		WebsiteURL:       "john_smith.example.com",
		Organization:     "Smith Inc",
		JobTitle:         "Operations Specialist",
		ThemeID:          1,
		LastActivityOn:   &lastActivityOn,
		ColorSchemeID:    2,
		IsAdmin:          true,
		IsAuditor:        true,
		AvatarURL:        "http://localhost:3000/uploads/user/avatar/1/index.jpg",
		CanCreateGroup:   true,
		CanCreateProject: true,
		ProjectsLimit:    100,
		CurrentSignInAt:  new(time.Date(2012, time.June, 2, 6, 36, 55, 0, time.UTC)),
		CurrentSignInIP:  &currentSignInIP,
		LastSignInAt:     new(time.Date(2012, time.June, 1, 11, 41, 1, 0, time.UTC)),
		LastSignInIP:     &lastSignInIP,
		ConfirmedAt:      new(time.Date(2012, time.May, 23, 9, 5, 22, 0, time.UTC)),
		TwoFactorEnabled: true,
		CommitEmail:      "john-codes@example.com",
		Note:             "DMCA Request: 2018-11-05 | DMCA Violation | Abuse | https://gitlab.zendesk.com/agent/tickets/123",
		Identities:       []*UserIdentity{{Provider: "github", ExternUID: "2435223452345"}},
		SCIMIdentities:   []*SCIMIdentity{{ExternUID: "be20d8dcc028677c931e04f387", GroupID: 1, Active: true}},
		NamespaceID:      42,
	}
	assert.Equal(t, want, user)
}

func TestCreatedBy(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	path := "/api/v4/users/2"

	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		mustWriteHTTPResponse(t, w, "testdata/get_user_bot.json")
	})

	user, _, err := client.Users.GetUser(2, &GetUserOptions{})
	assert.NoError(t, err)

	lastActivityOn := ISOTime(time.Date(2012, time.May, 23, 0, 0, 0, 0, time.UTC))

	want := &User{
		ID:          2,
		Username:    "project_1_bot_3cca1d029554e372cf8f39df76bf507d",
		Email:       "project_1_bot_3cca1d029554e372cf8f39df76bf507d@example.com",
		Name:        "John Bot",
		State:       "active",
		WebURL:      "http://localhost:3000/project_1_bot_3cca1d029554e372cf8f39df76bf507d",
		CreatedAt:   new(time.Date(2012, time.May, 23, 8, 0, 58, 0, time.UTC)),
		Bot:         true,
		PublicEmail: "john@example.com",
		CommitEmail: "project_1_bot_3cca1d029554e372cf8f39df76bf507d@example.com",
		// Bio:          "Bio of John Smith",
		// Location:     "USA",
		// Skype:        "john_smith",
		// Linkedin:     "john_smith",
		// Twitter:      "john_smith",
		// WebsiteURL:   "john_smith.example.com",
		// Organization: "Smith Inc",
		// JobTitle:     "Operations Specialist",
		ThemeID:        3,
		LastActivityOn: &lastActivityOn,
		ColorSchemeID:  1,
		IsAdmin:        false,
		AvatarURL:      "http://localhost:3000/uploads/user/avatar/2/index.jpg",
		ConfirmedAt:    new(time.Date(2012, time.May, 23, 8, 0, 58, 0, time.UTC)),
		Identities:     []*UserIdentity{},
		NamespaceID:    4,
		Locked:         false,
		CreatedBy: &BasicUser{
			ID:        1,
			Username:  "john_smith",
			Name:      "John Smith",
			State:     "active",
			WebURL:    "http://localhost:3000/john_smith",
			AvatarURL: "http://localhost:3000/uploads/user/avatar/1/cd8.jpeg",
		},
	}
	assert.Equal(t, want, user)
}

func TestBlockUser(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	path := fmt.Sprintf("/%susers/1/block", apiVersionPath)
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `true`)
	})

	resp, err := client.Users.BlockUser(1)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestBlockUser_UserNotFound(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	path := fmt.Sprintf("/%susers/1/block", apiVersionPath)
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprint(w, `{"message": "404 User Not Found"}`)
	})

	resp, err := client.Users.BlockUser(1)
	assert.Error(t, err)
	assert.NotNil(t, resp)
}

func TestBlockUser_BlockPrevented(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	path := fmt.Sprintf("/%susers/1/block", apiVersionPath)
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusForbidden)
	})

	resp, err := client.Users.BlockUser(1)
	assert.Error(t, err)
	assert.NotNil(t, resp)
}

func TestBlockUser_UnknownError(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	path := fmt.Sprintf("/%susers/1/block", apiVersionPath)
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusTeapot)
	})

	resp, err := client.Users.BlockUser(1)
	assert.Error(t, err)
	assert.NotNil(t, resp)
}

func TestUnblockUser(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	path := fmt.Sprintf("/%susers/1/unblock", apiVersionPath)
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusCreated)
	})

	resp, err := client.Users.UnblockUser(1)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, 201, resp.StatusCode)
}

func TestUnblockUser_UserNotFound(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	path := fmt.Sprintf("/%susers/1/unblock", apiVersionPath)
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusNotFound)
	})

	resp, err := client.Users.UnblockUser(1)
	assert.Error(t, err)
	assert.NotNil(t, resp)
}

func TestUnblockUser_UnblockPrevented(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	path := fmt.Sprintf("/%susers/1/unblock", apiVersionPath)
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusForbidden)
	})

	resp, err := client.Users.UnblockUser(1)
	assert.Error(t, err)
	assert.NotNil(t, resp)
}

func TestUnblockUser_UnknownError(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	path := fmt.Sprintf("/%susers/1/unblock", apiVersionPath)
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusTeapot)
	})

	resp, err := client.Users.UnblockUser(1)
	assert.Error(t, err)
	assert.NotNil(t, resp)
}

func TestBanUser(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	path := fmt.Sprintf("/%susers/1/ban", apiVersionPath)
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `{}`)
	})

	resp, err := client.Users.BanUser(1)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestBanUser_UserNotFound(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	path := fmt.Sprintf("/%susers/1/ban", apiVersionPath)
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusNotFound)
	})

	resp, err := client.Users.BanUser(1)
	assert.Error(t, err)
	assert.NotNil(t, resp)
}

func TestBanUser_UnknownError(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	path := fmt.Sprintf("/%susers/1/ban", apiVersionPath)
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusTeapot)
	})

	resp, err := client.Users.BanUser(1)
	assert.Error(t, err)
	assert.NotNil(t, resp)
}

func TestUnbanUser(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	path := fmt.Sprintf("/%susers/1/unban", apiVersionPath)
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusCreated)
	})

	resp, err := client.Users.UnbanUser(1)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestUnbanUser_UserNotFound(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	path := fmt.Sprintf("/%susers/1/unban", apiVersionPath)
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusNotFound)
	})

	resp, err := client.Users.UnbanUser(1)
	assert.Error(t, err)
	assert.NotNil(t, resp)
}

func TestUnbanUser_UnknownError(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	path := fmt.Sprintf("/%susers/1/unban", apiVersionPath)
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusTeapot)
	})

	resp, err := client.Users.UnbanUser(1)
	assert.Error(t, err)
	assert.NotNil(t, resp)
}

func TestDeactivateUser(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	path := fmt.Sprintf("/%susers/1/deactivate", apiVersionPath)
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusCreated)
	})

	resp, err := client.Users.DeactivateUser(1)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestDeactivateUser_UserNotFound(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	path := fmt.Sprintf("/%susers/1/deactivate", apiVersionPath)
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusNotFound)
	})

	resp, err := client.Users.DeactivateUser(1)
	assert.Error(t, err)
	assert.NotNil(t, resp)
}

func TestDeactivateUser_DeactivatePrevented(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	path := fmt.Sprintf("/%susers/1/deactivate", apiVersionPath)
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusForbidden)
	})

	resp, err := client.Users.DeactivateUser(1)
	assert.Error(t, err)
	assert.NotNil(t, resp)
}

func TestActivateUser(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	path := fmt.Sprintf("/%susers/1/activate", apiVersionPath)
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusCreated)
	})

	resp, err := client.Users.ActivateUser(1)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestActivateUser_ActivatePrevented(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	path := fmt.Sprintf("/%susers/1/activate", apiVersionPath)
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusForbidden)
	})

	resp, err := client.Users.ActivateUser(1)
	assert.Error(t, err)
	assert.NotNil(t, resp)
}

func TestActivateUser_UserNotFound(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	path := fmt.Sprintf("/%susers/1/activate", apiVersionPath)
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusNotFound)
	})

	resp, err := client.Users.ActivateUser(1)
	assert.Error(t, err)
	assert.NotNil(t, resp)
}

func TestApproveUser(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	path := fmt.Sprintf("/%susers/1/approve", apiVersionPath)
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusCreated)
	})

	resp, err := client.Users.ApproveUser(1)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestApproveUser_UserNotFound(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	path := fmt.Sprintf("/%susers/1/approve", apiVersionPath)
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusNotFound)
	})

	resp, err := client.Users.ApproveUser(1)
	assert.Error(t, err)
	assert.NotNil(t, resp)
}

func TestApproveUser_ApprovePrevented(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	path := fmt.Sprintf("/%susers/1/approve", apiVersionPath)
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusForbidden)
	})

	resp, err := client.Users.ApproveUser(1)
	assert.Error(t, err)
	assert.NotNil(t, resp)
}

func TestApproveUser_UnknownError(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	path := fmt.Sprintf("/%susers/1/approve", apiVersionPath)
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusTeapot)
	})

	resp, err := client.Users.ApproveUser(1)
	assert.Error(t, err)
	assert.NotNil(t, resp)
}

func TestRejectUser(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	path := fmt.Sprintf("/%susers/1/reject", apiVersionPath)
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusOK)
	})

	resp, err := client.Users.RejectUser(1)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestRejectUser_UserNotFound(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	path := fmt.Sprintf("/%susers/1/reject", apiVersionPath)
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusNotFound)
	})

	resp, err := client.Users.RejectUser(1)
	assert.Error(t, err)
	assert.NotNil(t, resp)
}

func TestRejectUser_RejectPrevented(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	path := fmt.Sprintf("/%susers/1/reject", apiVersionPath)
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusForbidden)
	})

	resp, err := client.Users.RejectUser(1)
	assert.Error(t, err)
	assert.NotNil(t, resp)
}

func TestRejectUser_Conflict(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	path := fmt.Sprintf("/%susers/1/reject", apiVersionPath)
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusConflict)
	})

	resp, err := client.Users.RejectUser(1)
	assert.Error(t, err)
	assert.NotNil(t, resp)
}

func TestRejectUser_UnknownError(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	path := fmt.Sprintf("/%susers/1/reject", apiVersionPath)
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusTeapot)
	})

	resp, err := client.Users.RejectUser(1)
	assert.Error(t, err)
	assert.NotNil(t, resp)
}

func TestGetMemberships(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	path := fmt.Sprintf("/%susers/1/memberships", apiVersionPath)
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		mustWriteHTTPResponse(t, w, "testdata/get_user_memberships.json")
	})

	opt := new(GetUserMembershipOptions)

	memberships, _, err := client.Users.GetUserMemberships(1, opt)
	assert.NoError(t, err)

	want := []*UserMembership{{SourceID: 1, SourceName: "Project one", SourceType: "Project", AccessLevel: 20}, {SourceID: 3, SourceName: "Group three", SourceType: "Namespace", AccessLevel: 20}}
	assert.Equal(t, want, memberships)
}

func TestGetUserAssociationsCount(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	path := "/api/v4/users/1/associations_count"

	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		mustWriteHTTPResponse(t, w, "testdata/get_user_associations_count.json")
	})

	userAssociationsCount, _, err := client.Users.GetUserAssociationsCount(1)
	assert.NoError(t, err)

	want := &UserAssociationsCount{
		GroupsCount:        1,
		ProjectsCount:      2,
		IssuesCount:        3,
		MergeRequestsCount: 4,
	}
	assert.Equal(t, want, userAssociationsCount)
}

func TestGetSingleSSHKeyForUser(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/users/1/keys/1", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `
		{
			"id": 1,
			"title": "Public key",
			"key": "ssh-rsa AAAA...",
			"created_at": "2014-08-01T14:47:39.080Z",
			"usage_type": "auth"
		}`)
	})

	sshKey, _, err := client.Users.GetSSHKeyForUser(1, 1)
	assert.NoError(t, err)

	wantCreatedAt := time.Date(2014, time.August, 1, 14, 47, 39, 80000000, time.UTC)

	want := &SSHKey{
		ID:        1,
		Title:     "Public key",
		Key:       "ssh-rsa AAAA...",
		UsageType: "auth",
		CreatedAt: &wantCreatedAt,
	}
	assert.Equal(t, want, sshKey)
}

func TestDisableUser2FA(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	path := fmt.Sprintf("/%susers/1/disable_two_factor", apiVersionPath)
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPatch)
		w.WriteHeader(http.StatusNoContent)
	})

	resp, err := client.Users.DisableTwoFactor(1)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestGetUser_ProfileFields(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a server returning a user with the profile fields
	mux.HandleFunc("/api/v4/users/1", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		mustWriteHTTPResponse(t, w, "testdata/get_user_profile_fields.json")
	})

	// WHEN getting the user
	user, _, err := client.Users.GetUser(1, &GetUserOptions{})

	// THEN the profile fields are decoded
	assert.NoError(t, err)
	want := &User{
		ID:                1,
		Username:          "john_smith",
		Name:              "John Smith",
		State:             "active",
		Discord:           "john#1234",
		Github:            "john-smith",
		Pronouns:          "he/him",
		WorkInformation:   "Operations Specialist at Smith Inc",
		LocalTime:         "3:38 PM",
		CommitEmail:       "john@users.noreply.example.com",
		PreferredLanguage: "en",
	}
	assert.Equal(t, want, user)
}

func TestGetSSHKey_LastUsedAt(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a server returning a key with a last usage time
	mux.HandleFunc("/api/v4/user/keys/1", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `{
			"id": 1,
			"title": "Sample key 1",
			"key": "ssh-rsa AAAA",
			"created_at": "2019-11-14T15:11:13.222Z",
			"expires_at": "2020-05-05T00:00:00.000Z",
			"last_used_at": "2020-04-07T00:00:00.000Z",
			"usage_type": "auth"
		}`)
	})

	// WHEN getting a key that has been used
	key, _, err := client.Users.GetSSHKey(1)

	// THEN last_used_at is decoded
	require.NoError(t, err)
	assert.Equal(t, &SSHKey{
		ID:         1,
		Title:      "Sample key 1",
		Key:        "ssh-rsa AAAA",
		CreatedAt:  new(time.Date(2019, time.November, 14, 15, 11, 13, 222000000, time.UTC)),
		ExpiresAt:  new(time.Date(2020, time.May, 5, 0, 0, 0, 0, time.UTC)),
		LastUsedAt: new(time.Date(2020, time.April, 7, 0, 0, 0, 0, time.UTC)),
		UsageType:  "auth",
	}, key)
}

func TestGetSSHKey_LastUsedAt_Nil(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a server returning a key that was never used
	mux.HandleFunc("/api/v4/user/keys/2", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `{"id": 2, "title": "Unused key", "key": "ssh-rsa BBBB", "last_used_at": null}`)
	})

	// WHEN getting the key
	key, _, err := client.Users.GetSSHKey(2)

	// THEN last_used_at is nil
	require.NoError(t, err)
	require.NotNil(t, key)
	assert.Nil(t, key.LastUsedAt)
}

func TestCreateUserRunner(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	path := fmt.Sprintf("/%suser/runners", apiVersionPath)
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `
		{
			"id": 1234,
			"token": "glrt-1234567890ABCD",
			"token_expires_at":null
		}`)
	})

	createRunnerOpts := &CreateUserRunnerOptions{
		ProjectID:  new(int64(1)),
		RunnerType: new("project_type"),
	}

	response, _, err := client.Users.CreateUserRunner(createRunnerOpts)
	assert.NoError(t, err)
	assert.Equal(t, int64(1234), response.ID)
	assert.Equal(t, "glrt-1234567890ABCD", response.Token)
	assert.Equal(t, (*time.Time)(nil), response.TokenExpiresAt)
}

func TestCreatePersonalAccessTokenForCurrentUser(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	path := "/api/v4/user/personal_access_tokens"

	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		mustWriteHTTPResponse(t, w, "testdata/post_user_personal_access_tokens.json")
	})

	scopes := []string{"k8s_proxy"}
	expiresAt := ISOTime(time.Date(2020, time.October, 15, 0, 0, 0, 0, time.UTC))
	user, _, err := client.Users.CreatePersonalAccessTokenForCurrentUser(&CreatePersonalAccessTokenForCurrentUserOptions{
		Name:      new("mytoken"),
		Scopes:    &scopes,
		ExpiresAt: &expiresAt,
	})
	assert.NoError(t, err)

	createdAt := time.Date(2020, time.October, 14, 11, 58, 53, 526000000, time.UTC)
	want := &PersonalAccessToken{
		ID:          3,
		Name:        "mytoken",
		Description: "Describe mytoken",
		Revoked:     false,
		CreatedAt:   &createdAt,
		Scopes:      scopes,
		UserID:      42,
		Active:      true,
		ExpiresAt:   &expiresAt,
		Token:       "glpat-aaaaaaaa-bbbbbbbbb",
	}
	assert.Equal(t, want, user)
}

// granularScopeOptionsForTest returns granular scopes for a project and the
// user, as sent when creating a fine-grained token.
func granularScopeOptionsForTest() []*GranularScopeOptions {
	return []*GranularScopeOptions{
		{
			Access:      new(GranularScopeAccessSelectedMemberships),
			Permissions: []string{"read_job"},
			ProjectIDs:  []int64{6},
		},
		{
			Access:      new(GranularScopeAccessUser),
			Permissions: []string{"read_user"},
		},
	}
}

// granularScopesRequestBodyForTest returns the JSON request body encoding of
// granularScopeOptionsForTest.
func granularScopesRequestBodyForTest() []any {
	return []any{
		map[string]any{
			"access":      "selected_memberships",
			"permissions": []any{"read_job"},
			"project_ids": []any{float64(6)},
		},
		map[string]any{
			"access":      "user",
			"permissions": []any{"read_user"},
		},
	}
}

// granularScopesForTest returns the granular scopes in
// testdata/create_personal_access_token_with_granular_scopes.json.
func granularScopesForTest() []*GranularScope {
	return []*GranularScope{
		{
			Access:      GranularScopeAccessSelectedMemberships,
			Permissions: []string{"read_job"},
			ProjectID:   new(int64(6)),
		},
		{
			Access:      GranularScopeAccessUser,
			Permissions: []string{"read_user"},
		},
	}
}

func TestCreatePersonalAccessToken_WithGranularScopes(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN an administrator creating a fine-grained token for user 42
	mux.HandleFunc("/api/v4/users/42/personal_access_tokens", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		// THEN the granular scopes are sent in the request body
		testBodyJSON(t, r, map[string]any{
			"name":            "mytoken",
			"expires_at":      "2027-01-01",
			"granular_scopes": granularScopesRequestBodyForTest(),
		})
		w.WriteHeader(http.StatusCreated)
		mustWriteHTTPResponse(t, w, "testdata/create_personal_access_token_with_granular_scopes.json")
	})

	// WHEN creating the token with granular scopes
	expiresAt := ISOTime(time.Date(2027, time.January, 1, 0, 0, 0, 0, time.UTC))
	token, _, err := client.Users.CreatePersonalAccessToken(42, &CreatePersonalAccessTokenOptions{
		Name:           new("mytoken"),
		ExpiresAt:      &expiresAt,
		GranularScopes: granularScopeOptionsForTest(),
	})

	// AND the granular scopes of the created token are returned
	require.NoError(t, err)

	want := &PersonalAccessToken{
		ID:             5,
		Name:           "mytoken",
		Description:    "Describe mytoken",
		Revoked:        false,
		CreatedAt:      mustParseTime("2026-11-12T10:00:00.000Z"),
		UserID:         42,
		Active:         true,
		ExpiresAt:      &expiresAt,
		GranularScopes: granularScopesForTest(),
		Token:          "glpat-aaaaaaaa-bbbbbbbbb",
	}
	assert.Equal(t, want, token)
}

func TestCreatePersonalAccessTokenForCurrentUser_WithGranularScopes(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN the current user creating a fine-grained token for themselves
	mux.HandleFunc("/api/v4/user/personal_access_tokens", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		// THEN the granular scopes are sent in the request body
		testBodyJSON(t, r, map[string]any{
			"name":            "mytoken",
			"expires_at":      "2027-01-01",
			"granular_scopes": granularScopesRequestBodyForTest(),
		})
		w.WriteHeader(http.StatusCreated)
		mustWriteHTTPResponse(t, w, "testdata/create_personal_access_token_with_granular_scopes.json")
	})

	// WHEN creating the token with granular scopes
	expiresAt := ISOTime(time.Date(2027, time.January, 1, 0, 0, 0, 0, time.UTC))
	token, _, err := client.Users.CreatePersonalAccessTokenForCurrentUser(
		&CreatePersonalAccessTokenForCurrentUserOptions{
			Name:           new("mytoken"),
			ExpiresAt:      &expiresAt,
			GranularScopes: granularScopeOptionsForTest(),
		},
	)

	// AND the granular scopes of the created token are returned
	require.NoError(t, err)

	want := &PersonalAccessToken{
		ID:             5,
		Name:           "mytoken",
		Description:    "Describe mytoken",
		Revoked:        false,
		CreatedAt:      mustParseTime("2026-11-12T10:00:00.000Z"),
		UserID:         42,
		Active:         true,
		ExpiresAt:      &expiresAt,
		GranularScopes: granularScopesForTest(),
		Token:          "glpat-aaaaaaaa-bbbbbbbbb",
	}
	assert.Equal(t, want, token)
}

func TestCreateImpersonationToken_WithGranularScopes(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN an administrator creating a fine-grained impersonation token for
	// user 42
	mux.HandleFunc("/api/v4/users/42/impersonation_tokens", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		// THEN the granular scopes are sent in the request body
		testBodyJSON(t, r, map[string]any{
			"name":            "mytoken",
			"expires_at":      "2027-01-01T00:00:00Z",
			"granular_scopes": granularScopesRequestBodyForTest(),
		})
		w.WriteHeader(http.StatusCreated)
		mustWriteHTTPResponse(t, w, "testdata/create_personal_access_token_with_granular_scopes.json")
	})

	// WHEN creating the impersonation token with granular scopes
	expiresAt := time.Date(2027, time.January, 1, 0, 0, 0, 0, time.UTC)
	token, _, err := client.Users.CreateImpersonationToken(42, &CreateImpersonationTokenOptions{
		Name:           new("mytoken"),
		ExpiresAt:      &expiresAt,
		GranularScopes: granularScopeOptionsForTest(),
	})

	// AND the granular scopes of the created token are returned
	require.NoError(t, err)

	wantExpiresAt := ISOTime(expiresAt)
	want := &ImpersonationToken{
		ID:             5,
		Name:           "mytoken",
		Description:    "Describe mytoken",
		Active:         true,
		Token:          "glpat-aaaaaaaa-bbbbbbbbb",
		Revoked:        false,
		CreatedAt:      mustParseTime("2026-11-12T10:00:00.000Z"),
		ExpiresAt:      &wantExpiresAt,
		GranularScopes: granularScopesForTest(),
	}
	assert.Equal(t, want, token)
}

func TestCreateImpersonationToken_WithDescription(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN an administrator creating an impersonation token with a
	// description for user 42
	mux.HandleFunc("/api/v4/users/42/impersonation_tokens", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		// THEN the description is sent in the request body
		testBodyJSON(t, r, map[string]any{
			"name":        "mytoken",
			"description": "Test Token description",
			"scopes":      []any{"api"},
			"expires_at":  "2027-01-01T00:00:00Z",
		})
		w.WriteHeader(http.StatusCreated)
		mustWriteHTTPResponse(t, w, "testdata/create_impersonation_token.json")
	})

	// WHEN creating the impersonation token with a description
	expiresAt := time.Date(2027, time.January, 1, 0, 0, 0, 0, time.UTC)
	token, _, err := client.Users.CreateImpersonationToken(42, &CreateImpersonationTokenOptions{
		Name:        new("mytoken"),
		Description: new("Test Token description"),
		Scopes:      &[]string{"api"},
		ExpiresAt:   &expiresAt,
	})

	// AND the description of the created token is returned
	require.NoError(t, err)

	wantExpiresAt := ISOTime(expiresAt)
	want := &ImpersonationToken{
		ID:          2,
		Name:        "mytoken",
		Description: "Test Token description",
		Active:      true,
		Token:       "glpat-aaaaaaaa-bbbbbbbbb",
		Scopes:      []string{"api"},
		Revoked:     false,
		CreatedAt:   mustParseTime("2026-11-12T10:00:00.000Z"),
		ExpiresAt:   &wantExpiresAt,
	}
	assert.Equal(t, want, token)
}

func TestCreateServiceAccountUser(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	path := "/api/v4/service_accounts"

	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		assert.Contains(t, r.Header.Get("Content-Type"), "application/json")
		assert.NotEqual(t, -1, r.ContentLength)
		testBodyJSON(t, r, map[string]any{
			"name":     "Test Service Account",
			"username": "serviceaccount",
			"email":    "serviceaccount@test.com",
			"external": false,
		})
		mustWriteHTTPResponse(t, w, "testdata/create_service_account_user.json")
	})

	user, _, err := client.Users.CreateServiceAccountUser(&CreateServiceAccountUserOptions{
		Name:     new("Test Service Account"),
		Username: new("serviceaccount"),
		Email:    new("serviceaccount@test.com"),
		External: new(false),
	})
	assert.NoError(t, err)

	want := &User{
		ID:        999,
		Username:  "serviceaccount",
		Name:      "Test Service Account",
		Email:     "serviceaccount@test.com",
		State:     "active",
		AvatarURL: "http://localhost:3000/uploads/user/avatar/999/cd8.jpeg",
		WebURL:    "http://localhost:3000/serviceaccount",
	}
	assert.Equal(t, want, user)
}

func TestCreateUser(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	path := "/api/v4/users"

	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		assert.Contains(t, r.Header.Get("Content-Type"), "application/json")
		assert.NotEqual(t, -1, r.ContentLength)
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `
		{
			"email": "user999@example.com",
			"id": 999,
			"name":"Firstname Lastname",
			"username":"user"
		}`)
	})

	user, _, err := client.Users.CreateUser(&CreateUserOptions{
		Email:    new("user999@example.com"),
		Name:     new("Firstname Lastname"),
		Username: new("user"),
	})
	assert.NoError(t, err)

	want := &User{
		Email:    "user999@example.com",
		ID:       999,
		Name:     "Firstname Lastname",
		Username: "user",
	}
	assert.Equal(t, want, user)
}

func TestCreateUserAvatar(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	path := "/api/v4/users"

	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		assert.Contains(t, r.Header.Get("Content-Type"), "multipart/form-data;")
		assert.NotEqual(t, -1, r.ContentLength)
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `
		{
			"avatar_url":"http://localhost:3000/uploads/-/system/user/avatar/999/avatar.png",
			"email": "user999@example.com",
			"id": 999,
			"name":"Firstname Lastname",
			"username":"user"
		}`)
	})
	avatar := new(bytes.Buffer)
	userAvatar := &UserAvatar{
		Image:    avatar,
		Filename: "avatar.png",
	}
	user, _, err := client.Users.CreateUser(&CreateUserOptions{
		Avatar:   userAvatar,
		Email:    new("user999@example.com"),
		Name:     new("Firstname Lastname"),
		Username: new("user"),
	})
	assert.NoError(t, err)

	want := &User{
		AvatarURL: "http://localhost:3000/uploads/-/system/user/avatar/999/avatar.png",
		Email:     "user999@example.com",
		ID:        999,
		Name:      "Firstname Lastname",
		Username:  "user",
	}
	assert.Equal(t, want, user)
}

func TestModifyUser(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	path := "/api/v4/users/1"

	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		assert.Contains(t, r.Header.Get("Content-Type"), "application/json")
		assert.NotEqual(t, -1, r.ContentLength)
		fmt.Fprint(w, `{}`)
	})
	_, _, err := client.Users.ModifyUser(1, &ModifyUserOptions{})
	assert.NoError(t, err)
}

func TestModifyUserAvatar(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	path := "/api/v4/users/1"

	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		assert.Contains(t, r.Header.Get("Content-Type"), "multipart/form-data;")
		assert.NotEqual(t, -1, r.ContentLength)
		fmt.Fprint(w, `{}`)
	})
	avatar := new(bytes.Buffer)
	userAvatar := &UserAvatar{
		Image:    avatar,
		Filename: "avatar.png",
	}
	_, _, err := client.Users.ModifyUser(1, &ModifyUserOptions{Avatar: userAvatar})
	assert.NoError(t, err)
}

func TestUploadAvatarUser(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/user/avatar", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		assert.Contains(t, r.Header.Get("Content-Type"), "multipart/form-data;")
		assert.NotEqual(t, -1, r.ContentLength)
		fmt.Fprint(w, `{}`)
	})

	avatar := new(bytes.Buffer)
	_, _, err := client.Users.UploadAvatar(avatar, "avatar.png")
	require.NoError(t, err)
}

func TestListServiceAccounts(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	path := "/api/v4/service_accounts"

	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		mustWriteHTTPResponse(t, w, "testdata/get_serviceaccounts.json")
	})

	serviceaccounts, _, err := client.Users.ListServiceAccounts(&ListServiceAccountsOptions{})
	assert.NoError(t, err)
	want := []*ServiceAccount{
		{
			ID:       114,
			Username: "service_account_33",
			Name:     "Service account user",
		},
		{
			ID:       137,
			Username: "service_account_34",
			Name:     "john doe",
		},
	}
	assert.Equal(t, want, serviceaccounts)
}

func TestUpdateInstanceServiceAccount(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	path := "/api/v4/service_accounts/57"

	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPatch)
		assert.Contains(t, r.Header.Get("Content-Type"), "application/json")
		fmt.Fprint(w, `{
			"id": 57,
			"username": "service_account_6018816a18e515214e0c34c2b33523fc",
			"name": "Updated Service Account",
			"email": "service_account_abc@noreply.gitlab.example.com",
			"unconfirmed_email": "custom_email@example.com"
		}`)
	})

	serviceAccount, _, err := client.Users.UpdateInstanceServiceAccount(57, &UpdateServiceAccountOptions{
		Name:  new("Updated Service Account"),
		Email: new("custom_email@example.com"),
	})
	assert.NoError(t, err)

	want := &ServiceAccount{
		ID:               57,
		Username:         "service_account_6018816a18e515214e0c34c2b33523fc",
		Name:             "Updated Service Account",
		Email:            "service_account_abc@noreply.gitlab.example.com",
		UnconfirmedEmail: "custom_email@example.com",
	}
	assert.Equal(t, want, serviceAccount)
}

func TestUpdateInstanceServiceAccount_External(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		external bool
	}{
		{name: "external true", external: true},
		{name: "external false", external: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mux, client := setup(t)

			mux.HandleFunc("/api/v4/service_accounts/57", func(w http.ResponseWriter, r *http.Request) {
				testMethod(t, r, http.MethodPatch)
				testBodyJSON(t, r, map[string]any{"external": tt.external})
				mustWriteJSONResponse(t, w, map[string]any{"id": 57, "external": tt.external})
			})

			serviceAccount, _, err := client.Users.UpdateInstanceServiceAccount(57, &UpdateServiceAccountOptions{
				External: new(tt.external),
			})
			require.NoError(t, err)
			assert.Equal(t, tt.external, serviceAccount.External)
		})
	}
}

func TestDeleteUserIdentity(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/users/1/identities/google", func(_ http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodDelete)
	})

	resp, err := client.Users.DeleteUserIdentity(1, "google")
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestGetUserStatus(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		uid     any
		path    string
		wantErr error
	}{
		{
			name: "numeric user ID",
			uid:  1,
			path: "/api/v4/users/1/status",
		},
		{
			name: "user name",
			uid:  "johndoe",
			path: "/api/v4/users/johndoe/status",
		},
		{
			name: "user name with @ prefix",
			uid:  "@johndoe",
			path: "/api/v4/users/johndoe/status",
		},
		{
			name:    "invalid uid type",
			uid:     User{ID: 1},
			path:    "/unused",
			wantErr: ErrInvalidIDType,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mux, client := setup(t)

			mux.HandleFunc(tt.path, func(w http.ResponseWriter, r *http.Request) {
				testMethod(t, r, http.MethodGet)
				mustWriteHTTPResponse(t, w, "testdata/get_user_status.json")
			})

			got, _, err := client.Users.GetUserStatus(tt.uid)
			assert.ErrorIs(t, err, tt.wantErr)
			if tt.wantErr != nil {
				return
			}

			want := &UserStatus{
				Emoji:         "red_circle",
				Message:       "Duly swamped",
				Availability:  "busy",
				MessageHTML:   "Duly swamped",
				ClearStatusAt: new(time.Date(2025, time.April, 24, 16, 56, 35, 0, time.UTC)),
			}
			assert.Equal(t, want, got)
		})
	}
}

func TestSetUserStatus(t *testing.T) {
	t.Parallel()

	mux, client := setup(t)

	opts := UserStatusOptions{
		Emoji:            new("red_circle"),
		Message:          new("Duly swamped"),
		Availability:     new(Busy),
		ClearStatusAfter: new(ClearStatusAfter30Minutes),
	}

	mux.HandleFunc("/api/v4/user/status", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		testJSONBody(t, r, `
		{
			"emoji": "red_circle",
			"message": "Duly swamped",
			"availability": "busy",
			"clear_status_after": "30_minutes"
		}`)

		fmt.Fprint(w, `
		{
			"emoji": "red_circle",
			"message": "Duly swamped",
			"availability": "busy",
			"clear_status_at": "2025-04-24T15:02:02.000Z"
		}`)
	})

	got, _, err := client.Users.SetUserStatus(&opts)
	assert.NoError(t, err)

	want := &UserStatus{
		Emoji:         "red_circle",
		Message:       "Duly swamped",
		Availability:  "busy",
		ClearStatusAt: new(time.Date(2025, time.April, 24, 15, 2, 2, 0, time.UTC)),
	}
	assert.Equal(t, 0, want.ClearStatusAt.Nanosecond())
	assert.Equal(t, want, got)
}

func TestListUsersWithPublicEmail(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/users", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)

		// Verify that the public_email parameter is correctly passed
		publicEmail := r.URL.Query().Get("public_email")
		assert.Equal(t, "longcat@example.com", publicEmail)

		mustWriteHTTPResponse(t, w, "testdata/list_users_public_email.json")
	})

	opts := &ListUsersOptions{
		PublicEmail: new("longcat@example.com"),
	}
	users, _, err := client.Users.ListUsers(opts)
	assert.NoError(t, err)

	want := []*User{{
		ID:          1,
		Username:    "example_user",
		Name:        "Example User",
		State:       "active",
		PublicEmail: "longcat@example.com",
		WebURL:      "http://localhost:3000/example_user",
	}}
	assert.Equal(t, want, users)
}

func TestListUsers_CustomAttributesFiltering(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/users", func(w http.ResponseWriter, r *http.Request) {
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

	opt := &ListUsersOptions{
		WithCustomAttributes: new(true),
		CustomAttributes: CustomAttributesFilter{
			"location": "Antarctica",
			"role":     "Developer",
		},
	}

	users, _, err := client.Users.ListUsers(opt)
	require.NoError(t, err)

	want := []*User{{
		ID: 1,
		CustomAttributes: []*CustomAttribute{
			{Key: "location", Value: "Antarctica"},
			{Key: "role", Value: "Developer"},
		},
	}}
	assert.Equal(t, want, users)
}

// TestListUsers_CustomAttributesFiltering_Empty ensures that a nil or empty
// CustomAttributesFilter emits no custom_attributes query parameters (the
// omitempty tag is honored before EncodeValues is dispatched).
func TestListUsers_CustomAttributesFiltering_Empty(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/users", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)

		for key := range r.URL.Query() {
			assert.NotContains(t, key, "custom_attributes",
				"expected no custom_attributes params, got %q", key)
		}

		fmt.Fprint(w, `[{"id": 1}]`)
	})

	for name, opt := range map[string]*ListUsersOptions{
		"nil filter":   {CustomAttributes: nil},
		"empty filter": {CustomAttributes: CustomAttributesFilter{}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			users, _, err := client.Users.ListUsers(opt)
			require.NoError(t, err)
			assert.Equal(t, []*User{{ID: 1}}, users)
		})
	}
}

func TestCreateUserWithViewDiffsFileByFile(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	path := "/api/v4/users"

	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		assert.Contains(t, r.Header.Get("Content-Type"), "application/json")
		assert.NotEqual(t, -1, r.ContentLength)

		// Verify the view_diffs_file_by_file parameter is in the request body
		testJSONBody(t, r, `{
			"email": "user999@example.com",
			"name": "Firstname Lastname",
			"username": "user",
			"view_diffs_file_by_file": true
		}`)

		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `
		{
			"email": "user999@example.com",
			"id": 999,
			"name":"Firstname Lastname",
			"username":"user"
		}`)
	})

	user, _, err := client.Users.CreateUser(&CreateUserOptions{
		Email:               new("user999@example.com"),
		Name:                new("Firstname Lastname"),
		Username:            new("user"),
		ViewDiffsFileByFile: new(true),
	})
	assert.NoError(t, err)

	want := &User{
		Email:    "user999@example.com",
		ID:       999,
		Name:     "Firstname Lastname",
		Username: "user",
	}
	assert.Equal(t, want, user)
}

func TestModifyUserWithViewDiffsFileByFile(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	path := "/api/v4/users/1"

	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		assert.Contains(t, r.Header.Get("Content-Type"), "application/json")
		assert.NotEqual(t, -1, r.ContentLength)

		// Verify the view_diffs_file_by_file parameter is in the request body
		testJSONBody(t, r, `{
			"view_diffs_file_by_file": false
		}`)

		fmt.Fprint(w, `{
			"id": 1,
			"username": "john_smith",
			"email": "john@example.com",
			"name": "John Smith"
		}`)
	})

	user, _, err := client.Users.ModifyUser(1, &ModifyUserOptions{
		ViewDiffsFileByFile: new(false),
	})
	assert.NoError(t, err)

	want := &User{
		ID:       1,
		Username: "john_smith",
		Email:    "john@example.com",
		Name:     "John Smith",
	}
	assert.Equal(t, want, user)
}

func TestModifyUserWithAuditor(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	path := "/api/v4/users/1"

	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		assert.Contains(t, r.Header.Get("Content-Type"), "application/json")
		assert.NotEqual(t, -1, r.ContentLength)

		testJSONBody(t, r, `{
			"auditor": true
		}`)

		fmt.Fprint(w, `{
			"id": 1,
			"username": "john_smith",
			"email": "john@example.com",
			"name": "John Smith",
			"is_auditor": true
		}`)
	})

	user, _, err := client.Users.ModifyUser(1, &ModifyUserOptions{
		Auditor: new(true),
	})
	assert.NoError(t, err)

	want := &User{
		ID:        1,
		Username:  "john_smith",
		Email:     "john@example.com",
		Name:      "John Smith",
		IsAuditor: true,
	}
	assert.Equal(t, want, user)
}

func TestCreateUserWithNewFields(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	path := "/api/v4/users"

	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		assert.Contains(t, r.Header.Get("Content-Type"), "application/json")
		assert.NotEqual(t, -1, r.ContentLength)

		testJSONBody(t, r, `{
			"email": "user999@example.com",
			"name": "Firstname Lastname",
			"username": "user",
			"auditor": true,
			"color_scheme_id": 2,
			"commit_email": "commit@example.com",
			"discord": "discorduser",
			"extra_shared_runners_minutes_limit": 100,
			"github": "githubuser",
			"group_id_for_saml": 1,
			"pronouns": "they/them",
			"shared_runners_minutes_limit": 200
		}`)

		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `{
			"email": "user999@example.com",
			"id": 999,
			"name":"Firstname Lastname",
			"username":"user"
		}`)
	})

	user, _, err := client.Users.CreateUser(&CreateUserOptions{
		Email:                          new("user999@example.com"),
		Name:                           new("Firstname Lastname"),
		Username:                       new("user"),
		Auditor:                        new(true),
		ColorSchemeID:                  new(2),
		CommitEmail:                    new("commit@example.com"),
		Discord:                        new("discorduser"),
		ExtraSharedRunnersMinutesLimit: new(100),
		Github:                         new("githubuser"),
		GroupIDForSAML:                 new(1),
		Pronouns:                       new("they/them"),
		SharedRunnersMinutesLimit:      new(200),
	})
	assert.NoError(t, err)

	want := &User{
		Email:    "user999@example.com",
		ID:       999,
		Name:     "Firstname Lastname",
		Username: "user",
	}
	assert.Equal(t, want, user)
}
