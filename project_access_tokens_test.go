//
// Copyright 2021, Patrick Webster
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
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestListProjectAccessTokens(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/access_tokens", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		mustWriteHTTPResponse(t, w, "testdata/list_project_access_tokens.json")
	})

	projectAccessTokens, _, err := client.ProjectAccessTokens.ListProjectAccessTokens(1, &ListProjectAccessTokensOptions{State: new("active"), ListOptions: ListOptions{Page: 1, PerPage: 20}})
	require.NoError(t, err)

	want := []*ProjectAccessToken{
		{
			PersonalAccessToken: PersonalAccessToken{
				ID:          1876,
				UserID:      2453,
				Active:      true,
				Name:        "token 10",
				Description: "Describe token 10",
				Scopes:      []string{"api", "read_api", "read_repository", "write_repository"},
				CreatedAt:   mustParseTime("2021-03-09T21:11:47.271Z"),
				LastUsedAt:  mustParseTime("2021-03-10T21:11:47.271Z"),
				Revoked:     false,
			},
			AccessLevel: AccessLevelValue(40),
		},
		{
			PersonalAccessToken: PersonalAccessToken{
				ID:          1877,
				UserID:      2456,
				Active:      true,
				Name:        "token 8",
				Description: "Describe token 8",
				Scopes:      []string{"api", "read_api", "read_repository", "write_repository"},
				CreatedAt:   mustParseTime("2021-03-09T21:11:47.340Z"),
				Revoked:     false,
			},
			AccessLevel: AccessLevelValue(30),
		},
	}

	assert.Equal(t, want, projectAccessTokens)
}

func TestGetProjectAccessToken(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/access_tokens/1", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		mustWriteHTTPResponse(t, w, "testdata/get_project_access_token.json")
	})

	projectAccessToken, _, err := client.ProjectAccessTokens.GetProjectAccessToken(1, 1)
	require.NoError(t, err)

	want := &ProjectAccessToken{
		PersonalAccessToken: PersonalAccessToken{
			ID:          1,
			UserID:      2453,
			Active:      true,
			Name:        "token 10",
			Description: "Describe token 10",
			Scopes:      []string{"api", "read_api", "read_repository", "write_repository"},
			CreatedAt:   mustParseTime("2021-03-09T21:11:47.271Z"),
			Revoked:     false,
		},
		AccessLevel: AccessLevelValue(40),
	}

	assert.Equal(t, want, projectAccessToken)
}

func TestCreateProjectAccessToken(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/access_tokens", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		mustWriteHTTPResponse(t, w, "testdata/create_project_access_token.json")
	})

	projectAccessToken, _, err := client.ProjectAccessTokens.CreateProjectAccessToken(1, nil)
	require.NoError(t, err)

	want := &ProjectAccessToken{
		PersonalAccessToken: PersonalAccessToken{
			ID:          1876,
			UserID:      2453,
			Active:      true,
			Name:        "token 10",
			Description: "Describe token 10",
			Scopes:      []string{"api", "read_api", "read_repository", "write_repository"},
			CreatedAt:   mustParseTime("2021-03-09T21:11:47.271Z"),
			Revoked:     false,
			Token:       "2UsevZE1x1ZdFZW4MNzH",
			ExpiresAt:   nil,
		},
		AccessLevel: AccessLevelValue(40),
	}

	assert.Equal(t, want, projectAccessToken)
}

func TestRotateProjectAccessToken(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)
	mux.HandleFunc("/api/v4/projects/1/access_tokens/42/rotate", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		mustWriteHTTPResponse(t, w, "testdata/rotate_project_access_token.json")
	})

	expiration := ISOTime(time.Date(2023, time.August, 15, 0, 0, 0, 0, time.UTC))
	opts := &RotateProjectAccessTokenOptions{ExpiresAt: &expiration}
	rotatedToken, _, err := client.ProjectAccessTokens.RotateProjectAccessToken(1, 42, opts)
	require.NoError(t, err)

	want := &ProjectAccessToken{
		PersonalAccessToken: PersonalAccessToken{
			ID:          42,
			UserID:      1337,
			Active:      true,
			Name:        "Rotated Token",
			Description: "Describe rotated token",
			Scopes:      []string{"api"},
			ExpiresAt:   &expiration,
			CreatedAt:   mustParseTime("2023-08-01T15:00:00.000Z"),
			Revoked:     false,
			Token:       "s3cr3t",
		},
		AccessLevel: AccessLevelValue(30),
	}

	assert.Equal(t, want, rotatedToken)
}

func TestRotateProjectAccessTokenSelf(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)
	mux.HandleFunc("/api/v4/projects/1/access_tokens/self/rotate", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		mustWriteHTTPResponse(t, w, "testdata/rotate_project_access_token.json")
	})

	expiration := ISOTime(time.Date(2023, time.August, 15, 0, 0, 0, 0, time.UTC))
	opts := &RotateProjectAccessTokenOptions{ExpiresAt: &expiration}
	rotatedToken, _, err := client.ProjectAccessTokens.RotateProjectAccessTokenSelf(1, opts)
	require.NoError(t, err)

	want := &ProjectAccessToken{
		PersonalAccessToken: PersonalAccessToken{
			ID:          42,
			UserID:      1337,
			Active:      true,
			Name:        "Rotated Token",
			Description: "Describe rotated token",
			Scopes:      []string{"api"},
			ExpiresAt:   &expiration,
			CreatedAt:   mustParseTime("2023-08-01T15:00:00.000Z"),
			Revoked:     false,
			Token:       "s3cr3t",
		},
		AccessLevel: AccessLevelValue(30),
	}

	assert.Equal(t, want, rotatedToken)
}

