package gitlab

import (
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type testUser struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type testProject struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

func TestDoRequestSuccess(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN
	path := "/api/v4/users/1"
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		mustWriteHTTPResponse(t, w, "testdata/get_user.json")
	})

	// WHEN
	user, resp, err := do[*testUser](
		client,
		withPath("users/1"),
	)

	// THEN
	assert.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)
	assert.Equal(t, int64(1), user.ID)
	assert.Equal(t, "John Smith", user.Name)
}

func TestDoRequestPOSTWithBody(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN
	path := "/api/v4/projects"
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)

		var reqBody testProject
		err := json.NewDecoder(r.Body).Decode(&reqBody)
		assert.NoError(t, err)
		assert.Equal(t, "New Project", reqBody.Name)

		w.WriteHeader(http.StatusCreated)
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"id": 1, "name": "New Project", "description": "Test project"}`))
	})

	requestBody := &testProject{
		Name:        "New Project",
		Description: "Test project",
	}

	// WHEN
	project, resp, err := do[*testProject](
		client,
		withMethod(http.MethodPost),
		withPath("projects"),
		withAPIOpts(requestBody),
	)

	// THEN
	assert.NoError(t, err)
	assert.Equal(t, 201, resp.StatusCode)
	assert.Equal(t, "New Project", project.Name)
}

func TestDoRequestErrorResponse(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN
	path := "/api/v4/users/999"
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"message": "Not found"}`))
	})

	// WHEN
	user, resp, err := do[*testUser](
		client,
		withPath("users/99"),
	)

	// THEN
	assert.Error(t, err)
	assert.Equal(t, 404, resp.StatusCode)
	assert.Nil(t, user)
}

func TestDoRequestSliceSuccess(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN
	path := "/api/v4/users"
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		mustWriteHTTPResponse(t, w, "testdata/list_users.json")
	})

	// WHEN
	users, resp, err := do[[]testUser](
		client,
		withPath("users"),
	)

	// THEN
	assert.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)
	assert.Len(t, users, 3)

	expectedUsers := []testUser{
		{ID: 1, Name: "Example User 1"},
		{ID: 2, Name: "Example User 2"},
		{ID: 3, Name: "Example User 3"},
	}
	for i, user := range users {
		assert.Equal(t, expectedUsers[i].ID, user.ID)
		assert.Equal(t, expectedUsers[i].Name, user.Name)
	}
}

func TestDoRequestSliceEmptySlice(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN
	path := "/api/v4/users"
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte("[]"))
	})

	// WHEN
	users, resp, err := do[[]testUser](
		client,
		withPath("users"),
	)

	// THEN
	assert.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)
	assert.Empty(t, users)
}

