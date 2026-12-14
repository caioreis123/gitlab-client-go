package gitlab

import (
	"encoding/json"
	"errors"
	"net/http"
	"testing"
	"time"

	retryablehttp "github.com/hashicorp/go-retryablehttp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type artifactCentralTestRequest struct {
	Query     string         `json:"query"`
	Variables map[string]any `json:"variables"`
}

func TestArtifactCentralService_GetArtifactCentral(t *testing.T) {
	t.Parallel()

	// GIVEN an organization activated for Artifact Central
	mux, client := setup(t)

	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		assert.Equal(t, "42", r.Header.Get("X-Gitlab-Organization-Id"))

		var body artifactCentralTestRequest
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.Equal(t, "gid://gitlab/Organizations::Organization/42", body.Variables["id"])

		mustWriteJSONResponse(t, w, map[string]any{
			"data": map[string]any{
				"organization": map[string]any{
					"id": "gid://gitlab/Organizations::Organization/42",
					"artifactCentral": map[string]any{
						"createdAt": "2026-11-02T10:00:00Z",
						"id":        "0d6c4f4e-6c1f-4c55-9d3b-1f2a3b4c5d6e",
						"slug":      "acme",
						"status":    "active",
					},
				},
			},
		})
	})

	// WHEN GetArtifactCentral is called
	ac, resp, err := client.ArtifactCentral.GetArtifactCentral(42)

	// THEN it returns the organization's Artifact Central
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	want := &ArtifactCentral{
		CreatedAt: new(time.Date(2026, time.November, 2, 10, 0, 0, 0, time.UTC)),
		ID:        "0d6c4f4e-6c1f-4c55-9d3b-1f2a3b4c5d6e",
		Slug:      new("acme"),
		Status:    "active",
	}
	assert.Equal(t, want, ac)
}

func TestArtifactCentralService_GetArtifactCentral_UnknownStatus(t *testing.T) {
	t.Parallel()

	// GIVEN an organization whose mapped namespace did not resolve
	mux, client := setup(t)

	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		mustWriteJSONResponse(t, w, map[string]any{
			"data": map[string]any{
				"organization": map[string]any{
					"id": "gid://gitlab/Organizations::Organization/42",
					"artifactCentral": map[string]any{
						"createdAt": nil,
						"id":        "0d6c4f4e-6c1f-4c55-9d3b-1f2a3b4c5d6e",
						"slug":      nil,
						"status":    "unknown",
					},
				},
			},
		})
	})

	// WHEN GetArtifactCentral is called
	ac, _, err := client.ArtifactCentral.GetArtifactCentral(42)

	// THEN the null fields decode to nil
	require.NoError(t, err)
	want := &ArtifactCentral{
		ID:     "0d6c4f4e-6c1f-4c55-9d3b-1f2a3b4c5d6e",
		Status: "unknown",
	}
	assert.Equal(t, want, ac)
}

func TestArtifactCentralService_GetArtifactCentral_OrganizationMissing(t *testing.T) {
	t.Parallel()

	// GIVEN GitLab returns no organization for the ID
	mux, client := setup(t)

	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		mustWriteJSONResponse(t, w, map[string]any{
			"data": map[string]any{"organization": nil},
		})
	})

	// WHEN GetArtifactCentral is called
	ac, _, err := client.ArtifactCentral.GetArtifactCentral(42)

	// THEN it returns ErrNotFound
	require.ErrorIs(t, err, ErrNotFound)
	assert.Nil(t, ac)
}

func TestArtifactCentralService_GetArtifactCentral_OrganizationRefused(t *testing.T) {
	t.Parallel()

	// GIVEN GitLab refuses an organization the token cannot read, with a
	// null organization and a top-level error at its path
	mux, client := setup(t)

	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		mustWriteJSONResponse(t, w, map[string]any{
			"data": map[string]any{"organization": nil},
			"errors": []map[string]any{{
				"message": "The resource that you are attempting to access does not exist or you don't have permission to perform this action",
				"path":    []any{"organization"},
			}},
		})
	})

	// WHEN GetArtifactCentral is called
	ac, _, err := client.ArtifactCentral.GetArtifactCentral(42)

	// THEN it returns an error matching ErrNotFound that keeps GitLab's message
	require.ErrorIs(t, err, ErrNotFound)
	var gqlErr *GraphQLResponseError
	require.ErrorAs(t, err, &gqlErr)
	assert.ErrorContains(t, err, "don't have permission")
	assert.Nil(t, ac)
}

func TestArtifactCentralService_GetArtifactCentral_DifferentOrganization(t *testing.T) {
	t.Parallel()

	// GIVEN GitLab returns an organization with another ID
	mux, client := setup(t)

	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		mustWriteJSONResponse(t, w, map[string]any{
			"data": map[string]any{
				"organization": map[string]any{
					"id": "gid://gitlab/Organizations::Organization/1",
					"artifactCentral": map[string]any{
						"id":     "0d6c4f4e-6c1f-4c55-9d3b-1f2a3b4c5d6e",
						"status": "active",
					},
				},
			},
		})
	})

	// WHEN GetArtifactCentral is called
	ac, _, err := client.ArtifactCentral.GetArtifactCentral(42)

	// THEN it returns ErrNotFound instead of the other organization's data
	require.ErrorIs(t, err, ErrNotFound)
	assert.Nil(t, ac)
}

