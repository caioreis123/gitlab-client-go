package gitlab

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testGraphQLRequestBody asserts that the request body sent to the GraphQL
// endpoint exactly matches want's query and variables.
func testGraphQLRequestBody(t *testing.T, r *http.Request, want GraphQLQuery) {
	t.Helper()

	body, err := json.Marshal(want)
	require.NoError(t, err)
	testJSONBody(t, r, string(body))
}

func TestGraphQL_Do_Success(t *testing.T) {
	t.Parallel()

	// GIVEN
	mux, client := setup(t)
	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		testJSONBody(t, r, `{ "query": "query { project(fullPath: \"gitlab-org/gitlab\") { id } }" }`)
		fmt.Fprint(w, `
			{
				"data": {
					"project": {
						"id": "any-id"
					}
				}
			}
		`)
	})

	// WHEN
	var response struct {
		Data struct {
			Project struct {
				ID string `json:"id"`
			} `json:"project"`
		} `json:"data"`
	}
	_, err := client.GraphQL.Do(GraphQLQuery{Query: `query { project(fullPath: "gitlab-org/gitlab") { id } }`}, &response)

	// THEN
	require.NoError(t, err)
	assert.Equal(t, "any-id", response.Data.Project.ID)
}

func TestGraphQL_Do_Success_With_Subpath(t *testing.T) {
	t.Parallel()

	// GIVEN
	mux, client := setupOnSubpath(t, "/subpath")
	mux.HandleFunc("/subpath/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		testJSONBody(t, r, `{ "query": "query { project(fullPath: \"gitlab-org/gitlab\") { id } }" }`)
		fmt.Fprint(w, `
			{
				"data": {
					"project": {
						"id": "any-id"
					}
				}
			}
		`)
	})

	// WHEN
	var response struct {
		Data struct {
			Project struct {
				ID string `json:"id"`
			} `json:"project"`
		} `json:"data"`
	}
	_, err := client.GraphQL.Do(GraphQLQuery{Query: `query { project(fullPath: "gitlab-org/gitlab") { id } }`}, &response)

	// THEN
	require.NoError(t, err)
	assert.Equal(t, "any-id", response.Data.Project.ID)
}

func TestGraphQL_Do_Success_With_Variables(t *testing.T) {
	t.Parallel()

	// GIVEN
	mux, client := setup(t)
	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		testJSONBody(t, r, `{ "query": "query ($projectPath: ID!) { project(fullPath: $projectPath) { id } }", "variables": { "projectPath": "gitlab-org/gitlab" } }`)
		fmt.Fprint(w, `
			{
				"data": {
					"project": {
						"id": "any-id"
					}
				}
			}
		`)
	})

	// WHEN
	var response struct {
		Data struct {
			Project struct {
				ID string `json:"id"`
			} `json:"project"`
		} `json:"data"`
	}
	_, err := client.GraphQL.Do(
		GraphQLQuery{
			Query:     `query ($projectPath: ID!) { project(fullPath: $projectPath) { id } }`,
			Variables: map[string]any{"projectPath": "gitlab-org/gitlab"},
		},
		&response)

	// THEN
	require.NoError(t, err)
	assert.Equal(t, "any-id", response.Data.Project.ID)
}

// mutationErrorsResponse is the response shape shared by the upload tests,
// which all send a mutation and only care that it was accepted.
type mutationErrorsResponse struct {
	Data struct {
		AchievementsCreate struct {
			Errors []string `json:"errors"`
		} `json:"achievementsCreate"`
	} `json:"data"`
}

const (
	uploadTestMutation     = `mutation ($input: AchievementsCreateInput!) { achievementsCreate(input: $input) { errors } }`
	uploadListTestMutation = `mutation ($files: [Upload!]!) { designManagementUpload(files: $files) { errors } }`
)

// newTestUpload returns an upload of content, failing the test if it cannot
// be created.
func newTestUpload(t *testing.T, content, filename, contentType string) *GraphQLUpload {
	t.Helper()

	upload, err := NewGraphQLUpload(strings.NewReader(content), filename, contentType)
	require.NoError(t, err)

	return upload
}

// readUploadPart returns the content and header of the multipart file part
// with the given name.
func readUploadPart(t *testing.T, r *http.Request, name string) (string, *multipart.FileHeader) {
	t.Helper()

	file, header, err := r.FormFile(name)
	require.NoError(t, err)
	defer file.Close()

	content, err := io.ReadAll(file)
	require.NoError(t, err)

	return string(content), header
}

func TestGraphQL_Do_Success_With_FileUpload(t *testing.T) {
	t.Parallel()

	// GIVEN a query holding an upload in its variables
	mux, client := setup(t)
	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		assert.Contains(t, r.Header.Get("Content-Type"), "multipart/form-data;")

		if !assert.NoError(t, r.ParseMultipartForm(1<<20)) {
			return
		}

		// THEN the upload is sent as null in the operations, pointed at by the
		// map, and carried by its own part
		assert.JSONEq(t,
			`{ "query": "`+uploadTestMutation+`", "variables": { "input": { "avatar": null, "name": "First Commit" } } }`,
			r.FormValue("operations"),
		)
		assert.JSONEq(t, `{ "0": ["variables.input.avatar"] }`, r.FormValue("map"))

		content, header := readUploadPart(t, r, "0")
		assert.Equal(t, "fake-avatar-bytes", content)
		assert.Equal(t, "avatar.png", header.Filename)
		assert.Equal(t, "image/png", header.Header.Get("Content-Type"))

		fmt.Fprint(w, `{ "data": { "achievementsCreate": { "errors": [] } } }`)
	})

	// WHEN
	var response mutationErrorsResponse
	_, err := client.GraphQL.Do(
		GraphQLQuery{
			Query: uploadTestMutation,
			Variables: map[string]any{
				"input": map[string]any{
					"name":   "First Commit",
					"avatar": newTestUpload(t, "fake-avatar-bytes", "avatar.png", "image/png"),
				},
			},
		},
		&response)

	// THEN
	require.NoError(t, err)
	assert.Empty(t, response.Data.AchievementsCreate.Errors)
}

func TestGraphQL_Do_FileUpload_MultipleFiles(t *testing.T) {
	t.Parallel()

	// GIVEN a query holding two uploads, one of them without a content type
	mux, client := setup(t)
	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		if !assert.NoError(t, r.ParseMultipartForm(1<<20)) {
			return
		}

		// THEN each upload gets its own part, numbered by sorted path so that
		// the parts are the same on every run
		assert.JSONEq(t, `{
			"0": ["variables.input.attachment"],
			"1": ["variables.input.avatar"]
		}`, r.FormValue("map"))

		attachment, attachmentHeader := readUploadPart(t, r, "0")
		assert.Equal(t, "attachment-bytes", attachment)
		// AND an upload without a content type falls back to a generic one
		assert.Equal(t, "application/octet-stream", attachmentHeader.Header.Get("Content-Type"))

		avatar, avatarHeader := readUploadPart(t, r, "1")
		assert.Equal(t, "avatar-bytes", avatar)
		assert.Equal(t, "image/png", avatarHeader.Header.Get("Content-Type"))

		fmt.Fprint(w, `{ "data": { "achievementsCreate": { "errors": [] } } }`)
	})

	// WHEN
	var response mutationErrorsResponse
	_, err := client.GraphQL.Do(
		GraphQLQuery{
			Query: uploadTestMutation,
			Variables: map[string]any{
				"input": map[string]any{
					"avatar":     newTestUpload(t, "avatar-bytes", "avatar.png", "image/png"),
					"attachment": newTestUpload(t, "attachment-bytes", "attachment.bin", ""),
				},
			},
		},
		&response)

	// THEN
	require.NoError(t, err)
}

func TestGraphQL_Do_FileUpload_ListVariable(t *testing.T) {
	t.Parallel()

	// GIVEN a query whose variable is a list of uploads
	mux, client := setup(t)
	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		if !assert.NoError(t, r.ParseMultipartForm(1<<20)) {
			return
		}

		// THEN the list keeps its length in the operations, with every element
		// nulled out and mapped by index
		assert.JSONEq(t,
			`{ "query": "`+uploadListTestMutation+`", "variables": { "files": [null, null] } }`,
			r.FormValue("operations"),
		)
		assert.JSONEq(t, `{
			"0": ["variables.files.0"],
			"1": ["variables.files.1"]
		}`, r.FormValue("map"))

		first, _ := readUploadPart(t, r, "0")
		assert.Equal(t, "first", first)
		second, _ := readUploadPart(t, r, "1")
		assert.Equal(t, "second", second)

		fmt.Fprint(w, `{ "data": { "achievementsCreate": { "errors": [] } } }`)
	})

	// WHEN
	var response mutationErrorsResponse
	_, err := client.GraphQL.Do(
		GraphQLQuery{
			Query: uploadListTestMutation,
			Variables: map[string]any{
				"files": []*GraphQLUpload{
					newTestUpload(t, "first", "first.png", ""),
					newTestUpload(t, "second", "second.png", ""),
				},
			},
		},
		&response)

	// THEN
	require.NoError(t, err)
}

func TestGraphQL_Do_FileUpload_SharedUpload(t *testing.T) {
	t.Parallel()

	// GIVEN one upload used by two variables
	upload := newTestUpload(t, "shared-bytes", "shared.png", "")

	mux, client := setup(t)
	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		if !assert.NoError(t, r.ParseMultipartForm(1<<20)) {
			return
		}

		// THEN its content is sent once, with both paths pointing at it
		assert.JSONEq(t, `{ "0": ["variables.avatar", "variables.logo"] }`, r.FormValue("map"))

		content, _ := readUploadPart(t, r, "0")
		assert.Equal(t, "shared-bytes", content)

		_, _, err := r.FormFile("1")
		assert.Error(t, err)

		fmt.Fprint(w, `{ "data": { "achievementsCreate": { "errors": [] } } }`)
	})

	// WHEN
	var response mutationErrorsResponse
	_, err := client.GraphQL.Do(
		GraphQLQuery{
			Variables: map[string]any{"avatar": upload, "logo": upload},
		},
		&response)

	// THEN
	require.NoError(t, err)
}

func TestNewGraphQLUpload(t *testing.T) {
	t.Parallel()

	t.Run("defaults the content type", func(t *testing.T) {
		t.Parallel()

		// WHEN an upload is created without a content type
		upload, err := NewGraphQLUpload(strings.NewReader("avatar-bytes"), "avatar.png", "")

		// THEN it falls back to a generic one and keeps a copy of the content
		require.NoError(t, err)
		assert.Equal(t, "avatar.png", upload.filename)
		assert.Equal(t, "application/octet-stream", upload.contentType)
		assert.Equal(t, "avatar-bytes", string(upload.content))
	})

	tests := []struct {
		name     string
		content  io.Reader
		filename string
		wantErr  string
	}{
		{
			name:     "missing content",
			filename: "avatar.png",
			wantErr:  `GraphQL upload "avatar.png" has no content`,
		},
		{
			name:    "missing filename",
			content: strings.NewReader("avatar-bytes"),
			wantErr: "GraphQL upload has no filename",
		},
		{
			name:     "unreadable content",
			content:  iotest.ErrReader(errors.New("broken content")),
			filename: "avatar.png",
			wantErr:  `failed to read content of GraphQL upload "avatar.png": broken content`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// WHEN an upload that cannot be sent is created
			upload, err := NewGraphQLUpload(tt.content, tt.filename, "")

			// THEN it is rejected right away, rather than when a query using
			// it is sent
			require.EqualError(t, err, tt.wantErr)
			assert.Nil(t, upload)
		})
	}
}

func TestGraphQL_Do_FileUpload_UploadWithoutConstructor(t *testing.T) {
	t.Parallel()

	// GIVEN an upload that was not created by NewGraphQLUpload, and so holds
	// nothing to send
	mux, client := setup(t)
	mux.HandleFunc("/api/graphql", func(_ http.ResponseWriter, _ *http.Request) {
		assert.Fail(t, "no request should be sent for an invalid upload")
	})

	// WHEN
	_, err := client.GraphQL.Do(
		GraphQLQuery{
			Query:     uploadTestMutation,
			Variables: map[string]any{"input": map[string]any{"avatar": &GraphQLUpload{}}},
		},
		nil)

	// THEN the query fails before anything is sent
	require.Error(t, err)
	assert.Contains(t, err.Error(), "GraphQL upload at variables.input.avatar was not created with NewGraphQLUpload")
}

func TestGraphQL_Do_FileUpload_UploadIsReusable(t *testing.T) {
	t.Parallel()

	// GIVEN an upload sent by two separate queries
	var contents []string
	mux, client := setup(t)
	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		if !assert.NoError(t, r.ParseMultipartForm(1<<20)) {
			return
		}
		content, _ := readUploadPart(t, r, "0")
		contents = append(contents, content)

		fmt.Fprint(w, `{ "data": { "achievementsCreate": { "errors": [] } } }`)
	})

	upload := newTestUpload(t, "fake-avatar-bytes", "avatar.png", "")
	query := GraphQLQuery{
		Query:     uploadTestMutation,
		Variables: map[string]any{"input": map[string]any{"avatar": upload}},
	}

	// WHEN
	var response mutationErrorsResponse
	_, err := client.GraphQL.Do(query, &response)
	require.NoError(t, err)

	_, err = client.GraphQL.Do(query, &response)
	require.NoError(t, err)

	// THEN both requests carry the file, as the upload holds its own copy of
	// the content instead of a reader that is drained by the first query
	assert.Equal(t, []string{"fake-avatar-bytes", "fake-avatar-bytes"}, contents)
}

func TestGraphQL_Do_FileUpload_RetriedRequestReplaysBody(t *testing.T) {
	t.Parallel()

	// GIVEN a server that fails the first attempt
	var bodies []string
	mux, client := setup(t)
	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if !assert.NoError(t, err) {
			return
		}
		bodies = append(bodies, string(body))

		if len(bodies) == 1 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		fmt.Fprint(w, `{ "data": { "achievementsCreate": { "errors": [] } } }`)
	})

	// WHEN
	var response mutationErrorsResponse
	_, err := client.GraphQL.Do(
		GraphQLQuery{
			Query: uploadTestMutation,
			Variables: map[string]any{
				"input": map[string]any{
					"avatar": newTestUpload(t, "fake-avatar-bytes", "avatar.png", ""),
				},
			},
		},
		&response)

	// THEN the retried request carries the same multipart body
	require.NoError(t, err)
	require.Len(t, bodies, 2)
	assert.Equal(t, bodies[0], bodies[1])
	assert.Contains(t, bodies[1], "fake-avatar-bytes")
}

func TestGraphQL_Do_ErrorWithMessages(t *testing.T) {
	t.Parallel()

	// GIVEN
	mux, client := setup(t)
	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, `{"errors": [{"message": "bad request"}]}`)
	})

	// WHEN
	var response struct {
		Data struct {
			Project struct {
				ID string `json:"id"`
			} `json:"project"`
		} `json:"data"`
	}
	_, err := client.GraphQL.Do(GraphQLQuery{Query: `query { project(fullPath: "gitlab-org/gitlab") { id } }`}, &response)

	// THEN
	assert.ErrorContains(t, err, "GraphQL errors: bad request")
}

func TestGraphQL_Do_ErrorNoMessages(t *testing.T) {
	t.Parallel()

	// GIVEN
	mux, client := setup(t)
	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, `{"key": "whuat"}`)
	})

	// WHEN
	var response struct {
		Data struct {
			Project struct {
				ID string `json:"id"`
			} `json:"project"`
		} `json:"data"`
	}
	_, err := client.GraphQL.Do(GraphQLQuery{Query: `query { project(fullPath: "gitlab-org/gitlab") { id } }`}, &response)

	// THEN
	assert.ErrorContains(t, err, `{key: whuat} (no additional error messages)`)
}

func TestGraphQLResponseError_Error_errWithMessages(t *testing.T) {
	t.Parallel()

	// GIVEN a GraphQLResponseError with Err and two GraphQL error messages
	gqlErr := &GraphQLResponseError{
		Err: errors.New("query failed"),
		Errors: GenericGraphQLErrors{Errors: []struct {
			Message string `json:"message"`
		}{{Message: "first"}, {Message: "second"}}},
	}

	// WHEN its message is read
	got := gqlErr.Error()

	// THEN it reports Err followed by the messages
	assert.Equal(t, "query failed (GraphQL errors: first, second)", got)
}

func TestGraphQLResponseError_Error_noErrWithMessages(t *testing.T) {
	t.Parallel()

	// GIVEN a GraphQLResponseError without Err and with two GraphQL error
	// messages
	gqlErr := &GraphQLResponseError{
		Errors: GenericGraphQLErrors{Errors: []struct {
			Message string `json:"message"`
		}{{Message: "first"}, {Message: "second"}}},
	}

	// WHEN its message is read
	var got string
	require.NotPanics(t, func() { got = gqlErr.Error() })

	// THEN it reports the stand-in for Err followed by the messages
	assert.Equal(t, "GraphQL request failed (GraphQL errors: first, second)", got)
}

func TestGraphQLResponseError_Error_noErrWithoutMessages(t *testing.T) {
	t.Parallel()

	// GIVEN a GraphQLResponseError without Err or GraphQL error messages
	gqlErr := &GraphQLResponseError{}

	// WHEN its message is read
	var got string
	require.NotPanics(t, func() { got = gqlErr.Error() })

	// THEN it reports the stand-in for Err
	assert.Equal(t, "GraphQL request failed (no additional error messages)", got)
}

func TestGraphQL_Do_NotFoundWithJSONBody(t *testing.T) {
	t.Parallel()

	// GIVEN a default client and a GraphQL endpoint that answers with a 404
	// and a JSON body
	mux, client := setup(t)
	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprint(w, `{"message":"404 Not Found"}`)
	})

	// WHEN a query is sent
	var response struct{}
	_, err := client.GraphQL.Do(GraphQLQuery{Query: `query { currentUser { id } }`}, &response)

	// THEN the error wraps the shared ErrNotFound, as before
	require.ErrorIs(t, err, ErrNotFound)
	assert.True(t, HasStatusCode(err, http.StatusNotFound))
	assert.Equal(t, http.StatusNotFound, StatusCode(err))
	assert.EqualError(t, err, "failed to execute GraphQL query: 404 Not Found")
}

func TestGraphQL_Do_NotFoundWithJSONBodyAndDetailedNotFound(t *testing.T) {
	t.Parallel()

	// GIVEN a client built with WithDetailedNotFoundErrors and a GraphQL
	// endpoint that answers with a 404 and a JSON body
	mux, client := setup(t, WithDetailedNotFoundErrors())
	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprint(w, `{"message":"404 Not Found"}`)
	})

	// WHEN a query is sent
	var response struct{}
	_, err := client.GraphQL.Do(GraphQLQuery{Query: `query { currentUser { id } }`}, &response)

	// THEN the error is a *GraphQLResponseError
	var gqlErr *GraphQLResponseError
	require.ErrorAs(t, err, &gqlErr)

	// AND it still matches ErrNotFound and the 404 status code
	require.ErrorIs(t, err, ErrNotFound)
	assert.True(t, HasStatusCode(err, http.StatusNotFound))
	assert.Equal(t, http.StatusNotFound, StatusCode(err))

	// AND it names the GraphQL URL the request went to
	assert.ErrorContains(t, err, "POST "+client.BaseURL().Scheme+"://"+
		client.BaseURL().Host+"/api/graphql: 404")
}

func TestGraphQL_Do_ErrorWithMessagesKeepsStatusCode(t *testing.T) {
	t.Parallel()

	// GIVEN a GraphQL endpoint that answers with a 400 and GraphQL errors
	mux, client := setup(t)
	mux.HandleFunc("/api/graphql", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, `{"errors": [{"message": "bad request"}]}`)
	})

	// WHEN a query is sent
	var response struct{}
	_, err := client.GraphQL.Do(GraphQLQuery{Query: `query { currentUser { id } }`}, &response)

	// THEN the GraphQL messages are kept
	var gqlErr *GraphQLResponseError
	require.ErrorAs(t, err, &gqlErr)
	assert.Equal(t, "bad request", gqlErr.Errors.Errors[0].Message)

	// AND the underlying *ErrorResponse is reachable through the chain
	var errResp *ErrorResponse
	require.ErrorAs(t, err, &errResp)
	assert.Equal(t, http.StatusBadRequest, errResp.StatusCode)
	assert.True(t, HasStatusCode(err, http.StatusBadRequest))
	assert.NotErrorIs(t, err, ErrNotFound)
}

// graphQLUploadOpaqueInput marshals itself, so the position of an upload
// held inside it cannot be derived from its Go type.
type graphQLUploadOpaqueInput struct {
	Avatar *GraphQLUpload
}

func (graphQLUploadOpaqueInput) MarshalJSON() ([]byte, error) {
	return []byte(`"opaque"`), nil
}

func TestGraphQL_Do_FileUpload_UploadInUndeterminablePosition(t *testing.T) {
	t.Parallel()

	// GIVEN a query holding an upload inside a type that marshals itself
	mux, client := setup(t)
	mux.HandleFunc("/api/graphql", func(http.ResponseWriter, *http.Request) {
		assert.Fail(t, "the query must not reach the server")
	})

	upload := newTestUpload(t, "avatar.png", "avatar-bytes", "image/png")

	// WHEN the query is sent
	_, err := client.GraphQL.Do(GraphQLQuery{
		Query:     uploadTestMutation,
		Variables: map[string]any{"input": graphQLUploadOpaqueInput{Avatar: upload}},
	}, nil)

	// THEN it is refused, rather than silently sent without the file
	require.Error(t, err)
	assert.ErrorContains(t, err, "which marshals itself to JSON")
}