func TestDoRequestSliceErrorResponse(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN
	path := "/api/v4/users"
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"message": "Internal server error"}`))
	})

	// WHEN
	users, resp, err := do[[]testUser](
		client,
		withPath("users"),
	)

	// THEN
	assert.Error(t, err)
	assert.Equal(t, 500, resp.StatusCode)
	assert.Nil(t, users)
}

func TestDoRequestVoidSuccessDELETE(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN
	path := "/api/v4/users/1"
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodDelete)
		w.WriteHeader(http.StatusNoContent)
	})

	// WHEN
	_, resp, err := do[none](
		client,
		withMethod(http.MethodDelete),
		withPath("users/1"),
	)

	// THEN
	assert.NoError(t, err)
	assert.Equal(t, 204, resp.StatusCode)
}

func TestDoRequestVoidSuccessPUT(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN
	path := "/api/v4/merge_requests/1/approve"
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)

		var reqBody map[string]any
		err := json.NewDecoder(r.Body).Decode(&reqBody)
		assert.NoError(t, err)
		assert.Equal(t, "approve", reqBody["action"])

		w.WriteHeader(http.StatusOK)
	})

	requestBody := map[string]string{"action": "approve"}

	// WHEN
	_, resp, err := do[none](
		client,
		withMethod(http.MethodPut),
		withPath("merge_requests/1/approve"),
		withAPIOpts(requestBody),
	)

	// THEN
	assert.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)
}

func TestDoRequestVoidErrorResponse(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN
	path := "/api/v4/users/1"
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodDelete)
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte(`{"message": "Forbidden"}`))
	})

	// WHEN
	_, resp, err := do[none](
		client,
		withMethod(http.MethodDelete),
		withPath("users/1"),
	)

	// THEN
	assert.Error(t, err)
	assert.Equal(t, 403, resp.StatusCode)
}

func TestRequestHandlerWithOptions(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN
	path := "/api/v4/users"
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		// Check that query parameters from options are included
		assert.Equal(t, "2", r.URL.Query().Get("page"))
		assert.Equal(t, "test-value", r.Header.Get("X-Test-Header"))

		mustWriteHTTPResponse(t, w, "testdata/list_users_public_email.json")
	})

	options := []RequestOptionFunc{
		WithOffsetPaginationParameters(2),
		WithHeader("X-Test-Header", "test-value"),
	}

	// WHEN
	users, resp, err := do[[]testUser](
		client,
		withPath("users"),
		withRequestOpts(options...),
	)

	// THEN
	assert.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)
	assert.Len(t, users, 1)
}

func TestDoRequestProjectID(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN
	mux.HandleFunc("/api/v4/projects/group%2Fproject", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	// WHEN
	_, resp, err := do[none](
		client,
		withPath("projects/%s", ProjectID{"group/project"}),
	)

	// THEN
	assert.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)
}

func TestDoRequestGroupID(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN
	mux.HandleFunc("/api/v4/groups/sub%2Fgroup", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	// WHEN
	_, resp, err := do[none](
		client,
		withPath("groups/%s", GroupID{"sub/group"}),
	)

	// THEN
	assert.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)
}

func TestDoRequestRunnerID(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN
	mux.HandleFunc("/api/v4/runners/some%2Frunner", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	// WHEN
	_, resp, err := do[none](
		client,
		withPath("runners/%s", RunnerID{"some/runner"}),
	)

	// THEN
	assert.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)
}

func TestDoRequestUserID(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		uid          any
		expectedPath string
	}{
		{
			name:         "numeric user ID",
			uid:          123,
			expectedPath: "/api/v4/users/123/status",
		},
		{
			name:         "username string",
			uid:          "johndoe",
			expectedPath: "/api/v4/users/johndoe/status",
		},
		{
			name:         "username with @ prefix is trimmed",
			uid:          "@johndoe",
			expectedPath: "/api/v4/users/johndoe/status",
		},
		{
			name:         "username with slash is escaped",
			uid:          "test/user",
			expectedPath: "/api/v4/users/test%2Fuser/status",
		},
		{
			name:         "username with @ prefix and slash",
			uid:          "@test/user",
			expectedPath: "/api/v4/users/test%2Fuser/status",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			mux, client := setup(t)

			// GIVEN
			mux.HandleFunc(tt.expectedPath, func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
			})

			// WHEN
			_, resp, err := do[none](
				client,
				withPath("users/%s/status", UserID{tt.uid}),
			)

			// THEN
			assert.NoError(t, err)
			assert.Equal(t, 200, resp.StatusCode)
		})
	}
}

func TestDoRequestUserIDInvalidType(t *testing.T) {
	t.Parallel()
	_, client := setup(t)

	// WHEN
	_, _, err := do[none](
		client,
		withPath("users/%s/status", UserID{struct{ ID int }{ID: 1}}),
	)

	// THEN
	assert.ErrorIs(t, err, ErrInvalidIDType)
}

func TestDoRequestFileName(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN
	mux.HandleFunc("/api/v4/packages/dir/sub%20dir/file%2Etxt", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	// WHEN
	_, resp, err := do[none](
		client,
		withPath("packages/%s", FileName{"dir/sub dir/file.txt"}),
	)

	// THEN
	assert.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)
}

func TestDoRequestFileNameInvalid(t *testing.T) {
	t.Parallel()
	_, client := setup(t)

	// WHEN
	_, _, err := do[none](
		client,
		withPath("packages/%s", FileName{"dir/../file.txt"}),
	)

	// THEN
	assert.ErrorIs(t, err, ErrInvalidFileName)
}

func TestDoRequestNoEscape(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		value   string
		wantURI string
		wantErr error
	}{
		{name: "slashes are kept", value: "dir/sub/file.txt", wantURI: "/api/v4/projects/group%2Fproject/files/dir/sub/file.txt"},
		{name: "dots inside a segment are kept", value: "notes..txt/v1./.x", wantURI: "/api/v4/projects/group%2Fproject/files/notes..txt/v1./.x"},
		{name: "percent-encoding is kept", value: "dir/my%20file.txt", wantURI: "/api/v4/projects/group%2Fproject/files/dir/my%20file.txt"},
		{name: "space keeps the project path encoded", value: "dir/my file.txt", wantURI: "/api/v4/projects/group%2Fproject/files/dir/my%20file.txt"},
		{name: "quote and non-ASCII bytes are encoded", value: "\"café\".txt", wantURI: "/api/v4/projects/group%2Fproject/files/%22caf%C3%A9%22.txt"},
		{name: "query and fragment characters are encoded", value: "a?b#c", wantURI: "/api/v4/projects/group%2Fproject/files/a%3Fb%23c"},
		{name: "sub-delimiters are kept", value: "a!$&'()*+,;=:@[]b", wantURI: "/api/v4/projects/group%2Fproject/files/a!$&'()*+,;=:@[]b"},
		{name: "double-dot segments", value: "a/../../users", wantErr: ErrInvalidPathSegment},
		{name: "dot segment", value: "a/./b", wantErr: ErrInvalidPathSegment},
		{name: "whole double-dot", value: "..", wantErr: ErrInvalidPathSegment},
		{name: "encoded double-dot segments", value: "a/%2e%2e/%2e%2e/x y", wantErr: ErrInvalidPathSegment},
		{name: "upper case encoded double-dot", value: "%2E%2E/x", wantErr: ErrInvalidPathSegment},
		{name: "encoded slash around double-dot", value: "a%2F..%2Fb", wantErr: ErrInvalidPathSegment},
		{name: "encoded dot segment", value: "a/%2e/b", wantErr: ErrInvalidPathSegment},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// GIVEN a server that records the URI of every request
			client, requestURIs := setupURIRecorder(t, "")

			// WHEN the value is a path argument
			_, _, err := do[none](client, withPath("projects/%s/files/%s", ProjectID{"group/project"}, NoEscape{tt.value}))

			// THEN it is sent as wanted, or rejected without a request
			require.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, tt.wantURI, requestURIs())
		})
	}
}

func TestEscapeInvalidPathBytes_MatchesNetURL(t *testing.T) {
	t.Parallel()

	for c := range 256 {
		if c == '%' {
			continue
		}
		s := "a" + string([]byte{byte(c)}) + "b"
		escaped := escapeInvalidPathBytes(s)

		// GIVEN the escaped value as the encoded path of a request
		decoded, err := url.PathUnescape(escaped)
		require.NoError(t, err)
		require.Equal(t, s, decoded, "byte %#x", c)
		u := url.URL{Path: decoded, RawPath: escaped}

		// THEN net/url sends it as it is
		assert.Equal(t, escaped, u.EscapedPath(), "byte %#x", c)

		// AND only a byte net/url would encode again was escaped
		raw := url.URL{Path: s, RawPath: s}
		assert.Equal(t, escaped == s, raw.EscapedPath() == s, "byte %#x", c)
	}
}

func TestDoRequestNoEscapeInvalidEscape(t *testing.T) {
	t.Parallel()
	_, client := setup(t)

	// WHEN
	_, _, err := do[none](client, withPath("files/%s", NoEscape{"100%"}))

	// THEN
	var escapeErr url.EscapeError
	assert.ErrorAs(t, err, &escapeErr)
}

// setupURIRecorder returns a client for a new test server that answers every
// request with body, and a function that returns the URIs of the requests the
// server received, one per line.
func setupURIRecorder(t *testing.T, body string) (*Client, func() string) {
	t.Helper()
	mux, client := setup(t)

	var mu sync.Mutex
	var uris []string
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		uris = append(uris, r.RequestURI)
		w.Write([]byte(body))
	})

	return client, func() string {
		mu.Lock()
		defer mu.Unlock()
		return strings.Join(uris, "\n")
	}
}

func TestDoRequestUploadSuccess(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN
	path := "/api/v4/projects/1/uploads"
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		assert.Contains(t, r.Header.Get("Content-Type"), "multipart/form-data;")
		assert.NotEqual(t, int64(-1), r.ContentLength)
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(`{"id": 1, "name": "test.txt"}`))
	})

	content := strings.NewReader("file content")

	// WHEN
	type uploadResult struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
	}
	result, resp, err := do[*uploadResult](
		client,
		withMethod(http.MethodPost),
		withPath("projects/1/uploads"),
		withUpload(content, "test.txt", UploadFile),
	)

	// THEN
	assert.NoError(t, err)
	assert.Equal(t, 201, resp.StatusCode)
	assert.Equal(t, int64(1), result.ID)
	assert.Equal(t, "test.txt", result.Name)
}

func TestDoRequestUploadWithAPIOpts(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN
	path := "/api/v4/projects/1/wikis/attachments"
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		assert.Contains(t, r.Header.Get("Content-Type"), "multipart/form-data;")

		err := r.ParseMultipartForm(32 << 20)
		assert.NoError(t, err)
		assert.Equal(t, "main", r.FormValue("branch"))

		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(`{"file_name": "test.png"}`))
	})

	content := strings.NewReader("image data")
	opts := struct {
		Branch string `url:"branch" json:"branch"`
	}{Branch: "main"}

	// WHEN
	type uploadResult struct {
		FileName string `json:"file_name"`
	}
	result, resp, err := do[*uploadResult](
		client,
		withMethod(http.MethodPost),
		withPath("projects/1/wikis/attachments"),
		withUpload(content, "test.png", UploadFile),
		withAPIOpts(opts),
	)

	// THEN
	assert.NoError(t, err)
	assert.Equal(t, 201, resp.StatusCode)
	assert.Equal(t, "test.png", result.FileName)
}

func TestDoRequestUploadAvatar(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN
	path := "/api/v4/projects/1"
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		assert.Contains(t, r.Header.Get("Content-Type"), "multipart/form-data;")

		err := r.ParseMultipartForm(32 << 20)
		assert.NoError(t, err)

		_, header, err := r.FormFile("avatar")
		assert.NoError(t, err)
		assert.Equal(t, "avatar.png", header.Filename)

		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id": 1}`))
	})

	content := strings.NewReader("avatar data")

	// WHEN
	result, resp, err := do[*testProject](
		client,
		withMethod(http.MethodPut),
		withPath("projects/1"),
		withUpload(content, "avatar.png", UploadAvatar),
	)

	// THEN
	assert.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)
	assert.Equal(t, int64(1), result.ID)
}