func TestArtifactCentralService_GetArtifactCentral_NotAvailable(t *testing.T) {
	t.Parallel()

	// GIVEN an organization with no readable Artifact Central
	mux, client := setup(t)

	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		mustWriteJSONResponse(t, w, map[string]any{
			"data": map[string]any{
				"organization": map[string]any{
					"id":              "gid://gitlab/Organizations::Organization/42",
					"artifactCentral": nil,
				},
			},
		})
	})

	// WHEN GetArtifactCentral is called
	ac, _, err := client.ArtifactCentral.GetArtifactCentral(42)

	// THEN it returns ErrArtifactCentralNotAvailable, not ErrNotFound
	require.ErrorIs(t, err, ErrArtifactCentralNotAvailable)
	require.NotErrorIs(t, err, ErrNotFound)
	assert.Nil(t, ac)
}

func TestArtifactCentralService_GetArtifactCentral_HeaderMatchesNoOrganization(t *testing.T) {
	t.Parallel()

	// GIVEN GitLab answers 404 because the header matches no organization
	mux, client := setup(t)

	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, err := w.Write([]byte(`{"errors":[{"message":"X-GitLab-Organization-ID matches no organization"}]}`))
		assert.NoError(t, err)
	})

	// WHEN GetArtifactCentral is called
	ac, resp, err := client.ArtifactCentral.GetArtifactCentral(42)

	// THEN it returns an error matching ErrNotFound
	require.ErrorIs(t, err, ErrNotFound)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	assert.Nil(t, ac)
}

func TestArtifactCentralService_GetArtifactCentral_TopLevelErrors(t *testing.T) {
	t.Parallel()

	// GIVEN GitLab rejects the query with HTTP 200 and a top-level error
	// whose path holds a list index
	mux, client := setup(t)

	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		mustWriteJSONResponse(t, w, map[string]any{
			"data": nil,
			"errors": []map[string]any{{
				"message": "boom",
				"path":    []any{"organization", "artifactCentral", 0, "id"},
			}},
		})
	})

	// WHEN GetArtifactCentral is called
	ac, _, err := client.ArtifactCentral.GetArtifactCentral(42)

	// THEN it returns a GraphQLResponseError with GitLab's message
	var gqlErr *GraphQLResponseError
	require.ErrorAs(t, err, &gqlErr)
	assert.ErrorContains(t, err, "boom")
	require.NotErrorIs(t, err, ErrNotFound)
	assert.Nil(t, ac)
}

func TestArtifactCentralService_GetArtifactCentral_HeaderOverridesCallerHeader(t *testing.T) {
	t.Parallel()

	// GIVEN a caller that passes its own organization header
	mux, client := setup(t)

	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		assert.Equal(t, "42", r.Header.Get("X-Gitlab-Organization-Id"))
		mustWriteJSONResponse(t, w, map[string]any{
			"data": map[string]any{"organization": nil},
		})
	})

	// WHEN GetArtifactCentral is called for another organization
	_, _, err := client.ArtifactCentral.GetArtifactCentral(42,
		WithHeader(ArtifactCentralOrganizationHeader, "1"),
	)

	// THEN the header names the organization queried
	require.ErrorIs(t, err, ErrNotFound)
}

func TestArtifactCentralService_GetArtifactCentral_HeaderOnlyOnThisRequest(t *testing.T) {
	t.Parallel()

	// GIVEN a client that sends an Artifact Central request, then another
	// GraphQL request
	mux, client := setup(t)

	var headers []string
	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		headers = append(headers, r.Header.Get("X-Gitlab-Organization-Id"))
		mustWriteJSONResponse(t, w, map[string]any{
			"data": map[string]any{"organization": nil},
		})
	})

	// WHEN both requests are sent
	_, _, err := client.ArtifactCentral.GetArtifactCentral(9)
	require.ErrorIs(t, err, ErrNotFound)
	var response map[string]any
	_, err = client.GraphQL.Do(GraphQLQuery{Query: "query { currentUser { id } }"}, &response)
	require.NoError(t, err)

	// THEN only the Artifact Central request carries the header
	assert.Equal(t, []string{"9", ""}, headers)
}

func TestArtifactCentralService_GetArtifactCentral_RequestOptionError(t *testing.T) {
	t.Parallel()

	// GIVEN a request option that fails
	_, client := setup(t)
	errOption := errors.New("option failed")

	// WHEN GetArtifactCentral is called with it
	ac, _, err := client.ArtifactCentral.GetArtifactCentral(42,
		func(*retryablehttp.Request) error { return errOption },
	)

	// THEN it returns the option's error
	require.ErrorIs(t, err, errOption)
	assert.Nil(t, ac)
}
