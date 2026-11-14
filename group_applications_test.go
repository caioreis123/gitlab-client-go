//
// Copyright 2026, Miguel Sacristan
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

func TestCreateGroupApplication(t *testing.T) {
	t.Parallel()

	// GIVEN a group with ID 1
	mux, client := setup(t)
	mux.HandleFunc("/api/v4/groups/1/applications",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodPost)
			testBodyJSON(t, r, map[string]any{
				"name":         "testApplication",
				"redirect_uri": "https://example.com/callback",
				"scopes":       "api read_user",
				"confidential": false,
			})
			fmt.Fprint(w, `{
				"id": 1,
				"application_id": "5832fc6e14300a0d962240a8144466eef4ee93ef0d218477e55f11cf12fc3737",
				"application_name": "testApplication",
				"secret": "ee1dd64b6adc89cf7e2c23099301ccc2c61b441064e9324d963c46902a85ec34",
				"callback_url": "https://example.com/callback",
				"confidential": false,
				"scopes": ["api", "read_user"]
			}`)
		})

	// WHEN creating an application owned by the group
	app, _, err := client.GroupApplications.CreateGroupApplication(1, &CreateGroupApplicationOptions{
		Name:         new("testApplication"),
		RedirectURI:  new("https://example.com/callback"),
		Scopes:       new("api read_user"),
		Confidential: new(false),
	})
	require.NoError(t, err)

	// THEN the created application, including the secret, is returned
	want := &Application{
		ID:              1,
		ApplicationID:   "5832fc6e14300a0d962240a8144466eef4ee93ef0d218477e55f11cf12fc3737",
		ApplicationName: "testApplication",
		Secret:          "ee1dd64b6adc89cf7e2c23099301ccc2c61b441064e9324d963c46902a85ec34",
		CallbackURL:     "https://example.com/callback",
		Confidential:    false,
		Scopes:          []string{"api", "read_user"},
	}
	assert.Equal(t, want, app)
}

func TestListGroupApplications(t *testing.T) {
	t.Parallel()

	// GIVEN a group with ID 1 owning one application
	mux, client := setup(t)
	mux.HandleFunc("/api/v4/groups/1/applications",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodGet)
			fmt.Fprint(w, `[{"id":1, "application_name":"testApplication", "callback_url":"https://example.com/callback", "confidential":true, "scopes":["api","read_user"]}]`)
		})

	// WHEN listing the group applications
	apps, _, err := client.GroupApplications.ListGroupApplications(1, &ListGroupApplicationsOptions{})
	require.NoError(t, err)

	// THEN the group's applications are returned, with scopes and without secrets
	want := []*Application{{ID: 1, ApplicationName: "testApplication", CallbackURL: "https://example.com/callback", Confidential: true, Scopes: []string{"api", "read_user"}}}
	assert.Equal(t, want, apps)
}

func TestGetGroupApplication(t *testing.T) {
	t.Parallel()

	// GIVEN a group with ID 1 owning an application with ID 2
	mux, client := setup(t)
	mux.HandleFunc("/api/v4/groups/1/applications/2",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodGet)
			fmt.Fprint(w, `{"id":2, "application_name":"testApplication", "callback_url":"https://example.com/callback", "confidential":true}`)
		})

	// WHEN retrieving the application
	app, _, err := client.GroupApplications.GetGroupApplication(1, 2)
	require.NoError(t, err)

	// THEN the application is returned, without a secret
	want := &Application{ID: 2, ApplicationName: "testApplication", CallbackURL: "https://example.com/callback", Confidential: true}
	assert.Equal(t, want, app)
}

func TestUpdateGroupApplication(t *testing.T) {
	t.Parallel()

	// GIVEN a group with ID 1 owning an application with ID 2
	mux, client := setup(t)
	mux.HandleFunc("/api/v4/groups/1/applications/2",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodPut)
			testBodyJSON(t, r, map[string]any{"name": "updatedName", "scopes": "api read_user"})
			fmt.Fprint(w, `{"id":2, "application_name":"updatedName", "callback_url":"https://example.com/callback", "confidential":true, "scopes":["api","read_user"]}`)
		})

	// WHEN updating the application name and scopes
	app, _, err := client.GroupApplications.UpdateGroupApplication(1, 2, &UpdateGroupApplicationOptions{
		Name:   new("updatedName"),
		Scopes: new("api read_user"),
	})
	require.NoError(t, err)

	// THEN the updated application is returned, with the scopes decoded from the response
	want := &Application{ID: 2, ApplicationName: "updatedName", CallbackURL: "https://example.com/callback", Confidential: true, Scopes: []string{"api", "read_user"}}
	assert.Equal(t, want, app)
}

func TestDeleteGroupApplication(t *testing.T) {
	t.Parallel()

	// GIVEN a group with ID 1 owning an application with ID 2
	mux, client := setup(t)
	mux.HandleFunc("/api/v4/groups/1/applications/2",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodDelete)
			w.WriteHeader(http.StatusNoContent)
		})

	// WHEN deleting the application
	resp, err := client.GroupApplications.DeleteGroupApplication(1, 2)
	require.NoError(t, err)

	// THEN the deletion succeeds with 204 No Content
	assert.Equal(t, http.StatusNoContent, resp.StatusCode)
}

func TestGroupApplicationsWithGroupPath(t *testing.T) {
	t.Parallel()

	// GIVEN a subgroup identified by its full path, which must be URL-encoded
	mux, client := setup(t)
	mux.HandleFunc("/api/v4/groups/my-org%2Fmy-group/applications",
		func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodGet)
			fmt.Fprint(w, `[]`)
		})

	// WHEN listing the group applications by path
	apps, _, err := client.GroupApplications.ListGroupApplications("my-org/my-group", &ListGroupApplicationsOptions{})
	require.NoError(t, err)

	// THEN the request resolves the group by path
	assert.Empty(t, apps)
}