func TestDoRequestUploadWithMultiValueOption(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a server that records the multipart form fields of an avatar upload
	var form *multipart.Form
	mux.HandleFunc("/api/v4/projects/1", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		assert.NoError(t, r.ParseMultipartForm(32<<20))
		form = r.MultipartForm
		w.Write([]byte(`{"id": 1}`))
	})

	opts := struct {
		Name   string   `url:"name"`
		Topics []string `url:"topics,omitempty"`
	}{Name: "n", Topics: []string{"terraformed", "two"}}

	// WHEN the options have a slice field with two values
	_, _, err := do[*testProject](
		client,
		withMethod(http.MethodPut),
		withPath("projects/1"),
		withUpload(strings.NewReader("avatar data"), "avatar.png", UploadAvatar),
		withAPIOpts(opts),
	)

	// THEN every value is sent as an array field, and the scalar field is unchanged
	require.NoError(t, err)
	assert.Equal(t, []string{"terraformed", "two"}, form.Value["topics[]"])
	assert.NotContains(t, form.Value, "topics")
	assert.Equal(t, []string{"n"}, form.Value["name"])
}

func TestDoRequestUploadWithSingleValueSliceOption(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a server that records the multipart form fields of an avatar upload
	var form *multipart.Form
	mux.HandleFunc("/api/v4/projects/1", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		assert.NoError(t, r.ParseMultipartForm(32<<20))
		form = r.MultipartForm
		w.Write([]byte(`{"id": 1}`))
	})

	opts := struct {
		Topics []string `url:"topics,omitempty"`
	}{Topics: []string{"terraformed"}}

	// WHEN the slice field has a single value
	_, _, err := do[*testProject](
		client,
		withMethod(http.MethodPut),
		withPath("projects/1"),
		withUpload(strings.NewReader("avatar data"), "avatar.png", UploadAvatar),
		withAPIOpts(opts),
	)

	// THEN it is sent under its own name, as before
	require.NoError(t, err)
	assert.Equal(t, []string{"terraformed"}, form.Value["topics"])
	assert.NotContains(t, form.Value, "topics[]")
}