func TestRevokeProjectAccessToken(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/access_tokens/1234", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodDelete)
	})

	_, err := client.ProjectAccessTokens.RevokeProjectAccessToken("1", 1234)
	require.NoError(t, err)
}

func TestListProjectAccessTokens_queryParams(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/access_tokens", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testParam(t, r, "state", "active")
		testParam(t, r, "page", "1")
		testParam(t, r, "per_page", "20")
		mustWriteHTTPResponse(t, w, "testdata/list_project_access_tokens.json")
	})

	// GIVEN a state filter and paging options
	opt := &ListProjectAccessTokensOptions{State: new("active"), ListOptions: ListOptions{Page: 1, PerPage: 20}}

	// WHEN listing the project access tokens
	tokens, _, err := client.ProjectAccessTokens.ListProjectAccessTokens(1, opt)

	// THEN each option is sent exactly once
	require.NoError(t, err)
	assert.Len(t, tokens, 2)
}

func TestCreateProjectAccessToken_body(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/access_tokens", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		testBodyJSON(t, r, map[string]any{
			"name":         "token 10",
			"description":  "Describe token 10",
			"scopes":       []any{"api", "read_api"},
			"access_level": float64(40),
			"expires_at":   "2023-08-15",
		})
		mustWriteHTTPResponse(t, w, "testdata/create_project_access_token.json")
	})

	// GIVEN options with every field set
	expiration := ISOTime(time.Date(2023, time.August, 15, 0, 0, 0, 0, time.UTC))
	opt := &CreateProjectAccessTokenOptions{
		Name:        new("token 10"),
		Description: new("Describe token 10"),
		Scopes:      &[]string{"api", "read_api"},
		AccessLevel: new(MaintainerPermissions),
		ExpiresAt:   &expiration,
	}

	// WHEN creating the token
	token, _, err := client.ProjectAccessTokens.CreateProjectAccessToken(1, opt)

	// THEN the expiry is sent as a date-only string
	require.NoError(t, err)
	assert.Equal(t, "2UsevZE1x1ZdFZW4MNzH", token.Token)
}

func TestRotateProjectAccessToken_body(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		path   string
		rotate func(c *Client, opt *RotateProjectAccessTokenOptions) (*ProjectAccessToken, *Response, error)
	}{
		{
			name: "by ID",
			path: "/api/v4/projects/1/access_tokens/42/rotate",
			rotate: func(c *Client, opt *RotateProjectAccessTokenOptions) (*ProjectAccessToken, *Response, error) {
				return c.ProjectAccessTokens.RotateProjectAccessToken(1, 42, opt)
			},
		},
		{
			name: "self",
			path: "/api/v4/projects/1/access_tokens/self/rotate",
			rotate: func(c *Client, opt *RotateProjectAccessTokenOptions) (*ProjectAccessToken, *Response, error) {
				return c.ProjectAccessTokens.RotateProjectAccessTokenSelf(1, opt)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			mux, client := setup(t)

			mux.HandleFunc(tt.path, func(w http.ResponseWriter, r *http.Request) {
				testMethod(t, r, http.MethodPost)
				testBodyJSON(t, r, map[string]any{"expires_at": "2023-08-15"})
				mustWriteHTTPResponse(t, w, "testdata/rotate_project_access_token.json")
			})

			// GIVEN an expiry date
			expiration := ISOTime(time.Date(2023, time.August, 15, 0, 0, 0, 0, time.UTC))
			opt := &RotateProjectAccessTokenOptions{ExpiresAt: &expiration}

			// WHEN rotating the token
			token, _, err := tt.rotate(client, opt)

			// THEN the expiry is the only body field, as a date-only string
			require.NoError(t, err)
			assert.Equal(t, "s3cr3t", token.Token)
		})
	}
}

func TestProjectAccessTokens_errors(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/3/access_tokens", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "404 Not Found", http.StatusNotFound)
	})

	// GIVEN an invalid project ID type
	// WHEN calling the write and list methods
	// THEN ErrInvalidIDType is returned and no request is made
	_, resp, err := client.ProjectAccessTokens.ListProjectAccessTokens(1.01, nil)
	require.ErrorIs(t, err, ErrInvalidIDType)
	require.Nil(t, resp)

	_, resp, err = client.ProjectAccessTokens.CreateProjectAccessToken(1.01, nil)
	require.ErrorIs(t, err, ErrInvalidIDType)
	require.Nil(t, resp)

	// GIVEN a failing request option
	_, resp, err = client.ProjectAccessTokens.CreateProjectAccessToken(1, nil, errorOption)
	require.ErrorIs(t, err, errRequestOptionFunc)
	require.Nil(t, resp)

	// GIVEN a project that does not exist
	// THEN a 404 is surfaced
	_, resp, err = client.ProjectAccessTokens.CreateProjectAccessToken(3, nil)
	require.Error(t, err)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
}