func TestDoRequestUploadWithBracketedMultiValueOption(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a server that records the multipart form fields of an avatar upload
	var form *multipart.Form
	mux.HandleFunc("/api/v4/groups/1", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		assert.NoError(t, r.ParseMultipartForm(32<<20))
		form = r.MultipartForm
		w.Write([]byte(`{"id": 1}`))
	})

	opts := struct {
		AccessLevels []int `url:"allowed_to_push[][access_level],omitempty"`
	}{AccessLevels: []int{30, 40}}

	// WHEN a field name already marks an array with "[]"
	_, _, err := do[*testProject](
		client,
		withMethod(http.MethodPut),
		withPath("groups/1"),
		withUpload(strings.NewReader("avatar data"), "avatar.png", UploadAvatar),
		withAPIOpts(opts),
	)

	// THEN every value is sent under the same name, without a second "[]"
	require.NoError(t, err)
	assert.Equal(t, []string{"30", "40"}, form.Value["allowed_to_push[][access_level]"])
	assert.NotContains(t, form.Value, "allowed_to_push[][access_level][]")
}

func TestDoRequestUploadErrorResponse(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN
	path := "/api/v4/projects/1/uploads"
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusRequestEntityTooLarge)
		w.Write([]byte(`{"message": "File too large"}`))
	})

	content := strings.NewReader("file content")

	// WHEN
	type uploadResult struct {
		ID int64 `json:"id"`
	}
	result, resp, err := do[*uploadResult](
		client,
		withMethod(http.MethodPost),
		withPath("projects/1/uploads"),
		withUpload(content, "large.txt", UploadFile),
	)

	// THEN
	assert.Error(t, err)
	assert.Equal(t, 413, resp.StatusCode)
	assert.Nil(t, result)
}

func TestDoRequestUploadWithProjectID(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN
	mux.HandleFunc("/api/v4/projects/group%2Fproject/uploads", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		assert.Contains(t, r.Header.Get("Content-Type"), "multipart/form-data;")
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(`{"id": 1}`))
	})

	content := strings.NewReader("file content")

	// WHEN
	type uploadResult struct {
		ID int64 `json:"id"`
	}
	result, resp, err := do[*uploadResult](
		client,
		withMethod(http.MethodPost),
		withPath("projects/%s/uploads", ProjectID{"group/project"}),
		withUpload(content, "test.txt", UploadFile),
	)

	// THEN
	assert.NoError(t, err)
	assert.Equal(t, 201, resp.StatusCode)
	assert.Equal(t, int64(1), result.ID)
}
