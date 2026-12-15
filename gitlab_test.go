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
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"reflect"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"golang.org/x/oauth2"

	retryablehttp "github.com/hashicorp/go-retryablehttp"
	"github.com/stretchr/testify/assert"
)

var timeLayout = "2006-01-02T15:04:05Z07:00"

// Interface implementation checks.
var (
	_ AuthSource = Unauthenticated{}
	_ AuthSource = OAuthTokenSource{}
	_ AuthSource = JobTokenAuthSource{}
	_ AuthSource = AccessTokenAuthSource{}
	_ AuthSource = (*PasswordCredentialsAuthSource)(nil)
)

// setup sets up a test HTTP server along with a gitlab.Client that is
// configured to talk to that test server.  Tests should register handlers on
// mux which provide mock responses for the API method being tested.
func setup(t *testing.T, options ...ClientOptionFunc) (*http.ServeMux, *Client) {
	// Setup on subpath, but pass in an empty subpath.
	return setupOnSubpath(t, "", options...)
}

// setupOnSubpath sets up a test HTTP server along with a gitlab.Client that is
// configured to talk to that test server, but it sets up the client to use a baseURL
// configured on a subpath instead of the root of the domain.
func setupOnSubpath(t *testing.T, path string, options ...ClientOptionFunc) (*http.ServeMux, *Client) {
	// mux is the HTTP request multiplexer used with the test server.
	mux := http.NewServeMux()

	// server is a test HTTP server used to provide mock API responses.
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	// client is the GitLab client being tested.
	client, err := NewClient("", append([]ClientOptionFunc{
		WithBaseURL(server.URL + path),
		// Disable backoff to speed up tests that expect errors.
		WithCustomBackoff(func(_, _ time.Duration, _ int, _ *http.Response) time.Duration {
			return 0
		}),
	}, options...)...)
	require.NoError(t, err)

	return mux, client
}

func testURL(t *testing.T, r *http.Request, want string) {
	assert.Equal(t, want, r.RequestURI)
}

func testMethod(t *testing.T, r *http.Request, want string) {
	assert.Equal(t, want, r.Method)
}

// Tests that a given form attribute has a value in a form request. Useful
// for testing file upload API requests.
func testFormBody(t *testing.T, r *http.Request, key string, want string) {
	assert.Equal(t, want, r.FormValue(key))
}

// testBodyJSON tests that the JSON request body is what we expect. The want
// argument is typically either a struct, a map[string]string, or a
// map[string]any, though other types are handled as well.
//
// Fatals if decoding the request body fails.
//
// When the request body is not equal to "want", the error is reported but the
// test is allowed to continue. You can use the return value to end the test on
// error: returns true if the decoded body is identical to want, false
// otherwise.
func testBodyJSON[T any](t *testing.T, r *http.Request, want T) bool {
	var got T
	err := json.NewDecoder(r.Body).Decode(&got)
	require.NoError(t, err)
	return assert.Equal(t, want, got)
}

// testParam checks whether the given request contains the expected parameter and whether the parameter has the expected value.
func testParam(t *testing.T, r *http.Request, key, value string) {
	require.True(t, r.URL.Query().Has(key), "Request does not contain the %q parameter", key)
	assert.Len(t, r.URL.Query()[key], 1, "Request contains multiple %q parameters when only one is expected", key)
	require.Equal(t, value, r.URL.Query().Get(key))
}

func mustWriteHTTPResponse(t *testing.T, w io.Writer, fixturePath string) {
	f, err := os.Open(fixturePath)
	require.NoError(t, err)
	defer f.Close()

	_, err = io.Copy(w, f)
	require.NoError(t, err)
}

// mustWriteJSONResponse writes a JSON response to w.
// Fatals if encoding the response fails.
// This helper is useful when implementing handlers in unit tests.
func mustWriteJSONResponse(t *testing.T, w io.Writer, response any) {
	err := json.NewEncoder(w).Encode(response)
	require.NoError(t, err)
}

// mustWriteErrorResponse writes an error response to w in a format that CheckResponse can parse.
// Fatals if encoding the response fails.
// This is useful when testing error conditions.
func mustWriteErrorResponse(t *testing.T, w io.Writer, err error) {
	mustWriteJSONResponse(t, w, map[string]any{
		"error": err.Error(),
	})
}

var errRequestOptionFunc = errors.New("RequestOptionFunc returns an error")

func errorOption(*retryablehttp.Request) error {
	return errRequestOptionFunc
}

func TestNewClient(t *testing.T) {
	t.Parallel()

	t.Run("Default Configuration", func(t *testing.T) {
		t.Parallel()
		c, err := NewClient("")
		require.NoError(t, err)
		require.NotNil(t, c, "Client is nil")

		expectedBaseURL := defaultBaseURL + apiVersionPath
		assert.Equal(t, expectedBaseURL, c.BaseURL().String())
		assert.Equal(t, userAgent, c.UserAgent)
	})

	t.Run("Custom UserAgent", func(t *testing.T) {
		t.Parallel()
		c, err := NewClient("", WithUserAgent("any-custom-user-agent"))
		require.NoError(t, err)
		require.NotNil(t, c, "Client is nil")

		expectedBaseURL := defaultBaseURL + apiVersionPath
		assert.Equal(t, expectedBaseURL, c.BaseURL().String())
		assert.Equal(t, "any-custom-user-agent", c.UserAgent)
	})

	t.Run("Custom Base URL", func(t *testing.T) {
		t.Parallel()
		customURL := "https://custom.gitlab.com/api/v4"
		c, err := NewClient("", WithBaseURL(customURL))
		require.NoError(t, err)
		require.NotNil(t, c, "Client is nil")

		// The client will append a trailing slash to the base URL
		expectedURL := customURL + "/"
		require.Equal(t, expectedURL, c.BaseURL().String(), "BaseURL mismatch")
	})

	t.Run("Invalid Base URL", func(t *testing.T) {
		t.Parallel()
		_, err := NewClient("", WithBaseURL(":invalid:"))
		require.Error(t, err)
	})
}

func TestSendingUserAgent_Default(t *testing.T) {
	t.Parallel()

	c, err := NewClient("")
	require.NoError(t, err)

	req, err := c.NewRequest(http.MethodGet, "test", nil, nil)
	require.NoError(t, err)

	assert.Equal(t, userAgent, req.Header.Get("User-Agent"))
}

func TestSendingUserAgent_Custom(t *testing.T) {
	t.Parallel()

	c, err := NewClient("", WithUserAgent("any-custom-user-agent"))
	require.NoError(t, err)

	req, err := c.NewRequest(http.MethodGet, "test", nil, nil)
	require.NoError(t, err)

	assert.Equal(t, "any-custom-user-agent", req.Header.Get("User-Agent"))
}

func TestCheckResponse(t *testing.T) {
	t.Parallel()
	c, err := NewClient("")
	require.NoError(t, err)

	req, err := c.NewRequest(http.MethodGet, "test", nil, nil)
	require.NoError(t, err)

	resp := &http.Response{
		Request:    req.Request,
		StatusCode: http.StatusBadRequest,
		Body: io.NopCloser(strings.NewReader(`
		{
			"message": {
				"prop1": [
					"message 1",
					"message 2"
				],
				"prop2":[
					"message 3"
				],
				"embed1": {
					"prop3": [
						"msg 1",
						"msg2"
					]
				},
				"embed2": {
					"prop4": [
						"some msg"
					]
				}
			},
			"error": "message 1"
		}`)),
	}

	errResp := CheckResponse(resp)

	want := "GET https://gitlab.com/api/v4/test: 400 {error: message 1}, {message: {embed1: {prop3: [msg 1, msg2]}}, {embed2: {prop4: [some msg]}}, {prop1: [message 1, message 2]}, {prop2: [message 3]}}"
	assert.EqualError(t, errResp, want)
}

func TestCheckResponseOnUnknownErrorFormat(t *testing.T) {
	t.Parallel()
	c, err := NewClient("")
	require.NoError(t, err)

	req, err := c.NewRequest(http.MethodGet, "test", nil, nil)
	require.NoError(t, err)

	resp := &http.Response{
		Request:    req.Request,
		StatusCode: http.StatusBadRequest,
		Body:       io.NopCloser(strings.NewReader("some error message but not JSON")),
	}

	errResp := CheckResponse(resp)

	want := "GET https://gitlab.com/api/v4/test: 400 failed to parse unknown error format: some error message but not JSON"
	assert.EqualError(t, errResp, want)
}

func TestCheckResponseOnHeadRequestError(t *testing.T) {
	t.Parallel()

	// GIVEN a HEAD request that the server answers with a 404 and no body
	c, err := NewClient("")
	require.NoError(t, err)

	req, err := c.NewRequest(http.MethodHead, "test", nil, nil)
	require.NoError(t, err)

	resp := &http.Response{
		Request:    req.Request,
		StatusCode: http.StatusNotFound,
		Body:       nil,
	}

	// WHEN the response is checked
	errResp := CheckResponse(resp)

	// THEN the shared ErrNotFound is returned, so == comparisons still match
	assert.Same(t, ErrNotFound, errResp)
	assert.True(t, HasStatusCode(errResp, http.StatusNotFound))
	assert.EqualError(t, errResp, "404 Not Found")
}

func TestCheckResponseOnNotFoundReturnsErrNotFound(t *testing.T) {
	t.Parallel()

	// GIVEN a GET request that the server answers with a 404 and a JSON body
	c, err := NewClient("")
	require.NoError(t, err)

	req, err := c.NewRequest(http.MethodGet, "projects/mygroup%2Fmyproject", nil, nil)
	require.NoError(t, err)

	resp := &http.Response{
		Request:    req.Request,
		StatusCode: http.StatusNotFound,
		Body:       io.NopCloser(strings.NewReader(`{"message":"404 Project Not Found"}`)),
	}

	// WHEN the response is checked
	err = CheckResponse(resp)

	// THEN the shared ErrNotFound is returned, so == comparisons still match
	assert.Same(t, ErrNotFound, err)
	assert.EqualError(t, err, "404 Not Found")
}

func TestCheckResponseOnHeadRequestErrorWithDetailedNotFound(t *testing.T) {
	t.Parallel()

	// GIVEN a HEAD request that the server answers with a 404 and no body
	c, err := NewClient("")
	require.NoError(t, err)

	req, err := c.NewRequest(http.MethodHead, "test", nil, nil)
	require.NoError(t, err)

	resp := &http.Response{
		Request:    req.Request,
		StatusCode: http.StatusNotFound,
		Body:       nil,
	}

	// WHEN the response is checked with detailed 404 errors
	errResp := checkResponse(resp, true)

	// THEN the error names the request and still matches ErrNotFound
	assert.NotSame(t, ErrNotFound, errResp)
	require.ErrorIs(t, errResp, ErrNotFound)
	assert.True(t, HasStatusCode(errResp, http.StatusNotFound))
	assert.EqualError(t, errResp, "HEAD https://gitlab.com/api/v4/test: 404")
}

func TestCheckResponseOnNotFoundWithDetailedNotFoundKeepsRequest(t *testing.T) {
	t.Parallel()

	// GIVEN a GET request that the server answers with a 404 and a JSON body
	c, err := NewClient("")
	require.NoError(t, err)

	req, err := c.NewRequest(http.MethodGet, "projects/mygroup%2Fmyproject", nil, nil)
	require.NoError(t, err)

	body := `{"message":"404 Project Not Found"}`
	resp := &http.Response{
		Request:    req.Request,
		StatusCode: http.StatusNotFound,
		Body:       io.NopCloser(strings.NewReader(body)),
	}

	// WHEN the response is checked with detailed 404 errors
	err = checkResponse(resp, true)

	// THEN the error includes the method, URL, status and message
	want := "GET https://gitlab.com/api/v4/projects/mygroup%2Fmyproject: " +
		"404 {message: 404 Project Not Found}"
	assert.EqualError(t, err, want)

	// AND it still matches ErrNotFound and the 404 status code
	require.ErrorIs(t, err, ErrNotFound)
	assert.True(t, HasStatusCode(err, http.StatusNotFound))

	// AND it is a per-request value that carries the response and body
	assert.NotSame(t, ErrNotFound, err)
	errResp, ok := errors.AsType[*ErrorResponse](err)
	require.True(t, ok)
	assert.Same(t, resp, errResp.Response)
	assert.JSONEq(t, body, string(errResp.Body))
	assert.Equal(t, "{message: 404 Project Not Found}", errResp.Message)

	// AND the shared ErrNotFound value is left untouched
	assert.Nil(t, ErrNotFound.Response)
	assert.EqualError(t, ErrNotFound, "404 Not Found")
}

func TestClientDo_notFoundReturnsErrNotFound(t *testing.T) {
	t.Parallel()

	// GIVEN a default client and an endpoint that returns a 404
	mux, client := setup(t)
	mux.HandleFunc("/api/v4/projects/mygroup%2Fmyproject", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprint(w, `{"message":"404 Project Not Found"}`)
	})

	// WHEN the project is requested
	_, resp, err := client.Projects.GetProject("mygroup/myproject", nil)

	// THEN the shared ErrNotFound is returned, so == comparisons still match
	assert.Same(t, ErrNotFound, err)
	require.NotNil(t, resp)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
}

func TestClientDo_notFoundWithDetailedNotFoundKeepsRequestURL(t *testing.T) {
	t.Parallel()

	// GIVEN a client built with WithDetailedNotFoundErrors and an endpoint
	// that returns a 404 for a missing project
	mux, client := setup(t, WithDetailedNotFoundErrors())
	mux.HandleFunc("/api/v4/projects/mygroup%2Fmyproject", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprint(w, `{"message":"404 Project Not Found"}`)
	})

	// WHEN the project is requested
	_, resp, err := client.Projects.GetProject("mygroup/myproject", nil)

	// THEN the error names the URL the request went to
	require.ErrorIs(t, err, ErrNotFound)
	assert.NotSame(t, ErrNotFound, err)
	require.NotNil(t, resp)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	assert.ErrorContains(t, err, "GET "+client.BaseURL().String()+"projects/mygroup%2Fmyproject: 404")
	assert.ErrorContains(t, err, "404 Project Not Found")
}

func TestClientDo_methodChangingRedirectFollowedByDefault(t *testing.T) {
	t.Parallel()

	// GIVEN a default client and a proxy that redirects a create with a 301
	mux, client := setup(t)
	mux.HandleFunc("/api/v4/projects/1/merge_requests", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/moved"+r.URL.Path, http.StatusMovedPermanently)
	})
	mux.HandleFunc("/moved/api/v4/projects/1/merge_requests", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `[]`)
	})

	// WHEN a merge request is created
	_, _, err := client.MergeRequests.CreateMergeRequest(1, &CreateMergeRequestOptions{Title: new("t")})

	// THEN the redirect is followed with a GET, whose list fails to decode
	assert.ErrorContains(t, err, "cannot unmarshal array")
}

func TestClientDo_methodChangingRedirectRefusedForCreate(t *testing.T) {
	t.Parallel()

	// GIVEN a client that refuses method-changing redirects, and a proxy that
	// redirects a create with a 301
	mux, client := setup(t, WithMethodChangingRedirectsRefused())
	mux.HandleFunc("/api/v4/projects/1/merge_requests", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		http.Redirect(w, r, "/moved"+r.URL.Path, http.StatusMovedPermanently)
	})
	mux.HandleFunc("/moved/api/v4/projects/1/merge_requests", func(w http.ResponseWriter, r *http.Request) {
		assert.Failf(t, "unexpected request", "%s after the redirect", r.Method)
	})

	// WHEN a merge request is created
	_, _, err := client.MergeRequests.CreateMergeRequest(1, &CreateMergeRequestOptions{Title: new("t")})

	// THEN the redirect is refused with an error that names it
	require.ErrorIs(t, err, ErrMethodChangingRedirect)
	assert.ErrorContains(t, err, fmt.Sprintf(
		"the 301 redirect from %sprojects/1/merge_requests to %s/moved/api/v4/projects/1/merge_requests "+
			"would resend this POST request as a GET without its body",
		client.BaseURL(), strings.TrimSuffix(client.BaseURL().String(), "/api/v4/")))
}

func TestClientDo_methodChangingRedirectRefusedForUpdate(t *testing.T) {
	t.Parallel()

	// GIVEN a client that refuses method-changing redirects, and a proxy
	// that redirects an update with a 303 to where a GET returns the
	// unchanged resource
	mux, client := setup(t, WithMethodChangingRedirectsRefused())
	mux.HandleFunc("/api/v4/projects/1/merge_requests/1", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		http.Redirect(w, r, "/moved"+r.URL.Path, http.StatusSeeOther)
	})
	mux.HandleFunc("/moved/api/v4/projects/1/merge_requests/1", func(w http.ResponseWriter, r *http.Request) {
		assert.Failf(t, "unexpected request", "%s after the redirect", r.Method)
		fmt.Fprint(w, `{"iid":1,"title":"old"}`)
	})

	// WHEN the merge request is updated
	mr, _, err := client.MergeRequests.UpdateMergeRequest(1, 1, &UpdateMergeRequestOptions{Title: new("new")})

	// THEN the update fails instead of returning the unchanged resource
	require.ErrorIs(t, err, ErrMethodChangingRedirect)
	assert.ErrorContains(t, err, "the 303 redirect")
	assert.ErrorContains(t, err, "would resend this PUT request as a GET without its body")
	assert.Nil(t, mr)
}

func TestClientDo_methodChangingRedirectNotRetried(t *testing.T) {
	t.Parallel()

	// GIVEN a client that refuses method-changing redirects and retries
	// idempotent methods such as PUT, and a proxy that redirects an update
	var attempts atomic.Int32
	mux, client := setup(t, WithMethodChangingRedirectsRefused(), WithOnlyIdempotentRetries())
	mux.HandleFunc("/api/v4/projects/1/merge_requests/1", func(w http.ResponseWriter, r *http.Request) {
		attempts.Add(1)
		http.Redirect(w, r, "/moved"+r.URL.Path, http.StatusFound)
	})

	// WHEN the merge request is updated
	_, _, err := client.MergeRequests.UpdateMergeRequest(1, 1, &UpdateMergeRequestOptions{Title: new("new")})

	// THEN the refused redirect is returned without a retry
	require.ErrorIs(t, err, ErrMethodChangingRedirect)
	assert.Equal(t, int32(1), attempts.Load())
}

func TestClientDo_permanentRedirectOfPostFollowedWithMethodChangingRedirectsRefused(t *testing.T) {
	t.Parallel()

	// GIVEN a client that refuses method-changing redirects, and a 308
	// redirect of a POST, which keeps the method and body
	mux, client := setup(t, WithMethodChangingRedirectsRefused())
	mux.HandleFunc("/api/v4/test", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/moved"+r.URL.Path, http.StatusPermanentRedirect)
	})
	mux.HandleFunc("/moved/api/v4/test", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		_, _ = io.Copy(w, r.Body)
	})
	req, err := client.NewRequest(http.MethodPost, "test", map[string]string{"title": "t"}, nil)
	require.NoError(t, err)

	// WHEN the request is sent
	var got bytes.Buffer
	_, err = client.Do(req, &got)

	// THEN the redirect is followed with the POST and its body
	require.NoError(t, err)
	assert.JSONEq(t, `{"title":"t"}`, got.String())
}

func TestClientDo_redirectOfGetFollowedWithMethodChangingRedirectsRefused(t *testing.T) {
	t.Parallel()

	// GIVEN a client that refuses method-changing redirects, and a 301
	// redirect of a GET
	mux, client := setup(t, WithMethodChangingRedirectsRefused())
	mux.HandleFunc("/api/v4/projects/1", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/moved"+r.URL.Path, http.StatusMovedPermanently)
	})
	mux.HandleFunc("/moved/api/v4/projects/1", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `{"id":1}`)
	})

	// WHEN the project is requested
	project, _, err := client.Projects.GetProject(1, nil)

	// THEN the redirect is followed
	require.NoError(t, err)
	assert.Equal(t, int64(1), project.ID)
}

func TestClientDo_redirectLoopStoppedWithMethodChangingRedirectsRefused(t *testing.T) {
	t.Parallel()

	// GIVEN a client that refuses method-changing redirects, and an endpoint
	// that redirects to itself
	mux, client := setup(t, WithMethodChangingRedirectsRefused())
	mux.HandleFunc("/api/v4/test", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, r.URL.Path, http.StatusFound)
	})
	req, err := client.NewRequest(http.MethodGet, "test", nil, nil)
	require.NoError(t, err)

	// WHEN the request is sent
	_, err = client.Do(req, nil)

	// THEN the default limit of 10 redirects still applies
	assert.ErrorContains(t, err, "stopped after 10 redirects")
}

func TestClientDo_customCheckRedirectKeptWithMethodChangingRedirectsRefused(t *testing.T) {
	t.Parallel()

	// GIVEN a client that refuses method-changing redirects, built with an
	// HTTP client whose own policy refuses every redirect
	errCustom := errors.New("custom policy")
	httpClient := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
		return errCustom
	}}
	mux, client := setup(t, WithHTTPClient(httpClient), WithMethodChangingRedirectsRefused())
	mux.HandleFunc("/api/v4/test", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/moved"+r.URL.Path, http.StatusMovedPermanently)
	})
	getReq, err := client.NewRequest(http.MethodGet, "test", nil, nil)
	require.NoError(t, err)
	postReq, err := client.NewRequest(http.MethodPost, "test", nil, nil)
	require.NoError(t, err)

	// WHEN a GET and a POST are redirected
	_, getErr := client.Do(getReq, nil)
	_, postErr := client.Do(postReq, nil)

	// THEN the custom policy decides the GET, and the POST is refused first
	require.ErrorIs(t, getErr, errCustom)
	require.ErrorIs(t, postErr, ErrMethodChangingRedirect)
	assert.NotErrorIs(t, postErr, errCustom)
}

func TestNewClient_methodChangingRedirectsRefusedKeepsGivenHTTPClient(t *testing.T) {
	t.Parallel()

	// GIVEN an HTTP client without a redirect policy
	httpClient := &http.Client{}

	// WHEN a client that refuses method-changing redirects is built with it
	client, err := NewClient("", WithHTTPClient(httpClient), WithMethodChangingRedirectsRefused())

	// THEN the policy is set on a copy, and the given client is unchanged
	require.NoError(t, err)
	assert.NotNil(t, client.HTTPClient().CheckRedirect)
	assert.NotSame(t, httpClient, client.HTTPClient())
	assert.Nil(t, httpClient.CheckRedirect)
}

func TestRequestWithContext(t *testing.T) {
	t.Parallel()
	c, err := NewClient("")
	require.NoError(t, err)

	ctx, cancel := context.WithCancel(t.Context())
	req, err := c.NewRequest(http.MethodGet, "test", nil, []RequestOptionFunc{WithContext(ctx)})
	require.NoError(t, err)
	defer cancel()

	assert.Equal(t, ctx, req.Context())
}

func loadFixture(t *testing.T, filePath string) []byte {
	t.Helper()
	content, err := os.ReadFile(filePath)
	require.NoError(t, err)

	return content
}

func TestPathEscape(t *testing.T) {
	t.Parallel()
	want := "diaspora%2Fdiaspora"
	got := PathEscape("diaspora/diaspora")
	assert.Equal(t, want, got)
}

func TestPathEscapeFileName(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		fileName string
		want     string
		wantErr  bool
	}{
		"no directory structure":   {fileName: "bar-baz.txt", want: "bar-baz%2Etxt"},
		"directory structure":      {fileName: "dir/bar-baz.txt", want: "dir/bar-baz%2Etxt"},
		"segments needing escapes": {fileName: "my dir/sub#dir/bar baz.txt", want: "my%20dir/sub%23dir/bar%20baz%2Etxt"},
		"dot in a segment":         {fileName: "dir/.hidden.txt", want: "dir/%2Ehidden%2Etxt"},
		"leading separator":        {fileName: "/bar-baz.txt", wantErr: true},
		"trailing separator":       {fileName: "dir/", wantErr: true},
		"empty segment":            {fileName: "dir//bar-baz.txt", wantErr: true},
		"current directory":        {fileName: "dir/./bar-baz.txt", wantErr: true},
		"parent directory":         {fileName: "dir/../bar-baz.txt", wantErr: true},
		"only a parent directory":  {fileName: "..", wantErr: true},
		"empty":                    {fileName: "", wantErr: true},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			// GIVEN a file name that may describe a directory structure
			// WHEN escaping it for use in a path
			got, err := PathEscapeFileName(tc.fileName)

			// THEN traversal and empty segments are rejected, while for valid
			// file names the "/" separators are preserved and the segments are
			// escaped
			if tc.wantErr {
				require.ErrorIs(t, err, ErrInvalidFileName)
				assert.Empty(t, got)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestPaginationPopulatePageValuesEmpty(t *testing.T) {
	t.Parallel()
	wantPageHeaders := map[string]int64{
		xTotal:      0,
		xTotalPages: 0,
		xPerPage:    0,
		xPage:       0,
		xNextPage:   0,
		xPrevPage:   0,
	}
	wantLinkHeaders := map[string]string{
		linkPrev:  "",
		linkNext:  "",
		linkFirst: "",
		linkLast:  "",
	}

	r := newResponse(&http.Response{
		Header: http.Header{},
	})

	gotPageHeaders := map[string]int64{
		xTotal:      r.TotalItems,
		xTotalPages: r.TotalPages,
		xPerPage:    r.ItemsPerPage,
		xPage:       r.CurrentPage,
		xNextPage:   r.NextPage,
		xPrevPage:   r.PreviousPage,
	}
	assert.Equal(t, wantPageHeaders, gotPageHeaders)

	gotLinkHeaders := map[string]string{
		linkPrev:  r.PreviousLink,
		linkNext:  r.NextLink,
		linkFirst: r.FirstLink,
		linkLast:  r.LastLink,
	}
	assert.Equal(t, wantLinkHeaders, gotLinkHeaders)
}

func TestPaginationPopulatePageValuesOffset(t *testing.T) {
	t.Parallel()
	wantPageHeaders := map[string]int64{
		xTotal:      100,
		xTotalPages: 5,
		xPerPage:    20,
		xPage:       2,
		xNextPage:   3,
		xPrevPage:   1,
	}
	wantLinkHeaders := map[string]string{
		linkPrev:  "https://gitlab.example.com/api/v4/projects/8/issues/8/notes?page=1&per_page=3",
		linkNext:  "https://gitlab.example.com/api/v4/projects/8/issues/8/notes?page=3&per_page=3",
		linkFirst: "https://gitlab.example.com/api/v4/projects/8/issues/8/notes?page=1&per_page=3",
		linkLast:  "https://gitlab.example.com/api/v4/projects/8/issues/8/notes?page=3&per_page=3",
	}

	h := http.Header{}
	for k, v := range wantPageHeaders {
		h.Add(k, fmt.Sprint(v))
	}
	var linkHeaderComponents []string
	for k, v := range wantLinkHeaders {
		if v != "" {
			linkHeaderComponents = append(linkHeaderComponents, fmt.Sprintf("<%s>; rel=%q", v, k))
		}
	}
	h.Add("Link", strings.Join(linkHeaderComponents, ", "))

	r := newResponse(&http.Response{
		Header: h,
	})

	gotPageHeaders := map[string]int64{
		xTotal:      r.TotalItems,
		xTotalPages: r.TotalPages,
		xPerPage:    r.ItemsPerPage,
		xPage:       r.CurrentPage,
		xNextPage:   r.NextPage,
		xPrevPage:   r.PreviousPage,
	}
	assert.Equal(t, wantPageHeaders, gotPageHeaders)

	gotLinkHeaders := map[string]string{
		linkPrev:  r.PreviousLink,
		linkNext:  r.NextLink,
		linkFirst: r.FirstLink,
		linkLast:  r.LastLink,
	}
	assert.Equal(t, wantLinkHeaders, gotLinkHeaders)
}

func TestPaginationPopulatePageValuesKeyset(t *testing.T) {
	t.Parallel()
	wantPageHeaders := map[string]int64{
		xTotal:      0,
		xTotalPages: 0,
		xPerPage:    0,
		xPage:       0,
		xNextPage:   0,
		xPrevPage:   0,
	}
	wantLinkHeaders := map[string]string{
		linkPrev:  "",
		linkFirst: "",
		linkLast:  "",
	}

	h := http.Header{}
	for k, v := range wantPageHeaders {
		h.Add(k, fmt.Sprint(v))
	}
	var linkHeaderComponents []string
	for k, v := range wantLinkHeaders {
		if v != "" {
			linkHeaderComponents = append(linkHeaderComponents, fmt.Sprintf("<%s>; rel=%q", v, k))
		}
	}
	h.Add("Link", strings.Join(linkHeaderComponents, ", "))

	r := newResponse(&http.Response{
		Header: h,
	})

	gotPageHeaders := map[string]int64{
		xTotal:      r.TotalItems,
		xTotalPages: r.TotalPages,
		xPerPage:    r.ItemsPerPage,
		xPage:       r.CurrentPage,
		xNextPage:   r.NextPage,
		xPrevPage:   r.PreviousPage,
	}
	assert.Equal(t, wantPageHeaders, gotPageHeaders)
}

func TestPaginationPopulateLinkValues(t *testing.T) {
	t.Parallel()

	const (
		prevURL  = "https://gitlab.example.com/api/v4/projects?page=2&per_page=20"
		nextURL  = "https://gitlab.example.com/api/v4/projects?page=4&per_page=20"
		firstURL = "https://gitlab.example.com/api/v4/projects?page=1&per_page=20"
		lastURL  = "https://gitlab.example.com/api/v4/projects?page=5&per_page=20"
	)

	type links struct {
		prev, next, first, last string
	}

	tests := map[string]struct {
		header string
		want   links
	}{
		// A first parameter without a value used to make newResponse
		// panic with an index out of range. Such a link is skipped and
		// the other links still count.
		"parameter without a value before rel": {
			header: "<" + nextURL + `>; anchor; rel="next"`,
		},
		"rel without a value": {
			header: "<" + nextURL + ">; rel",
		},
		"parameter without a value in one of two links": {
			header: "<" + prevURL + `>; anchor; rel="prev", <` + nextURL + `>; rel="next"`,
			want:   links{next: nextURL},
		},

		// The relation type is the value of the first parameter after
		// the URL, whatever its name. These cases pin that reading,
		// including where RFC 8288 reads a header differently.
		"offset links in the format GitLab sends": {
			header: "<" + prevURL + `>; rel="prev", <` + nextURL + `>; rel="next", <` +
				firstURL + `>; rel="first", <` + lastURL + `>; rel="last"`,
			want: links{prev: prevURL, next: nextURL, first: firstURL, last: lastURL},
		},
		"keyset link in the format GitLab sends": {
			header: "<" + nextURL + `>; rel="next"`,
			want:   links{next: nextURL},
		},
		"unquoted value and a name in another case": {
			header: "<" + nextURL + ">; REL=next",
			want:   links{next: nextURL},
		},
		"two rel parameters": {
			header: "<" + nextURL + `>; rel="next"; rel="last"`,
			want:   links{next: nextURL},
		},
		"another parameter before rel": {
			header: "<" + nextURL + `>; type="application/json"; rel="next"`,
		},
		"another parameter whose value is a relation type": {
			header: "<" + nextURL + `>; title="next"`,
			want:   links{next: nextURL},
		},
		"whitespace around the equals sign": {
			header: "<" + nextURL + `>; rel = "next"`,
		},
		"whitespace after the value": {
			header: "<" + prevURL + `>; rel="prev" , <` + nextURL + `>; rel="next"`,
			want:   links{next: nextURL},
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			h := http.Header{}
			h.Add("Link", tc.header)

			var r *Response
			require.NotPanics(t, func() {
				r = newResponse(&http.Response{Header: h})
			})
			got := links{prev: r.PreviousLink, next: r.NextLink, first: r.FirstLink, last: r.LastLink}
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestClientDo_LinkParameterWithoutValue(t *testing.T) {
	t.Parallel()

	const nextURL = "https://gitlab.example.com/api/v4/projects?id_before=2"

	tests := map[string]string{
		"parameter without a value before rel": "<" + nextURL + `>; anchor; rel="next"`,
		"rel without a value":                  "<" + nextURL + ">; rel",
	}

	for name, link := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			mux, client := setup(t)

			// GIVEN: A keyset page whose Link header has a first parameter
			// without a value
			mux.HandleFunc("GET /api/v4/projects", func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Add("Link", link)
				fmt.Fprint(w, `[{"id":1}]`)
			})

			// WHEN: The page is listed
			opt := &ListProjectsOptions{
				ListOptions: ListOptions{
					Pagination: "keyset",
					OrderBy:    "id",
				},
			}
			var projects []*Project
			var resp *Response
			var err error
			require.NotPanics(t, func() {
				projects, resp, err = client.Projects.ListProjects(opt)
			})

			// THEN: The page is returned and the link is skipped
			require.NoError(t, err)
			require.Len(t, projects, 1)
			assert.Equal(t, int64(1), projects[0].ID)
			assert.Empty(t, resp.NextLink)
		})
	}
}

func TestNewRetryableHTTPClientWithRetryCheck(t *testing.T) {
	t.Parallel()

	_, client := setup(t)

	httpClient := &http.Client{}
	logger := struct{}{}
	retryWaitMin := 10 * time.Second
	retryWaitMax := 20 * time.Second
	retryMax := 30
	requestLogHook := retryablehttp.RequestLogHook(func(logger retryablehttp.Logger, request *http.Request, i int) {
	})
	checkRetry := retryablehttp.CheckRetry(func(ctx context.Context, resp *http.Response, err error) (bool, error) {
		return false, nil
	})
	backoff := retryablehttp.Backoff(func(min, max time.Duration, attemptNum int, resp *http.Response) time.Duration {
		return time.Second
	})
	errorHandler := retryablehttp.ErrorHandler(func(resp *http.Response, err error, numTries int) (*http.Response, error) {
		return nil, nil
	})
	prepareRetry := retryablehttp.PrepareRetry(func(req *http.Request) error {
		return nil
	})

	newCheckRetry := retryablehttp.CheckRetry(func(ctx context.Context, resp *http.Response, err error) (bool, error) {
		return false, nil
	})

	client.client.HTTPClient = httpClient
	client.client.Logger = logger
	client.client.RetryWaitMin = retryWaitMin
	client.client.RetryWaitMax = retryWaitMax
	client.client.RetryMax = retryMax
	client.client.RequestLogHook = requestLogHook
	client.client.CheckRetry = checkRetry
	client.client.Backoff = backoff
	client.client.ErrorHandler = errorHandler
	client.client.PrepareRetry = prepareRetry

	actual := client.newRetryableHTTPClientWithRetryCheck(newCheckRetry)

	assert.Equal(t, httpClient, actual.HTTPClient)
	assert.Equal(t, logger, actual.Logger)
	assert.Equal(t, retryWaitMin, actual.RetryWaitMin)
	assert.Equal(t, retryWaitMax, actual.RetryWaitMax)
	assert.Equal(t, retryMax, actual.RetryMax)
	assert.Equal(t, reflect.ValueOf(requestLogHook).Pointer(), reflect.ValueOf(actual.RequestLogHook).Pointer())
	assert.Equal(t, reflect.ValueOf(newCheckRetry).Pointer(), reflect.ValueOf(actual.CheckRetry).Pointer())
	assert.Equal(t, reflect.ValueOf(backoff).Pointer(), reflect.ValueOf(actual.Backoff).Pointer())
	assert.Equal(t, reflect.ValueOf(errorHandler).Pointer(), reflect.ValueOf(actual.ErrorHandler).Pointer())
	assert.Equal(t, reflect.ValueOf(prepareRetry).Pointer(), reflect.ValueOf(actual.PrepareRetry).Pointer())
}

func TestExponentialBackoffLogic(t *testing.T) {
	t.Parallel()
	// Can't use the default `setup` because it disabled the backoff
	mux := http.NewServeMux()
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	client, err := NewClient("",
		WithBaseURL(server.URL),
	)
	require.NoError(t, err)

	// Create a method that returns 429
	mux.HandleFunc("/api/v4/projects/1", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		w.WriteHeader(http.StatusTooManyRequests)
	})

	// Measure the time at the start of the test
	start := time.Now()

	// Send a request (which will get a bunch of 429s)
	// None of the responses matter, so ignore them all
	_, resp, _ := client.Projects.GetProject(1, nil)
	end := time.Now()

	// The test should run for _at least_ 3,200 milliseconds
	duration := end.Sub(start)
	assert.GreaterOrEqual(t, duration, 3200*time.Millisecond)
	assert.Equal(t, 429, resp.StatusCode)
}

// rateLimitTestMinWait and rateLimitTestMaxWait are the minimum and maximum
// waits most of the rate limit backoff tests use. The jitter stays below
// 50ms, so a fallback to the exponential backoff and a wait of the minimum
// cannot be mistaken for each other.
const (
	rateLimitTestMinWait = 100 * time.Millisecond
	rateLimitTestMaxWait = 150 * time.Millisecond
)

// newRateLimitedResponse returns a 429 response with header.
func newRateLimitedResponse(header http.Header) *http.Response {
	return &http.Response{
		StatusCode: http.StatusTooManyRequests,
		Header:     header,
	}
}

// newRequestWithDeadline returns a request whose context has a deadline d
// from now, which has passed already when d is negative.
func newRequestWithDeadline(t *testing.T, d time.Duration) *http.Request {
	t.Helper()

	ctx, cancel := context.WithDeadline(t.Context(), time.Now().Add(d))
	t.Cleanup(cancel)
	return httptest.NewRequestWithContext(ctx, http.MethodGet, "/", nil)
}

// The tests that follow check the backoff from a 429 of a client with
// WithRetryAfterBackoff. The jitter added on top of a wait lies between zero
// and max-min, which is negative when max is below min, so each checks the
// wait against a lower bound and, unless the wait can saturate at the longest
// duration, an upper one.

func TestRateLimitBackoff_RetryAfterInSeconds(t *testing.T) {
	t.Parallel()

	// GIVEN a client with WithRetryAfterBackoff and a 429 with a Retry-After
	// of 30 seconds
	client, err := NewClient("", WithRetryAfterBackoff())
	require.NoError(t, err)
	resp := newRateLimitedResponse(http.Header{"Retry-After": []string{"30"}})

	// WHEN the client backs off from it
	wait := client.rateLimitBackoff(rateLimitTestMinWait, rateLimitTestMaxWait, 1, resp)

	// THEN it waits for the Retry-After plus the jitter
	assert.GreaterOrEqual(t, wait, 30*time.Second)
	assert.Less(t, wait, 30*time.Second+rateLimitTestMaxWait-rateLimitTestMinWait)
}

func TestRateLimitBackoff_RetryAfterAsHTTPDate(t *testing.T) {
	t.Parallel()

	// GIVEN a client with WithRetryAfterBackoff and a 429 with a Retry-After
	// date 30 seconds away
	client, err := NewClient("", WithRetryAfterBackoff())
	require.NoError(t, err)
	date := time.Now().Add(30 * time.Second).UTC().Format(http.TimeFormat)
	resp := newRateLimitedResponse(http.Header{"Retry-After": []string{date}})

	// WHEN the client backs off from it
	wait := client.rateLimitBackoff(rateLimitTestMinWait, rateLimitTestMaxWait, 1, resp)

	// THEN it waits until that date plus the jitter. An HTTP date has a
	// resolution of one second.
	assert.GreaterOrEqual(t, wait, 28*time.Second)
	assert.Less(t, wait, 30*time.Second+rateLimitTestMaxWait-rateLimitTestMinWait)
}

func TestRateLimitBackoff_RetryAfterShorterThanMinimumKeepsMinimum(t *testing.T) {
	t.Parallel()

	// GIVEN a client with WithRetryAfterBackoff and a 429 with a Retry-After
	// of 1 second, shorter than the minimum wait of 5 seconds
	client, err := NewClient("", WithRetryAfterBackoff())
	require.NoError(t, err)
	resp := newRateLimitedResponse(http.Header{"Retry-After": []string{"1"}})

	// WHEN the client backs off from it
	wait := client.rateLimitBackoff(5*time.Second, 5*time.Second+300*time.Millisecond, 1, resp)

	// THEN it waits for the minimum plus the jitter
	assert.GreaterOrEqual(t, wait, 5*time.Second)
	assert.Less(t, wait, 5*time.Second+300*time.Millisecond)
}

func TestRateLimitBackoff_RetryAfterEndingBeforeDeadlineIsWaitedFor(t *testing.T) {
	t.Parallel()

	// GIVEN a client with WithRetryAfterBackoff and a 429 with a Retry-After
	// of 30 seconds, for a request whose deadline is a minute away
	client, err := NewClient("", WithRetryAfterBackoff())
	require.NoError(t, err)
	resp := newRateLimitedResponse(http.Header{"Retry-After": []string{"30"}})
	resp.Request = newRequestWithDeadline(t, time.Minute)

	// WHEN the client backs off from it
	wait := client.rateLimitBackoff(rateLimitTestMinWait, rateLimitTestMaxWait, 1, resp)

	// THEN it waits for the Retry-After plus the jitter
	assert.GreaterOrEqual(t, wait, 30*time.Second)
	assert.Less(t, wait, 30*time.Second+rateLimitTestMaxWait-rateLimitTestMinWait)
}

func TestRateLimitBackoff_RetryAfterEndingAfterDeadlineFallsBack(t *testing.T) {
	t.Parallel()

	// GIVEN a client with WithRetryAfterBackoff and a 429 with a Retry-After
	// of 30 seconds, for a request whose deadline is 10 seconds away
	client, err := NewClient("", WithRetryAfterBackoff())
	require.NoError(t, err)
	resp := newRateLimitedResponse(http.Header{"Retry-After": []string{"30"}})
	resp.Request = newRequestWithDeadline(t, 10*time.Second)

	// WHEN the client backs off from it
	wait := client.rateLimitBackoff(rateLimitTestMinWait, rateLimitTestMaxWait, 1, resp)

	// THEN it takes the exponential backoff: twice the minimum plus the jitter
	assert.GreaterOrEqual(t, wait, 2*rateLimitTestMinWait)
	assert.Less(t, wait, 2*rateLimitTestMinWait+rateLimitTestMaxWait-rateLimitTestMinWait)
}

func TestRateLimitBackoff_RetryAfterOfZeroFallsBack(t *testing.T) {
	t.Parallel()

	// GIVEN a client with WithRetryAfterBackoff and a 429 with a Retry-After
	// of zero
	client, err := NewClient("", WithRetryAfterBackoff())
	require.NoError(t, err)
	resp := newRateLimitedResponse(http.Header{"Retry-After": []string{"0"}})

	// WHEN the client backs off from it
	wait := client.rateLimitBackoff(rateLimitTestMinWait, rateLimitTestMaxWait, 1, resp)

	// THEN it takes the exponential backoff: twice the minimum plus the jitter
	assert.GreaterOrEqual(t, wait, 2*rateLimitTestMinWait)
	assert.Less(t, wait, 2*rateLimitTestMinWait+rateLimitTestMaxWait-rateLimitTestMinWait)
}

func TestRateLimitBackoff_NegativeRetryAfterFallsBack(t *testing.T) {
	t.Parallel()

	// GIVEN a client with WithRetryAfterBackoff and a 429 with a negative
	// Retry-After
	client, err := NewClient("", WithRetryAfterBackoff())
	require.NoError(t, err)
	resp := newRateLimitedResponse(http.Header{"Retry-After": []string{"-30"}})

	// WHEN the client backs off from it
	wait := client.rateLimitBackoff(rateLimitTestMinWait, rateLimitTestMaxWait, 1, resp)

	// THEN it takes the exponential backoff: twice the minimum plus the jitter
	assert.GreaterOrEqual(t, wait, 2*rateLimitTestMinWait)
	assert.Less(t, wait, 2*rateLimitTestMinWait+rateLimitTestMaxWait-rateLimitTestMinWait)
}

func TestRateLimitBackoff_NegativeRetryAfterTooLargeForDurationFallsBack(t *testing.T) {
	t.Parallel()

	// GIVEN a client with WithRetryAfterBackoff and a 429 with a negative
	// Retry-After too large for a duration: in nanoseconds this is -1e19,
	// which wraps around to a positive wait of about 267 years if it is
	// multiplied
	client, err := NewClient("", WithRetryAfterBackoff())
	require.NoError(t, err)
	resp := newRateLimitedResponse(http.Header{"Retry-After": []string{"-10000000000"}})

	// WHEN the client backs off from it
	wait := client.rateLimitBackoff(rateLimitTestMinWait, rateLimitTestMaxWait, 1, resp)

	// THEN it takes the exponential backoff: twice the minimum plus the jitter
	assert.GreaterOrEqual(t, wait, 2*rateLimitTestMinWait)
	assert.Less(t, wait, 2*rateLimitTestMinWait+rateLimitTestMaxWait-rateLimitTestMinWait)
}

func TestRateLimitBackoff_UnparsableRetryAfterFallsBack(t *testing.T) {
	t.Parallel()

	// GIVEN a client with WithRetryAfterBackoff and a 429 with a Retry-After
	// that is neither a number nor a date
	client, err := NewClient("", WithRetryAfterBackoff())
	require.NoError(t, err)
	resp := newRateLimitedResponse(http.Header{"Retry-After": []string{"soon"}})

	// WHEN the client backs off from it
	wait := client.rateLimitBackoff(rateLimitTestMinWait, rateLimitTestMaxWait, 1, resp)

	// THEN it takes the exponential backoff: twice the minimum plus the jitter
	assert.GreaterOrEqual(t, wait, 2*rateLimitTestMinWait)
	assert.Less(t, wait, 2*rateLimitTestMinWait+rateLimitTestMaxWait-rateLimitTestMinWait)
}

func TestRateLimitBackoff_RetryAfterTooLargeForDurationFallsBack(t *testing.T) {
	t.Parallel()

	// GIVEN a client with WithRetryAfterBackoff and a 429 with a Retry-After
	// too large for a duration
	client, err := NewClient("", WithRetryAfterBackoff())
	require.NoError(t, err)
	resp := newRateLimitedResponse(http.Header{"Retry-After": []string{"99999999999"}})

	// WHEN the client backs off from it
	wait := client.rateLimitBackoff(rateLimitTestMinWait, rateLimitTestMaxWait, 1, resp)

	// THEN it takes the exponential backoff: twice the minimum plus the jitter
	assert.GreaterOrEqual(t, wait, 2*rateLimitTestMinWait)
	assert.Less(t, wait, 2*rateLimitTestMinWait+rateLimitTestMaxWait-rateLimitTestMinWait)
}

func TestRateLimitBackoff_RetryAfterDateInPastFallsBack(t *testing.T) {
	t.Parallel()

	// GIVEN a client with WithRetryAfterBackoff and a 429 with a Retry-After
	// date 30 seconds ago
	client, err := NewClient("", WithRetryAfterBackoff())
	require.NoError(t, err)
	date := time.Now().Add(-30 * time.Second).UTC().Format(http.TimeFormat)
	resp := newRateLimitedResponse(http.Header{"Retry-After": []string{date}})

	// WHEN the client backs off from it
	wait := client.rateLimitBackoff(rateLimitTestMinWait, rateLimitTestMaxWait, 1, resp)

	// THEN it takes the exponential backoff: twice the minimum plus the jitter
	assert.GreaterOrEqual(t, wait, 2*rateLimitTestMinWait)
	assert.Less(t, wait, 2*rateLimitTestMinWait+rateLimitTestMaxWait-rateLimitTestMinWait)
}

func TestRateLimitBackoff_RetryAfterDateTooFarInFutureFallsBack(t *testing.T) {
	t.Parallel()

	// GIVEN a client with WithRetryAfterBackoff and a 429 with a Retry-After
	// date too far in the future for a duration: time.Until saturates at the
	// longest duration for a date this far away, about 292 years
	client, err := NewClient("", WithRetryAfterBackoff())
	require.NoError(t, err)
	resp := newRateLimitedResponse(http.Header{"Retry-After": []string{"Fri, 31 Dec 9999 23:59:59 GMT"}})

	// WHEN the client backs off from it
	wait := client.rateLimitBackoff(rateLimitTestMinWait, rateLimitTestMaxWait, 1, resp)

	// THEN it takes the exponential backoff: twice the minimum plus the jitter
	assert.GreaterOrEqual(t, wait, 2*rateLimitTestMinWait)
	assert.Less(t, wait, 2*rateLimitTestMinWait+rateLimitTestMaxWait-rateLimitTestMinWait)
}

func TestRateLimitBackoff_RetryAfterDateTooFarInPastFallsBack(t *testing.T) {
	t.Parallel()

	// GIVEN a client with WithRetryAfterBackoff and a 429 with a Retry-After
	// date too far in the past for a duration
	client, err := NewClient("", WithRetryAfterBackoff())
	require.NoError(t, err)
	resp := newRateLimitedResponse(http.Header{"Retry-After": []string{"Mon, 01 Jan 0001 00:00:00 GMT"}})

	// WHEN the client backs off from it
	wait := client.rateLimitBackoff(rateLimitTestMinWait, rateLimitTestMaxWait, 1, resp)

	// THEN it takes the exponential backoff: twice the minimum plus the jitter
	assert.GreaterOrEqual(t, wait, 2*rateLimitTestMinWait)
	assert.Less(t, wait, 2*rateLimitTestMinWait+rateLimitTestMaxWait-rateLimitTestMinWait)
}

func TestRateLimitBackoff_NoRateLimitHeadersUseExponentialBackoff(t *testing.T) {
	t.Parallel()

	// GIVEN a client with WithRetryAfterBackoff and a 429 with no rate limit
	// headers
	client, err := NewClient("", WithRetryAfterBackoff())
	require.NoError(t, err)
	resp := newRateLimitedResponse(http.Header{})

	// WHEN the client backs off from it on the third attempt
	wait := client.rateLimitBackoff(rateLimitTestMinWait, rateLimitTestMaxWait, 3, resp)

	// THEN it takes the exponential backoff: eight times the minimum plus the
	// jitter
	assert.GreaterOrEqual(t, wait, 8*rateLimitTestMinWait)
	assert.Less(t, wait, 8*rateLimitTestMinWait+rateLimitTestMaxWait-rateLimitTestMinWait)
}

func TestRateLimitBackoff_RatelimitResetTakesPrecedenceOverRetryAfter(t *testing.T) {
	t.Parallel()

	// GIVEN a client with WithRetryAfterBackoff and a 429 with a
	// Ratelimit-Reset 10 seconds away and a Retry-After of 30 seconds
	client, err := NewClient("", WithRetryAfterBackoff())
	require.NoError(t, err)
	reset := strconv.FormatInt(time.Now().Add(10*time.Second).Unix(), 10)
	resp := newRateLimitedResponse(http.Header{
		"Ratelimit-Reset": []string{reset},
		"Retry-After":     []string{"30"},
	})

	// WHEN the client backs off from it
	wait := client.rateLimitBackoff(rateLimitTestMinWait, rateLimitTestMaxWait, 1, resp)

	// THEN it waits until the Ratelimit-Reset plus the jitter.
	// Ratelimit-Reset is a Unix time with a resolution of one second.
	assert.GreaterOrEqual(t, wait, 8*time.Second)
	assert.Less(t, wait, 10*time.Second+rateLimitTestMaxWait-rateLimitTestMinWait)
}

func TestRateLimitBackoff_RatelimitResetTooFarInFutureSaturates(t *testing.T) {
	t.Parallel()

	// GIVEN a client with WithRetryAfterBackoff and a 429 with a
	// Ratelimit-Reset too far in the future for the jitter to fit: time.Until
	// saturates at the longest duration for a reset this far away, so any
	// jitter added on top overflows
	client, err := NewClient("", WithRetryAfterBackoff())
	require.NoError(t, err)
	reset := time.Date(9999, time.December, 31, 23, 59, 59, 0, time.UTC).Unix()
	resp := newRateLimitedResponse(http.Header{"Ratelimit-Reset": []string{strconv.FormatInt(reset, 10)}})

	// WHEN the client backs off from it
	wait := client.rateLimitBackoff(rateLimitTestMinWait, rateLimitTestMaxWait, 1, resp)

	// THEN the wait saturates at the longest duration
	assert.GreaterOrEqual(t, wait, time.Duration(math.MaxInt64))
}

func TestRateLimitBackoff_RetryAfterNearLongestDurationDoesNotWrapAround(t *testing.T) {
	t.Parallel()

	// GIVEN a client with WithRetryAfterBackoff and a 429 with a Retry-After
	// of the most seconds a time.Duration holds, 0.85s short of the longest
	// duration
	client, err := NewClient("", WithRetryAfterBackoff())
	require.NoError(t, err)
	resp := newRateLimitedResponse(http.Header{"Retry-After": []string{"9223372036"}})

	// WHEN the client backs off from it, with a window wide enough to make a
	// jitter above those 0.85s all but certain
	wait := client.rateLimitBackoff(time.Second, 24*time.Hour, 1, resp)

	// THEN, whether the jitter fits on top or the wait saturates, the wait is
	// longer than the Retry-After; a wait that dropped the jitter would not be
	assert.GreaterOrEqual(t, wait, 9223372036*time.Second+time.Nanosecond)
}

func TestRateLimitBackoff_MaximumBelowMinimumDoesNotSaturate(t *testing.T) {
	t.Parallel()

	// GIVEN a client with WithRetryAfterBackoff and a 429 with no rate limit
	// headers
	client, err := NewClient("", WithRetryAfterBackoff())
	require.NoError(t, err)
	resp := newRateLimitedResponse(http.Header{})

	// WHEN the client backs off from it with the minimum and maximum waits
	// swapped, which WithCustomRetryWaitMinMax does not prevent, so the
	// jitter is negative
	wait := client.rateLimitBackoff(rateLimitTestMaxWait, rateLimitTestMinWait, 1, resp)

	// THEN the wait is the doubled minimum, less up to the width of the
	// window: the jitter is in (rateLimitTestMinWait-rateLimitTestMaxWait, 0]
	assert.GreaterOrEqual(t, wait, 2*rateLimitTestMaxWait-(rateLimitTestMaxWait-rateLimitTestMinWait))
	assert.Less(t, wait, 2*rateLimitTestMaxWait+time.Nanosecond)
}

// The TestRateLimitBackoff_WithoutRetryAfterBackoff_ tests check that a
// client without WithRetryAfterBackoff backs off from a 429 as it did before
// the option: it waits for Ratelimit-Reset, and takes the exponential backoff
// for a Retry-After without Ratelimit-Reset.

func TestRateLimitBackoff_WithoutRetryAfterBackoff_RetryAfterInSecondsUsesExponentialBackoff(t *testing.T) {
	t.Parallel()

	// GIVEN a client without WithRetryAfterBackoff and a 429 with a
	// Retry-After of 30 seconds
	client, err := NewClient("")
	require.NoError(t, err)
	resp := newRateLimitedResponse(http.Header{"Retry-After": []string{"30"}})

	// WHEN the client backs off from it
	wait := client.rateLimitBackoff(rateLimitTestMinWait, rateLimitTestMaxWait, 1, resp)

	// THEN it takes the exponential backoff: twice the minimum plus the jitter
	assert.GreaterOrEqual(t, wait, 2*rateLimitTestMinWait)
	assert.Less(t, wait, 2*rateLimitTestMinWait+rateLimitTestMaxWait-rateLimitTestMinWait)
}

func TestRateLimitBackoff_WithoutRetryAfterBackoff_RetryAfterAsHTTPDateUsesExponentialBackoff(t *testing.T) {
	t.Parallel()

	// GIVEN a client without WithRetryAfterBackoff and a 429 with a
	// Retry-After date 30 seconds away
	client, err := NewClient("")
	require.NoError(t, err)
	date := time.Now().Add(30 * time.Second).UTC().Format(http.TimeFormat)
	resp := newRateLimitedResponse(http.Header{"Retry-After": []string{date}})

	// WHEN the client backs off from it
	wait := client.rateLimitBackoff(rateLimitTestMinWait, rateLimitTestMaxWait, 1, resp)

	// THEN it takes the exponential backoff: twice the minimum plus the jitter
	assert.GreaterOrEqual(t, wait, 2*rateLimitTestMinWait)
	assert.Less(t, wait, 2*rateLimitTestMinWait+rateLimitTestMaxWait-rateLimitTestMinWait)
}

func TestRateLimitBackoff_WithoutRetryAfterBackoff_RatelimitResetIsWaitedFor(t *testing.T) {
	t.Parallel()

	// GIVEN a client without WithRetryAfterBackoff and a 429 with a
	// Ratelimit-Reset 10 seconds away and a Retry-After of 30 seconds
	client, err := NewClient("")
	require.NoError(t, err)
	reset := strconv.FormatInt(time.Now().Add(10*time.Second).Unix(), 10)
	resp := newRateLimitedResponse(http.Header{
		"Ratelimit-Reset": []string{reset},
		"Retry-After":     []string{"30"},
	})

	// WHEN the client backs off from it
	wait := client.rateLimitBackoff(rateLimitTestMinWait, rateLimitTestMaxWait, 1, resp)

	// THEN it waits until the Ratelimit-Reset plus the jitter.
	// Ratelimit-Reset is a Unix time with a resolution of one second.
	assert.GreaterOrEqual(t, wait, 8*time.Second)
	assert.Less(t, wait, 10*time.Second+rateLimitTestMaxWait-rateLimitTestMinWait)
}

func TestRateLimitBackoff_WithoutRetryAfterBackoff_RatelimitResetTooFarInFutureSaturates(t *testing.T) {
	t.Parallel()

	// GIVEN a client without WithRetryAfterBackoff and a 429 with a
	// Ratelimit-Reset too far in the future for the jitter to fit
	client, err := NewClient("")
	require.NoError(t, err)
	reset := time.Date(9999, time.December, 31, 23, 59, 59, 0, time.UTC).Unix()
	resp := newRateLimitedResponse(http.Header{"Ratelimit-Reset": []string{strconv.FormatInt(reset, 10)}})

	// WHEN the client backs off from it
	wait := client.rateLimitBackoff(rateLimitTestMinWait, rateLimitTestMaxWait, 1, resp)

	// THEN the wait saturates at the longest duration
	assert.GreaterOrEqual(t, wait, time.Duration(math.MaxInt64))
}

// The TestRetryAfterWait_ tests check when a client waits for a Retry-After,
// and how long before the jitter: only with WithRetryAfterBackoff, and only
// when the wait with its jitter ends before the deadline of the request's
// context.

func TestRetryAfterWait_WithoutOptionIsNotWaitedFor(t *testing.T) {
	t.Parallel()

	// GIVEN a client without WithRetryAfterBackoff and a 429 carrying only a
	// Retry-After of 30 seconds, for a request with no deadline
	client, err := NewClient("")
	require.NoError(t, err)
	resp := newRateLimitedResponse(http.Header{"Retry-After": []string{"30"}})
	resp.Request = httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)

	// WHEN the client works out the wait
	wait, ok := client.retryAfterWait(resp, 100*time.Millisecond, 0)

	// THEN it does not wait for the Retry-After
	assert.False(t, ok)
	assert.Zero(t, wait)
}

func TestRetryAfterWait_WithoutDeadlineIsWaitedFor(t *testing.T) {
	t.Parallel()

	// GIVEN a client with WithRetryAfterBackoff and a 429 carrying only a
	// Retry-After of 30 seconds, for a request with no deadline
	client, err := NewClient("", WithRetryAfterBackoff())
	require.NoError(t, err)
	resp := newRateLimitedResponse(http.Header{"Retry-After": []string{"30"}})
	resp.Request = httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)

	// WHEN the client works out the wait with a jitter of 1 second
	wait, ok := client.retryAfterWait(resp, 100*time.Millisecond, time.Second)

	// THEN it waits for the Retry-After
	assert.True(t, ok)
	assert.Equal(t, 30*time.Second, wait)
}

func TestRetryAfterWait_ResponseWithoutRequestIsWaitedFor(t *testing.T) {
	t.Parallel()

	// GIVEN a client with WithRetryAfterBackoff and a 429 carrying only a
	// Retry-After of 30 seconds, with no request
	client, err := NewClient("", WithRetryAfterBackoff())
	require.NoError(t, err)
	resp := newRateLimitedResponse(http.Header{"Retry-After": []string{"30"}})

	// WHEN the client works out the wait
	wait, ok := client.retryAfterWait(resp, 100*time.Millisecond, 0)

	// THEN it waits for the Retry-After
	assert.True(t, ok)
	assert.Equal(t, 30*time.Second, wait)
}

func TestRetryAfterWait_EndingBeforeDeadlineIsWaitedFor(t *testing.T) {
	t.Parallel()

	// GIVEN a client with WithRetryAfterBackoff and a 429 carrying only a
	// Retry-After of 30 seconds, for a request whose deadline is a minute away
	client, err := NewClient("", WithRetryAfterBackoff())
	require.NoError(t, err)
	resp := newRateLimitedResponse(http.Header{"Retry-After": []string{"30"}})
	resp.Request = newRequestWithDeadline(t, time.Minute)

	// WHEN the client works out the wait with a jitter of 1 second
	wait, ok := client.retryAfterWait(resp, 100*time.Millisecond, time.Second)

	// THEN it waits for the Retry-After
	assert.True(t, ok)
	assert.Equal(t, 30*time.Second, wait)
}

func TestRetryAfterWait_EndingAfterDeadlineIsNotWaitedFor(t *testing.T) {
	t.Parallel()

	// GIVEN a client with WithRetryAfterBackoff and a 429 carrying only a
	// Retry-After of 30 seconds, for a request whose deadline is 10 seconds
	// away
	client, err := NewClient("", WithRetryAfterBackoff())
	require.NoError(t, err)
	resp := newRateLimitedResponse(http.Header{"Retry-After": []string{"30"}})
	resp.Request = newRequestWithDeadline(t, 10*time.Second)

	// WHEN the client works out the wait
	wait, ok := client.retryAfterWait(resp, 100*time.Millisecond, 0)

	// THEN it does not wait for the Retry-After
	assert.False(t, ok)
	assert.Zero(t, wait)
}

func TestRetryAfterWait_JitterEndingAfterDeadlineIsNotWaitedFor(t *testing.T) {
	t.Parallel()

	// GIVEN a client with WithRetryAfterBackoff and a 429 carrying only a
	// Retry-After of 30 seconds, for a request whose deadline is 30.5 seconds
	// away
	client, err := NewClient("", WithRetryAfterBackoff())
	require.NoError(t, err)
	resp := newRateLimitedResponse(http.Header{"Retry-After": []string{"30"}})
	resp.Request = newRequestWithDeadline(t, 30*time.Second+500*time.Millisecond)

	// WHEN the client works out the wait with a jitter of 1 second
	wait, ok := client.retryAfterWait(resp, 100*time.Millisecond, time.Second)

	// THEN it does not wait for the Retry-After
	assert.False(t, ok)
	assert.Zero(t, wait)
}

func TestRetryAfterWait_PassedDeadlineIsNotWaitedFor(t *testing.T) {
	t.Parallel()

	// GIVEN a client with WithRetryAfterBackoff and a 429 carrying only a
	// Retry-After of 30 seconds, for a request whose deadline has passed
	client, err := NewClient("", WithRetryAfterBackoff())
	require.NoError(t, err)
	resp := newRateLimitedResponse(http.Header{"Retry-After": []string{"30"}})
	resp.Request = newRequestWithDeadline(t, -time.Second)

	// WHEN the client works out the wait
	wait, ok := client.retryAfterWait(resp, 100*time.Millisecond, 0)

	// THEN it does not wait for the Retry-After
	assert.False(t, ok)
	assert.Zero(t, wait)
}

func TestRetryAfterWait_NearLongestDurationEndsAfterAnyDeadline(t *testing.T) {
	t.Parallel()

	// GIVEN a client with WithRetryAfterBackoff and a 429 carrying only a
	// Retry-After of the most seconds a time.Duration holds, 0.85s short of
	// the longest duration, so the jitter saturates it, for a request whose
	// deadline is an hour away
	client, err := NewClient("", WithRetryAfterBackoff())
	require.NoError(t, err)
	resp := newRateLimitedResponse(http.Header{"Retry-After": []string{"9223372036"}})
	resp.Request = newRequestWithDeadline(t, time.Hour)

	// WHEN the client works out the wait with a jitter of 1 second
	wait, ok := client.retryAfterWait(resp, 100*time.Millisecond, time.Second)

	// THEN it does not wait for the Retry-After
	assert.False(t, ok)
	assert.Zero(t, wait)
}

func TestRetryAfterWait_ShorterThanMinimumWaitsForMinimum(t *testing.T) {
	t.Parallel()

	// GIVEN a client with WithRetryAfterBackoff and a 429 carrying only a
	// Retry-After of 1 second, for a request whose deadline is a minute away
	client, err := NewClient("", WithRetryAfterBackoff())
	require.NoError(t, err)
	resp := newRateLimitedResponse(http.Header{"Retry-After": []string{"1"}})
	resp.Request = newRequestWithDeadline(t, time.Minute)

	// WHEN the client works out the wait with a minimum wait of 5 seconds
	wait, ok := client.retryAfterWait(resp, 5*time.Second, 0)

	// THEN it waits for the minimum
	assert.True(t, ok)
	assert.Equal(t, 5*time.Second, wait)
}

func TestRetryAfterWait_UnusableValueIsNotWaitedFor(t *testing.T) {
	t.Parallel()

	// GIVEN a client with WithRetryAfterBackoff and a 429 carrying only a
	// Retry-After that is neither a number nor a date, for a request with no
	// deadline
	client, err := NewClient("", WithRetryAfterBackoff())
	require.NoError(t, err)
	resp := newRateLimitedResponse(http.Header{"Retry-After": []string{"soon"}})
	resp.Request = httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)

	// WHEN the client works out the wait
	wait, ok := client.retryAfterWait(resp, 100*time.Millisecond, 0)

	// THEN it does not wait for the Retry-After
	assert.False(t, ok)
	assert.Zero(t, wait)
}

func TestRateLimitBackoff_RetryAfterDelaysTheRetry(t *testing.T) {
	t.Parallel()

	// GIVEN a server that answers the first request with a 429 carrying only
	// Retry-After, as the application rate limiter of GitLab does, and the
	// second with a 200, and a client with WithRetryAfterBackoff. The
	// default `setup` cannot be used because it disables the backoff.
	var calls atomic.Int32
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v4/projects/1", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		if calls.Add(1) == 1 {
			w.Header().Set("Retry-After", "1")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		fmt.Fprint(w, `{"id": 1}`)
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	client, err := NewClient("", WithBaseURL(server.URL), WithRetryAfterBackoff())
	require.NoError(t, err)

	// WHEN
	start := time.Now()
	_, resp, err := client.Projects.GetProject(1, nil)
	duration := time.Since(start)

	// THEN the retry waited for the Retry-After interval and succeeded
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, int32(2), calls.Load())
	assert.GreaterOrEqual(t, duration, time.Second)
}

func TestRateLimitBackoff_RetryAfterNotWaitedForByDefault(t *testing.T) {
	t.Parallel()

	// GIVEN a server that answers the first request with a 429 carrying only
	// Retry-After and the second with a 200, and a client without
	// WithRetryAfterBackoff
	var calls atomic.Int32
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v4/projects/1", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		if calls.Add(1) == 1 {
			w.Header().Set("Retry-After", "10")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		fmt.Fprint(w, `{"id": 1}`)
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	client, err := NewClient("", WithBaseURL(server.URL))
	require.NoError(t, err)

	// WHEN
	start := time.Now()
	_, resp, err := client.Projects.GetProject(1, nil)
	duration := time.Since(start)

	// THEN the retry took the exponential backoff instead of the 10 seconds
	// and succeeded
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, int32(2), calls.Load())
	assert.Less(t, duration, 5*time.Second)
}

func TestRateLimitBackoff_RetryAfterPastTheDeadlineReturnsThe429(t *testing.T) {
	t.Parallel()

	// GIVEN a server that answers every request with a 429 carrying a
	// Retry-After of a minute, and a client with WithRetryAfterBackoff and
	// one retry
	var calls atomic.Int32
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v4/projects/1", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		calls.Add(1)
		w.Header().Set("Retry-After", "60")
		w.WriteHeader(http.StatusTooManyRequests)
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	client, err := NewClient("",
		WithBaseURL(server.URL),
		WithRetryAfterBackoff(),
		WithCustomRetryMax(1),
	)
	require.NoError(t, err)

	// WHEN the request's deadline comes before the end of the Retry-After
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	start := time.Now()
	_, resp, err := client.Projects.GetProject(1, nil, WithContext(ctx))
	duration := time.Since(start)

	// THEN the retry took the exponential backoff, and the caller got the
	// 429 back rather than the context error at its deadline
	var errResp *ErrorResponse
	require.ErrorAs(t, err, &errResp)
	require.NotErrorIs(t, err, context.DeadlineExceeded)
	require.NotNil(t, resp)
	assert.Equal(t, http.StatusTooManyRequests, resp.StatusCode)
	assert.Equal(t, int32(2), calls.Load())
	assert.Less(t, duration, 5*time.Second)
}

func TestErrorResponsePreservesURLEncoding(t *testing.T) {
	t.Parallel()

	projectID := "group/subgroup"
	fileName := "path/file.txt"

	expectedEscapedPath := "/api/v4/projects/group%2Fsubgroup/repository/files/path%2Ffile%2Etxt"

	escapedProjectID := PathEscape(projectID)
	escapedFileName := PathEscape(fileName)
	escapedPath := fmt.Sprintf("/api/v4/projects/%s/repository/files/%s",
		escapedProjectID, escapedFileName)

	require.Equal(t, expectedEscapedPath, escapedPath)

	fullURL := "https://gitlab.com" + expectedEscapedPath
	req, _ := http.NewRequest("GET", fullURL, nil)
	resp := &http.Response{
		Request:    req,
		StatusCode: http.StatusNotFound,
		Body:       io.NopCloser(strings.NewReader(`{"message":"Not Found"}`)),
	}

	errorResponse := &ErrorResponse{StatusCode: http.StatusNotFound, Response: resp, Message: "Not Found"}

	require.ErrorContains(t, errorResponse, expectedEscapedPath)

	unescapedPath := fmt.Sprintf("/api/v4/projects/%s/repository/files/%s", projectID, fileName)
	assert.NotContains(t, errorResponse.Error(), unescapedPath)
}

func TestErrorResponse_Error_responseWithoutRequest(t *testing.T) {
	t.Parallel()

	// GIVEN an ErrorResponse whose response carries no request
	errResp := &ErrorResponse{
		StatusCode: http.StatusBadRequest,
		Response:   &http.Response{StatusCode: http.StatusBadRequest},
		Message:    "bad request",
	}

	// WHEN its message is read
	var got string
	require.NotPanics(t, func() { got = errResp.Error() })

	// THEN it reports the status code and the message
	assert.Equal(t, "400 bad request", got)
}

func TestErrorResponse_Error_responseWithoutRequestOrMessage(t *testing.T) {
	t.Parallel()

	// GIVEN an ErrorResponse with no message whose response carries no
	// request
	errResp := &ErrorResponse{
		StatusCode: http.StatusBadRequest,
		Response:   &http.Response{StatusCode: http.StatusBadRequest},
	}

	// WHEN its message is read
	var got string
	require.NotPanics(t, func() { got = errResp.Error() })

	// THEN it reports the status code alone
	assert.Equal(t, "HTTP 400", got)
}

func TestErrorResponse_Error_requestWithoutURL(t *testing.T) {
	t.Parallel()

	// GIVEN an ErrorResponse whose response carries a request without a URL
	errResp := &ErrorResponse{
		StatusCode: http.StatusBadRequest,
		Response: &http.Response{
			StatusCode: http.StatusBadRequest,
			Request:    &http.Request{Method: http.MethodGet},
		},
		Message: "bad request",
	}

	// WHEN its message is read
	var got string
	require.NotPanics(t, func() { got = errResp.Error() })

	// THEN it reports the status code and the message
	assert.Equal(t, "400 bad request", got)
}

func TestErrorResponse_Error_requestWithURL(t *testing.T) {
	t.Parallel()

	// GIVEN an ErrorResponse whose response carries a request with a URL
	reqURL, err := url.Parse("https://gitlab.example.com/api/v4/projects/1")
	require.NoError(t, err)
	errResp := &ErrorResponse{
		StatusCode: http.StatusBadRequest,
		Response: &http.Response{
			StatusCode: http.StatusBadRequest,
			Request:    &http.Request{Method: http.MethodGet, URL: reqURL},
		},
		Message: "bad request",
	}

	// WHEN its message is read
	got := errResp.Error()

	// THEN it reports the method, the URL, the status code and the message
	assert.Equal(t, "GET https://gitlab.example.com/api/v4/projects/1: 400 bad request", got)
}

func TestCheckResponse_responseWithoutRequest(t *testing.T) {
	t.Parallel()

	// GIVEN a 400 response that carries no request, as
	// httptest.ResponseRecorder builds one
	rec := httptest.NewRecorder()
	rec.WriteHeader(http.StatusBadRequest)
	fmt.Fprint(rec, `{"message":"bad request"}`)

	// WHEN the response is checked
	err := CheckResponse(rec.Result())

	// THEN the error reports the status and the message
	require.Error(t, err)
	var got string
	require.NotPanics(t, func() { got = err.Error() })
	assert.Equal(t, "400 {message: bad request}", got)
}

func TestClientDo_transportResponseWithoutRequest(t *testing.T) {
	t.Parallel()

	// GIVEN a client whose transport answers with a 400 response that
	// carries no request
	transport := StubRoundTripper(func(*http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusBadRequest,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       io.NopCloser(strings.NewReader(`{"message":"bad request"}`)),
		}, nil
	})
	client, err := NewClient("", WithHTTPClient(&http.Client{Transport: transport}))
	require.NoError(t, err)
	req, err := client.NewRequest(http.MethodGet, "test", nil, nil)
	require.NoError(t, err)

	// WHEN the request is sent
	_, err = client.Do(req, nil)

	// THEN the error reports the status and the message
	require.Error(t, err)
	var got string
	require.NotPanics(t, func() { got = err.Error() })
	assert.Equal(t, "400 {message: bad request}", got)
}

func TestNewClient_auth(t *testing.T) {
	t.Parallel()

	const token = "glpat-0123456789abcdefg"

	handler := func(w http.ResponseWriter, r *http.Request) {
		if got, want := r.Header.Get("Private-Token"), token; got != want {
			w.WriteHeader(http.StatusUnauthorized)
			fmt.Fprintf(w, "Authorization = %q, want %q", got, want)
			return
		}

		fmt.Fprint(w, "[]")
	}

	server := httptest.NewServer(http.HandlerFunc(handler))
	t.Cleanup(server.Close)

	client, err := NewClient(token,
		WithBaseURL(server.URL),
		WithHTTPClient(server.Client()),
	)
	require.NoError(t, err)

	projects, resp, err := client.Projects.ListProjects(&ListProjectsOptions{})
	require.NoError(t, err)

	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, []*Project{}, projects)
}

func TestNewJobClient_auth(t *testing.T) {
	t.Parallel()

	const token = "glcbt-0123456789abcdefg"

	handler := func(w http.ResponseWriter, r *http.Request) {
		if got, want := r.Header.Get("Job-Token"), token; got != want {
			w.WriteHeader(http.StatusUnauthorized)
			fmt.Fprintf(w, "Authorization = %q, want %q", got, want)
			return
		}

		fmt.Fprint(w, "[]")
	}

	server := httptest.NewServer(http.HandlerFunc(handler))
	t.Cleanup(server.Close)

	client, err := NewJobClient(token,
		WithBaseURL(server.URL),
		WithHTTPClient(server.Client()),
	)
	require.NoError(t, err)

	projects, resp, err := client.Projects.ListProjects(&ListProjectsOptions{})
	require.NoError(t, err)

	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, []*Project{}, projects)
}

func TestNewBasicAuthClient_auth(t *testing.T) {
	t.Parallel()

	const (
		username = "test-username"
		password = "test-p4ssw0rd"
		token    = "test-token"
	)

	mux := http.NewServeMux()

	mux.HandleFunc("/oauth/token", func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "r.ParseForm: "+err.Error(), http.StatusInternalServerError)
			return
		}

		if got, want := r.Form.Get("grant_type"), "password"; got != want {
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprintf(w, "grant_type = %q, want %q", got, want)
			return
		}

		if gotUsername, gotPassword := r.Form.Get("username"), r.Form.Get("password"); gotUsername != username || gotPassword != password {
			w.WriteHeader(http.StatusUnauthorized)
			fmt.Fprintf(w, "username is %q, want %q", gotUsername, username)
			fmt.Fprintf(w, "password is %q, want %q", gotPassword, password)
			return
		}

		w.Header().Set("Content-Type", "application/x-www-form-urlencoded")
		fmt.Fprint(w, url.Values{
			"access_token": {token},
			"token_type":   {"bearer"},
			"expires_in":   {"1800"},
		}.Encode())
	})
	mux.HandleFunc("/api/v4/projects", func(w http.ResponseWriter, r *http.Request) {
		if got, want := r.Header.Get("Authorization"), "Bearer "+token; got != want {
			w.WriteHeader(http.StatusUnauthorized)
			fmt.Fprintf(w, "Authorization = %q, want %q", got, want)
			return
		}

		fmt.Fprint(w, "[]")
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(w, "Unexpected %s request to %s", r.Method, r.URL.String())
	})

	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	client, err := NewBasicAuthClient(username, password,
		WithBaseURL(server.URL),
		WithHTTPClient(server.Client()),
	)
	require.NoError(t, err)

	projects, resp, err := client.Projects.ListProjects(&ListProjectsOptions{})
	require.NoError(t, err)

	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, []*Project{}, projects)
}

func TestNewAuthSourceClient(t *testing.T) {
	t.Parallel()

	token := &oauth2.Token{
		AccessToken: "0123456789abcdefg",
	}
	ts := oauth2.StaticTokenSource(token)

	handler := func(w http.ResponseWriter, r *http.Request) {
		if got, want := r.Header.Get("Authorization"), "Bearer 0123456789abcdefg"; got != want {
			w.WriteHeader(http.StatusUnauthorized)
			fmt.Fprintf(w, "Authorization = %q, want %q", got, want)
			return
		}

		fmt.Fprint(w, "[]")
	}

	server := httptest.NewServer(http.HandlerFunc(handler))
	t.Cleanup(server.Close)

	client, err := NewAuthSourceClient(OAuthTokenSource{ts},
		WithBaseURL(server.URL),
		WithHTTPClient(server.Client()),
	)
	require.NoError(t, err)

	projects, resp, err := client.Projects.ListProjects(&ListProjectsOptions{})
	require.NoError(t, err)

	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, []*Project{}, projects)
}

func TestNewAuthSourceClient_Unauthenticated(t *testing.T) {
	t.Parallel()

	handler := func(w http.ResponseWriter, r *http.Request) {
		av := r.Header.Get("Authorization")
		pv := r.Header.Get(AccessTokenHeaderName)
		jv := r.Header.Get(JobTokenHeaderName)

		if av != "" || pv != "" || jv != "" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		fmt.Fprint(w, "[]")
	}

	server := httptest.NewServer(http.HandlerFunc(handler))
	t.Cleanup(server.Close)

	client, err := NewAuthSourceClient(Unauthenticated{},
		WithBaseURL(server.URL),
		WithHTTPClient(server.Client()),
	)
	require.NoError(t, err)

	projects, resp, err := client.Projects.ListProjects(&ListProjectsOptions{})
	require.NoError(t, err)

	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, []*Project{}, projects)
}

func TestHasStatusCode(t *testing.T) {
	t.Parallel()

	// GIVEN
	tests := []struct {
		name          string
		err           error
		hasStatusCode int
		expect        bool
	}{
		{
			name:          "error is nil",
			err:           nil,
			hasStatusCode: http.StatusOK,
			expect:        false,
		},
		{
			name:          "error is not a ErrorResponse",
			err:           errors.New("dummy"),
			hasStatusCode: http.StatusOK,
			expect:        false,
		},
		{
			name:          "error is a ErrorResponse, but has no http.Response",
			err:           &ErrorResponse{},
			hasStatusCode: http.StatusOK,
			expect:        false,
		},
		{
			name:          "error has different status code",
			err:           &ErrorResponse{StatusCode: http.StatusBadRequest, Response: &http.Response{StatusCode: http.StatusBadRequest}},
			hasStatusCode: http.StatusOK,
			expect:        false,
		},
		{
			name:          "error has expected status code",
			err:           &ErrorResponse{StatusCode: http.StatusOK, Response: &http.Response{StatusCode: http.StatusOK}},
			hasStatusCode: http.StatusOK,
			expect:        true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// WHEN
			actual := HasStatusCode(tt.err, tt.hasStatusCode)

			// THEN
			assert.Equal(t, tt.expect, actual)
		})
	}
}

func TestStatusCode(t *testing.T) {
	t.Parallel()

	// GIVEN
	tests := []struct {
		name   string
		err    error
		expect int
	}{
		{
			name:   "error is nil",
			err:    nil,
			expect: 0,
		},
		{
			name:   "error is not a ErrorResponse",
			err:    errors.New("dummy"),
			expect: 0,
		},
		{
			name:   "error is a ErrorResponse without status code",
			err:    &ErrorResponse{},
			expect: 0,
		},
		{
			name:   "error is a ErrorResponse with status code",
			err:    &ErrorResponse{StatusCode: http.StatusServiceUnavailable, Response: &http.Response{StatusCode: http.StatusServiceUnavailable}},
			expect: http.StatusServiceUnavailable,
		},
		{
			name:   "error wraps a ErrorResponse",
			err:    fmt.Errorf("wrapped: %w", &ErrorResponse{StatusCode: http.StatusNotFound, Response: &http.Response{StatusCode: http.StatusNotFound}}),
			expect: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// WHEN
			actual := StatusCode(tt.err)

			// THEN
			assert.Equal(t, tt.expect, actual)
		})
	}
}

func TestNewRequestToURL_disallowedURL(t *testing.T) {
	t.Parallel()

	// GIVEN
	tests := []struct {
		name string
		url  string
	}{
		{
			name: "wrong scheme",
			url:  "http://gitlab.example.com",
		},
		{
			name: "wrong hostname",
			url:  "https://gitlab2.example.com",
		},
		{
			name: "wrong port",
			url:  "https://gitlab.example.com:8080",
		},
	}
	c, err := NewClient("",
		WithBaseURL("https://gitlab.example.com"),
	)
	require.NoError(t, err)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			u, err := url.Parse(tt.url)
			require.NoError(t, err)

			// WHEN
			_, err = c.NewRequestToURL(http.MethodGet, u, nil, nil)
			assert.Error(t, err)
		})
	}
}

func TestNewRequestToURL_allowedURL(t *testing.T) {
	t.Parallel()

	// GIVEN
	tests := []struct {
		url string
	}{
		{
			url: "https://gitlab.example.com",
		},
		{
			url: "https://gitlab.example.com/api/v4",
		},
	}
	c, err := NewClient("",
		WithBaseURL("https://gitlab.example.com"),
	)
	require.NoError(t, err)

	for _, tt := range tests {
		t.Run(tt.url, func(t *testing.T) {
			t.Parallel()

			u, err := url.Parse(tt.url)
			require.NoError(t, err)

			// WHEN
			_, err = c.NewRequestToURL(http.MethodGet, u, nil, nil)
			assert.NoError(t, err)
		})
	}
}

func TestNewRequest_NilOptionsPointer_Post_SendsNull(t *testing.T) {
	t.Parallel()

	// GIVEN a client, and options that are a nil pointer to an options
	// struct, which is not equal to nil once held in an any
	c, err := NewClient("", WithBaseURL("https://gitlab.example.com"))
	require.NoError(t, err)
	var opt *CreateProjectOptions

	// WHEN building a POST request, whose options would be its body
	req, err := c.NewRequest(http.MethodPost, "projects", opt, nil)
	require.NoError(t, err)

	// THEN the body is the JSON literal null, a default expected to change
	// in 4.0
	body, err := req.BodyBytes()
	require.NoError(t, err)
	assert.Equal(t, "null", string(body))
	assert.Equal(t, "application/json", req.Header.Get("Content-Type"))
}

func TestNewRequest_NilOptionsPointer_Put_SendsNull(t *testing.T) {
	t.Parallel()

	// GIVEN a client, and options that are a nil pointer to an options
	// struct, which is not equal to nil once held in an any
	c, err := NewClient("", WithBaseURL("https://gitlab.example.com"))
	require.NoError(t, err)
	var opt *CreateProjectOptions

	// WHEN building a PUT request, whose options would be its body
	req, err := c.NewRequest(http.MethodPut, "projects", opt, nil)
	require.NoError(t, err)

	// THEN the body is the JSON literal null, a default expected to change
	// in 4.0
	body, err := req.BodyBytes()
	require.NoError(t, err)
	assert.Equal(t, "null", string(body))
	assert.Equal(t, "application/json", req.Header.Get("Content-Type"))
}

func TestNewRequest_NilOptionsPointer_Patch_SendsNull(t *testing.T) {
	t.Parallel()

	// GIVEN a client, and options that are a nil pointer to an options
	// struct, which is not equal to nil once held in an any
	c, err := NewClient("", WithBaseURL("https://gitlab.example.com"))
	require.NoError(t, err)
	var opt *CreateProjectOptions

	// WHEN building a PATCH request, whose options would be its body
	req, err := c.NewRequest(http.MethodPatch, "projects", opt, nil)
	require.NoError(t, err)

	// THEN the body is the JSON literal null, a default expected to change
	// in 4.0
	body, err := req.BodyBytes()
	require.NoError(t, err)
	assert.Equal(t, "null", string(body))
	assert.Equal(t, "application/json", req.Header.Get("Content-Type"))
}

func TestNewRequest_NilOptionsPointer_Post_NilOptionsOmitted_SendsNoBody(t *testing.T) {
	t.Parallel()

	// GIVEN a client built with WithNilOptionsOmitted, and options that are
	// a nil pointer to an options struct
	c, err := NewClient("", WithBaseURL("https://gitlab.example.com"), WithNilOptionsOmitted())
	require.NoError(t, err)
	var opt *CreateProjectOptions

	// WHEN building a POST request, whose options would be its body
	req, err := c.NewRequest(http.MethodPost, "projects", opt, nil)
	require.NoError(t, err)

	// THEN the body is empty, as it is for an untyped nil
	body, err := req.BodyBytes()
	require.NoError(t, err)
	assert.Empty(t, body)
	assert.Equal(t, "application/json", req.Header.Get("Content-Type"))
}

func TestNewRequest_NilOptionsPointer_Put_NilOptionsOmitted_SendsNoBody(t *testing.T) {
	t.Parallel()

	// GIVEN a client built with WithNilOptionsOmitted, and options that are
	// a nil pointer to an options struct
	c, err := NewClient("", WithBaseURL("https://gitlab.example.com"), WithNilOptionsOmitted())
	require.NoError(t, err)
	var opt *CreateProjectOptions

	// WHEN building a PUT request, whose options would be its body
	req, err := c.NewRequest(http.MethodPut, "projects", opt, nil)
	require.NoError(t, err)

	// THEN the body is empty, as it is for an untyped nil
	body, err := req.BodyBytes()
	require.NoError(t, err)
	assert.Empty(t, body)
	assert.Equal(t, "application/json", req.Header.Get("Content-Type"))
}

func TestNewRequest_NilOptionsPointer_Patch_NilOptionsOmitted_SendsNoBody(t *testing.T) {
	t.Parallel()

	// GIVEN a client built with WithNilOptionsOmitted, and options that are
	// a nil pointer to an options struct
	c, err := NewClient("", WithBaseURL("https://gitlab.example.com"), WithNilOptionsOmitted())
	require.NoError(t, err)
	var opt *CreateProjectOptions

	// WHEN building a PATCH request, whose options would be its body
	req, err := c.NewRequest(http.MethodPatch, "projects", opt, nil)
	require.NoError(t, err)

	// THEN the body is empty, as it is for an untyped nil
	body, err := req.BodyBytes()
	require.NoError(t, err)
	assert.Empty(t, body)
	assert.Equal(t, "application/json", req.Header.Get("Content-Type"))
}

func TestNewRequestToURL_NilOptionsPointer_Get_ClearsQuery(t *testing.T) {
	t.Parallel()

	// GIVEN a client, a URL that already carries a query, and options that
	// are a nil pointer to an options struct
	c, err := NewClient("", WithBaseURL("https://gitlab.example.com"))
	require.NoError(t, err)
	u, err := url.Parse("https://gitlab.example.com/api/v4/projects?page=2")
	require.NoError(t, err)
	var opt *ListProjectsOptions

	// WHEN building a GET request, whose options would be its query
	req, err := c.NewRequestToURL(http.MethodGet, u, opt, nil)
	require.NoError(t, err)

	// THEN the query is replaced with an empty one, a default expected to
	// change in 4.0
	assert.Empty(t, req.URL.RawQuery)
}

func TestNewRequestToURL_NilOptionsPointer_Get_NilOptionsOmitted_KeepsQuery(t *testing.T) {
	t.Parallel()

	// GIVEN a client built with WithNilOptionsOmitted, a URL that already
	// carries a query, and options that are a nil pointer to an options struct
	c, err := NewClient("", WithBaseURL("https://gitlab.example.com"), WithNilOptionsOmitted())
	require.NoError(t, err)
	u, err := url.Parse("https://gitlab.example.com/api/v4/projects?page=2")
	require.NoError(t, err)
	var opt *ListProjectsOptions

	// WHEN building a GET request, whose options would be its query
	req, err := c.NewRequestToURL(http.MethodGet, u, opt, nil)
	require.NoError(t, err)

	// THEN the query is kept, as it is for an untyped nil
	assert.Equal(t, "page=2", req.URL.RawQuery)
}

func TestNewRequestToURL_NilOptionsOmitted_UntypedNil_SendsNoBody(t *testing.T) {
	t.Parallel()

	// GIVEN a client built with WithNilOptionsOmitted, and a URL that
	// already carries a query
	c, err := NewClient("", WithBaseURL("https://gitlab.example.com"), WithNilOptionsOmitted())
	require.NoError(t, err)
	u, err := url.Parse("https://gitlab.example.com/api/v4/projects?page=2")
	require.NoError(t, err)

	// WHEN building a POST request with untyped nil options
	req, err := c.NewRequestToURL(http.MethodPost, u, nil, nil)
	require.NoError(t, err)

	// THEN there is no body and the query is kept, as without the option
	body, err := req.BodyBytes()
	require.NoError(t, err)
	assert.Empty(t, body)
	assert.Equal(t, "page=2", req.URL.RawQuery)
}

func TestNewRequestToURL_NilOptionsOmitted_Options_SentAsBody(t *testing.T) {
	t.Parallel()

	// GIVEN a client built with WithNilOptionsOmitted, and a URL that
	// already carries a query
	c, err := NewClient("", WithBaseURL("https://gitlab.example.com"), WithNilOptionsOmitted())
	require.NoError(t, err)
	u, err := url.Parse("https://gitlab.example.com/api/v4/projects?page=2")
	require.NoError(t, err)
	opt := &CancelJobOptions{Force: new(true)}

	// WHEN building a POST request with options that are not a nil pointer
	req, err := c.NewRequestToURL(http.MethodPost, u, opt, nil)
	require.NoError(t, err)

	// THEN the options are still sent as the body, as without the option
	body, err := req.BodyBytes()
	require.NoError(t, err)
	assert.Equal(t, `{"force":true}`, string(body))
	assert.Equal(t, "page=2", req.URL.RawQuery)
}

func TestNewRequestToURL_NilOptionsOmitted_Options_SentAsQuery(t *testing.T) {
	t.Parallel()

	// GIVEN a client built with WithNilOptionsOmitted, and a URL that
	// already carries a query
	c, err := NewClient("", WithBaseURL("https://gitlab.example.com"), WithNilOptionsOmitted())
	require.NoError(t, err)
	u, err := url.Parse("https://gitlab.example.com/api/v4/projects?page=2")
	require.NoError(t, err)
	opt := &ListProjectsOptions{ListOptions: ListOptions{Page: 3}}

	// WHEN building a GET request with options that are not a nil pointer
	req, err := c.NewRequestToURL(http.MethodGet, u, opt, nil)
	require.NoError(t, err)

	// THEN the options are still sent as the query, as without the option
	body, err := req.BodyBytes()
	require.NoError(t, err)
	assert.Empty(t, body)
	assert.Equal(t, "page=3", req.URL.RawQuery)
}

func TestClient_CookieJar(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("/api/v4/user", func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("test-cookie")
		assert.NoError(t, err)

		assert.Equal(t, "yummy", cookie.Value)

		http.SetCookie(w, &http.Cookie{
			Name:  "test-session-cookie",
			Value: "another-yummy",
			Path:  "/",
		})
		w.WriteHeader(http.StatusOK)
		fmt.Fprintln(w, `{}`)
	})

	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	jar, err := cookiejar.New(nil)
	require.NoError(t, err)

	u, err := url.Parse(server.URL)
	require.NoError(t, err)
	jar.SetCookies(u, []*http.Cookie{
		{
			Name:  "test-cookie",
			Value: "yummy",
			Path:  "/",
		},
	})

	client, err := NewClient("", WithBaseURL(server.URL), WithHTTPClient(server.Client()), WithCookieJar(jar))
	require.NoError(t, err)

	_, resp, err := client.Users.CurrentUser()
	require.NoError(t, err)

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	cookiesInJar := client.HTTPClient().Jar.Cookies(u)
	cookieMap := make(map[string]string, len(cookiesInJar))
	for _, c := range cookiesInJar {
		cookieMap[c.Name] = c.Value
	}
	assert.Equal(t, "another-yummy", cookieMap["test-session-cookie"])
}

func TestWithInterceptor(t *testing.T) {
	t.Parallel()

	t.Run("when nil interceptor has been passed, then it will result in an error", func(t *testing.T) {
		t.Parallel()

		_, err := NewClient("", WithInterceptor(nil))
		require.Error(t, err)
	})

	t.Run("when interceptor option is provided, then it is used in the client as part of the http round tripping of the transportation", func(t *testing.T) {
		t.Parallel()

		client, err := NewClient("",
			WithInterceptor(func(next http.RoundTripper) http.RoundTripper {
				assert.NotNil(t, next, "it was expected that the next middleware is not empty, most likely being the default transport in worse case scenario")
				return StubRoundTripper(func(r *http.Request) (*http.Response, error) {
					return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader("{}"))}, nil
				})
			}),
		)
		require.NoError(t, err)

		_, resp, err := client.Users.CurrentUser()
		require.NoError(t, err)

		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})

	t.Run("enables request manipulation", func(t *testing.T) {
		t.Parallel()

		client, err := NewClient("",
			WithInterceptor(func(next http.RoundTripper) http.RoundTripper {
				assert.NotNil(t, next, "it was expected that the next middleware is not empty, most likely being the default transport in worse case scenario")
				return StubRoundTripper(func(r *http.Request) (*http.Response, error) {
					assert.Equal(t, "foo", r.Header.Get("X-Foo"))
					respHeaders := http.Header{}
					respHeaders.Set("X-Bar", "bar")
					return &http.Response{
						StatusCode: http.StatusOK,
						Body:       io.NopCloser(strings.NewReader("{}")),
						Header:     respHeaders,
					}, nil
				})
			}),
		)
		require.NoError(t, err)

		_, resp, err := client.Users.CurrentUser(func(r *retryablehttp.Request) error {
			r.Request.Header.Set("X-Foo", "foo")
			return nil
		})
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		assert.Equal(t, "bar", resp.Header.Get("X-Bar"))
	})

	t.Run("ordering aligned to how interceptors are provided, as this makes it easier to read a option setup", func(t *testing.T) {
		t.Parallel()

		var ordering []int64
		client, err := NewClient("",
			WithInterceptor(func(next http.RoundTripper) http.RoundTripper {
				assert.NotNil(t, next)
				return StubRoundTripper(func(r *http.Request) (*http.Response, error) {
					ordering = append(ordering, 1)
					return next.RoundTrip(r)
				})
			}),
			WithInterceptor(func(next http.RoundTripper) http.RoundTripper {
				assert.NotNil(t, next)
				return StubRoundTripper(func(r *http.Request) (*http.Response, error) {
					ordering = append(ordering, 2)
					return next.RoundTrip(r)
				})
			}),
			WithInterceptor(func(next http.RoundTripper) http.RoundTripper {
				assert.NotNil(t, next)
				return StubRoundTripper(func(r *http.Request) (*http.Response, error) {
					ordering = append(ordering, 3)
					return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader("{}"))}, nil
				})
			}),
		)
		require.NoError(t, err)

		_, _, _ = client.Users.CurrentUser()
		assert.Equal(t, []int64{1, 2, 3}, ordering)
	})

	t.Run("e2e", func(t *testing.T) {
		t.Parallel()

		const endpoint = "/api/v4/user"

		mux := http.NewServeMux()
		mux.HandleFunc(endpoint, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("X-Foo", "bar")
			w.WriteHeader(http.StatusOK)
			fmt.Fprintln(w, `{}`)
		})

		server := httptest.NewServer(mux)
		t.Cleanup(server.Close)

		client, err := NewClient("",
			WithBaseURL(server.URL),
			WithHTTPClient(server.Client()),
			WithInterceptor(func(next http.RoundTripper) http.RoundTripper {
				return StubRoundTripper(func(r *http.Request) (*http.Response, error) {
					assert.Contains(t, r.URL.Path, endpoint)
					resp, err := next.RoundTrip(r)
					if err == nil {
						assert.Equal(t, "bar", resp.Header.Get("X-Foo"))
					}
					return resp, err
				})
			}))

		require.NoError(t, err)

		_, resp, err := client.Users.CurrentUser()
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})
}

type StubRoundTripper func(r *http.Request) (*http.Response, error)

func (fn StubRoundTripper) RoundTrip(r *http.Request) (*http.Response, error) {
	return fn(r)
}

func TestClient_DefaultRetryPolicy_RetryOnStatusCodes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		statusCode    int
		expectedRetry bool
		expectedError bool
	}{
		// We can't write an invalid status code. See RetryOnZeroStatusCode test
		// {
		// 	statusCode:    0,
		// 	expectedRetry: true,
		// },
		{
			statusCode:    http.StatusOK,
			expectedRetry: false,
			expectedError: false,
		},
		{
			statusCode:    http.StatusNotImplemented,
			expectedRetry: false,
			expectedError: true,
		},
		{
			statusCode:    http.StatusBadRequest,
			expectedRetry: false,
			expectedError: true,
		},
		{
			statusCode:    http.StatusTooManyRequests,
			expectedRetry: true,
			expectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(strconv.Itoa(tt.statusCode), func(t *testing.T) {
			t.Parallel()

			// GIVEN
			retries := 0
			mux := http.NewServeMux()
			mux.HandleFunc("/api/v4/user", func(w http.ResponseWriter, r *http.Request) {
				retries++

				w.WriteHeader(tt.statusCode)
				w.Write([]byte(`{}`))
			})
			server := httptest.NewServer(mux)
			t.Cleanup(server.Close)

			client, err := NewClient(
				"",
				WithBaseURL(server.URL),
				WithHTTPClient(server.Client()),
				WithCustomRetryMax(1),
			)
			require.NoError(t, err)

			// WHEN
			_, resp, err := client.Users.CurrentUser()

			// THEN
			if tt.expectedError {
				require.Error(t, err)
				assert.True(t, HasStatusCode(err, tt.statusCode))
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.statusCode, resp.StatusCode)
			}

			if tt.expectedRetry {
				assert.Equal(t, 2, retries, "Expected 2 retries, got %d", retries)
			} else {
				assert.Equal(t, 1, retries, "Didn't expect a retry to happen, but endpoint counter indicates that the request has been retried")
			}
		})
	}
}

func TestClient_DefaultRetryPolicy_RetryOnIdempotentRequests_ByMethod(t *testing.T) {
	t.Parallel()

	tests := []struct {
		method string
		// expectedRetry is the default; expectedRetryOnlyIdempotent applies
		// with the WithOnlyIdempotentRetries option.
		expectedRetry               bool
		expectedRetryOnlyIdempotent bool
	}{
		{method: http.MethodGet, expectedRetry: true, expectedRetryOnlyIdempotent: true},
		{method: http.MethodHead, expectedRetry: true, expectedRetryOnlyIdempotent: true},
		{method: http.MethodOptions, expectedRetry: true, expectedRetryOnlyIdempotent: true},
		{method: http.MethodTrace, expectedRetry: true, expectedRetryOnlyIdempotent: true},
		{method: http.MethodConnect, expectedRetry: true, expectedRetryOnlyIdempotent: false},
		{method: http.MethodPut, expectedRetry: false, expectedRetryOnlyIdempotent: true},
		{method: http.MethodDelete, expectedRetry: false, expectedRetryOnlyIdempotent: true},
		{method: "QUERY", expectedRetry: false, expectedRetryOnlyIdempotent: true},
		{method: http.MethodPost, expectedRetry: false, expectedRetryOnlyIdempotent: false},
		{method: http.MethodPatch, expectedRetry: false, expectedRetryOnlyIdempotent: false},
	}

	for _, tt := range tests {
		for name, opts := range map[string][]ClientOptionFunc{
			"default":         {WithCustomRetryMax(1)},
			"only idempotent": {WithCustomRetryMax(1), WithOnlyIdempotentRetries()},
		} {
			t.Run(tt.method+" "+name, func(t *testing.T) {
				t.Parallel()

				// GIVEN
				client, err := NewClient("", opts...)
				require.NoError(t, err)

				expectedRetry := tt.expectedRetry
				if name == "only idempotent" {
					expectedRetry = tt.expectedRetryOnlyIdempotent
				}

				// WHEN
				retry, err := client.retryHTTPCheck(t.Context(), &http.Response{Request: &http.Request{Method: tt.method}}, errors.New("dummy"))

				// THEN
				assert.Equal(t, expectedRetry, retry)
				assert.NoError(t, err)
			})
		}
	}
}

// TestClient_DefaultRetryPolicy_RetryOn5xxStatus_ByMethod verifies a 5xx is
// retried for any method by default, while with WithOnlyIdempotentRetries it
// is only retried for safe or idempotent methods, so a POST is not duplicated.
func TestClient_DefaultRetryPolicy_RetryOn5xxStatus_ByMethod(t *testing.T) {
	t.Parallel()

	tests := []struct {
		method string
		// expectedRetryOnlyIdempotent applies with the
		// WithOnlyIdempotentRetries option; the default is always to retry.
		expectedRetryOnlyIdempotent bool
	}{
		{method: http.MethodGet, expectedRetryOnlyIdempotent: true},
		{method: http.MethodHead, expectedRetryOnlyIdempotent: true},
		{method: http.MethodOptions, expectedRetryOnlyIdempotent: true},
		{method: http.MethodTrace, expectedRetryOnlyIdempotent: true},
		{method: http.MethodPut, expectedRetryOnlyIdempotent: true},
		{method: http.MethodDelete, expectedRetryOnlyIdempotent: true},
		{method: "QUERY", expectedRetryOnlyIdempotent: true},
		{method: http.MethodPost, expectedRetryOnlyIdempotent: false},
		{method: http.MethodPatch, expectedRetryOnlyIdempotent: false},
		{method: http.MethodConnect, expectedRetryOnlyIdempotent: false},
	}

	for _, tt := range tests {
		for name, opts := range map[string][]ClientOptionFunc{
			"default":         {WithCustomRetryMax(1)},
			"only idempotent": {WithCustomRetryMax(1), WithOnlyIdempotentRetries()},
		} {
			t.Run(tt.method+" "+name, func(t *testing.T) {
				t.Parallel()

				// GIVEN
				client, err := NewClient("", opts...)
				require.NoError(t, err)

				expectedRetry := true
				if name == "only idempotent" {
					expectedRetry = tt.expectedRetryOnlyIdempotent
				}

				resp := &http.Response{
					StatusCode: http.StatusInternalServerError,
					Request:    &http.Request{Method: tt.method},
				}

				// WHEN
				retry, err := client.retryHTTPCheck(t.Context(), resp, nil)

				// THEN
				assert.Equal(t, expectedRetry, retry)
				assert.NoError(t, err)
			})
		}
	}
}

// TestClient_DefaultRetryPolicy_RetryOnTooManyRequests_AnyMethod verifies a
// 429 is retried for any method, even with WithOnlyIdempotentRetries; a
// rate-limited request is rejected before the server processes it, so a retry
// cannot duplicate a side effect.
func TestClient_DefaultRetryPolicy_RetryOnTooManyRequests_AnyMethod(t *testing.T) {
	t.Parallel()

	for _, method := range []string{http.MethodGet, http.MethodPost, http.MethodPatch} {
		t.Run(method, func(t *testing.T) {
			t.Parallel()

			// GIVEN
			client, err := NewClient("", WithCustomRetryMax(1), WithOnlyIdempotentRetries())
			require.NoError(t, err)

			resp := &http.Response{
				StatusCode: http.StatusTooManyRequests,
				Request:    &http.Request{Method: method},
			}

			// WHEN
			retry, err := client.retryHTTPCheck(t.Context(), resp, nil)

			// THEN
			assert.True(t, retry)
			assert.NoError(t, err)
		})
	}
}

func TestClient_DefaultRetryPolicy_RetryAfterOverMaxIsNotRetried(t *testing.T) {
	t.Parallel()

	// GIVEN a client with WithRetryAfterMax of a minute and a 429 with a
	// Retry-After of ten minutes and no Ratelimit-Reset
	client, err := NewClient("", WithRetryAfterMax(time.Minute))
	require.NoError(t, err)

	resp := &http.Response{
		StatusCode: http.StatusTooManyRequests,
		Header:     http.Header{"Retry-After": []string{"600"}},
	}

	// WHEN
	retry, err := client.retryHTTPCheck(t.Context(), resp, nil)

	// THEN the 429 is not retried
	assert.False(t, retry)
	assert.NoError(t, err)
}

func TestClient_DefaultRetryPolicy_RetryAfterAtMaxIsRetried(t *testing.T) {
	t.Parallel()

	// GIVEN a client with WithRetryAfterMax of a minute and a 429 with a
	// Retry-After of a minute
	client, err := NewClient("", WithRetryAfterMax(time.Minute))
	require.NoError(t, err)

	resp := &http.Response{
		StatusCode: http.StatusTooManyRequests,
		Header:     http.Header{"Retry-After": []string{"60"}},
	}

	// WHEN
	retry, err := client.retryHTTPCheck(t.Context(), resp, nil)

	// THEN the 429 is retried
	assert.True(t, retry)
	assert.NoError(t, err)
}

func TestClient_DefaultRetryPolicy_RetryAfterOverMaxAsHTTPDateIsNotRetried(t *testing.T) {
	t.Parallel()

	// GIVEN a client with WithRetryAfterMax of a minute and a 429 with a
	// Retry-After date an hour away
	client, err := NewClient("", WithRetryAfterMax(time.Minute))
	require.NoError(t, err)

	resp := &http.Response{
		StatusCode: http.StatusTooManyRequests,
		Header:     http.Header{"Retry-After": []string{time.Now().Add(time.Hour).UTC().Format(http.TimeFormat)}},
	}

	// WHEN
	retry, err := client.retryHTTPCheck(t.Context(), resp, nil)

	// THEN the 429 is not retried
	assert.False(t, retry)
	assert.NoError(t, err)
}

func TestClient_DefaultRetryPolicy_RetryAfterTooLargeForDurationIsNotRetried(t *testing.T) {
	t.Parallel()

	tests := map[string]string{
		"seconds over the longest duration": "99999999999",
		"seconds over the largest int64":    "99999999999999999999",
		"date over the longest duration":    "Fri, 31 Dec 9999 23:59:59 GMT",
	}

	for name, retryAfter := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			// GIVEN a client with WithRetryAfterMax of a minute and a 429
			// with a Retry-After too large for a duration
			client, err := NewClient("", WithRetryAfterMax(time.Minute))
			require.NoError(t, err)

			resp := &http.Response{
				StatusCode: http.StatusTooManyRequests,
				Header:     http.Header{"Retry-After": []string{retryAfter}},
			}

			// WHEN
			retry, err := client.retryHTTPCheck(t.Context(), resp, nil)

			// THEN the 429 is not retried
			assert.False(t, retry)
			assert.NoError(t, err)
		})
	}
}

func TestClient_DefaultRetryPolicy_RetryAfterMaxIgnoredWithRatelimitReset(t *testing.T) {
	t.Parallel()

	// GIVEN a client with WithRetryAfterMax of a minute and a 429 with a
	// Retry-After of ten minutes and a Ratelimit-Reset, which takes
	// precedence over Retry-After
	client, err := NewClient("", WithRetryAfterMax(time.Minute))
	require.NoError(t, err)

	resp := &http.Response{
		StatusCode: http.StatusTooManyRequests,
		Header: http.Header{
			"Retry-After":     []string{"600"},
			"Ratelimit-Reset": []string{strconv.FormatInt(time.Now().Add(10*time.Minute).Unix(), 10)},
		},
	}

	// WHEN
	retry, err := client.retryHTTPCheck(t.Context(), resp, nil)

	// THEN the 429 is retried
	assert.True(t, retry)
	assert.NoError(t, err)
}

func TestClient_DefaultRetryPolicy_RetryAfterMaxIgnoresUnparsableRetryAfter(t *testing.T) {
	t.Parallel()

	// GIVEN a client with WithRetryAfterMax of zero and a 429 with a
	// Retry-After the client cannot parse
	client, err := NewClient("", WithRetryAfterMax(0))
	require.NoError(t, err)

	resp := &http.Response{
		StatusCode: http.StatusTooManyRequests,
		Header:     http.Header{"Retry-After": []string{"soon"}},
	}

	// WHEN
	retry, err := client.retryHTTPCheck(t.Context(), resp, nil)

	// THEN the 429 is retried
	assert.True(t, retry)
	assert.NoError(t, err)
}

func TestClient_DefaultRetryPolicy_RetryAfterMaxZeroDoesNotRetryAnyRetryAfter(t *testing.T) {
	t.Parallel()

	// GIVEN a client with WithRetryAfterMax of zero and a 429 with a
	// Retry-After of one second
	client, err := NewClient("", WithRetryAfterMax(0))
	require.NoError(t, err)

	resp := &http.Response{
		StatusCode: http.StatusTooManyRequests,
		Header:     http.Header{"Retry-After": []string{"1"}},
	}

	// WHEN
	retry, err := client.retryHTTPCheck(t.Context(), resp, nil)

	// THEN the 429 is not retried
	assert.False(t, retry)
	assert.NoError(t, err)
}

func TestClient_DefaultRetryPolicy_RetryAfterNotCappedByDefault(t *testing.T) {
	t.Parallel()

	// GIVEN a client without WithRetryAfterMax and a 429 with a Retry-After
	// of a day
	client, err := NewClient("")
	require.NoError(t, err)

	resp := &http.Response{
		StatusCode: http.StatusTooManyRequests,
		Header:     http.Header{"Retry-After": []string{"86400"}},
	}

	// WHEN
	retry, err := client.retryHTTPCheck(t.Context(), resp, nil)

	// THEN the 429 is retried
	assert.True(t, retry)
	assert.NoError(t, err)
}

func TestRetryAfterMax_IgnoredWithRequestRetry(t *testing.T) {
	t.Parallel()

	// GIVEN a server that answers the first request with a 429 carrying a
	// Retry-After of a second and the next with a 200, and a client with
	// WithRetryAfterMax of zero
	var calls atomic.Int32
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v4/projects/1", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		if calls.Add(1) == 1 {
			w.Header().Set("Retry-After", "1")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		fmt.Fprint(w, `{"id":1}`)
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	client, err := NewClient("", WithBaseURL(server.URL), WithRetryAfterMax(0))
	require.NoError(t, err)

	// WHEN the request sets its own retry check with WithRequestRetry
	project, _, err := client.Projects.GetProject(1, nil,
		WithRequestRetry(retryablehttp.DefaultRetryPolicy))

	// THEN the 429 is retried and the request succeeds
	require.NoError(t, err)
	assert.Equal(t, int64(1), project.ID)
	assert.Equal(t, int32(2), calls.Load())
}

func TestRetryAfterMax_ReturnsThe429WithoutWaiting(t *testing.T) {
	t.Parallel()

	// GIVEN a server that answers every request with a 429 carrying a
	// Retry-After of a minute, and a client with WithRetryAfterBackoff and
	// WithRetryAfterMax of ten seconds
	var calls atomic.Int32
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v4/projects/1", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		calls.Add(1)
		w.Header().Set("Retry-After", "60")
		w.WriteHeader(http.StatusTooManyRequests)
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	client, err := NewClient("",
		WithBaseURL(server.URL),
		WithRetryAfterBackoff(),
		WithRetryAfterMax(10*time.Second),
	)
	require.NoError(t, err)

	// WHEN
	start := time.Now()
	_, resp, err := client.Projects.GetProject(1, nil)
	duration := time.Since(start)

	// THEN the caller got the 429 back from the first request, without a
	// retry or a wait
	var errResp *ErrorResponse
	require.ErrorAs(t, err, &errResp)
	require.NotNil(t, resp)
	assert.Equal(t, http.StatusTooManyRequests, resp.StatusCode)
	assert.Equal(t, int32(1), calls.Load())
	assert.Less(t, duration, 5*time.Second)
}

// TestClient_DefaultRetryPolicy_RetryOnZeroStatusCode tests retry for status code 0
//
// We test for this bogus status code because of AWS ALB, see:
// https://docs.aws.amazon.com/elasticloadbalancing/latest/application/load-balancer-troubleshooting.html#response-code-000
func TestClient_DefaultRetryPolicy_RetryOnZeroStatusCode(t *testing.T) {
	t.Parallel()

	// GIVEN
	client, err := NewClient(
		"",
	)
	require.NoError(t, err)

	// WHEN
	retry, err := client.retryHTTPCheck(t.Context(), &http.Response{StatusCode: 0}, nil)

	// THEN
	assert.True(t, retry)
	assert.NoError(t, err)
}

func TestClient_DefaultRetryPolicy_RetryOnNetworkErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		err           error
		expectedRetry bool
	}{
		{
			name:          "DNS error - NXDOMAIN should not retry",
			err:           &net.DNSError{Err: "no such host", IsNotFound: true},
			expectedRetry: false,
		},
		{
			name:          "DNS error - temporary DNS error should retry",
			err:           &net.DNSError{Err: "temporary failure", IsTimeout: true},
			expectedRetry: true,
		},
		{
			name:          "DNS error - other DNS error should retry",
			err:           &net.DNSError{Err: "server failure"},
			expectedRetry: true,
		},
		{
			name:          "OpError - temporary error should retry",
			err:           &net.OpError{Op: "read", Net: "tcp", Err: &mockTemporaryError{temporary: true}},
			expectedRetry: true,
		},
		{
			name:          "OpError - dial operation should retry",
			err:           &net.OpError{Op: "dial", Net: "tcp", Err: errors.New("connection failed")},
			expectedRetry: true,
		},
		{
			name:          "OpError - non-temporary, non-dial should not retry",
			err:           &net.OpError{Op: "write", Net: "tcp", Err: errors.New("broken pipe")},
			expectedRetry: false,
		},
		{
			name:          "URL error - connection refused should retry",
			err:           &url.Error{Op: "Get", URL: "http://example.com", Err: errors.New("connection refused")},
			expectedRetry: true,
		},
		{
			name:          "URL error - other URL error should not retry",
			err:           &url.Error{Op: "Get", URL: "http://example.com", Err: errors.New("other error")},
			expectedRetry: false,
		},
		{
			name:          "TLS handshake timeout should retry",
			err:           &mockTLSHandshakeError{msg: "net/http: TLS handshake timeout"},
			expectedRetry: true,
		},
		{
			name:          "Other TLS error should not retry",
			err:           &mockTLSHandshakeError{msg: "tls: bad certificate"},
			expectedRetry: false,
		},
		{
			name:          "Unknown error should not retry (conservative)",
			err:           errors.New("unknown network error"),
			expectedRetry: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// GIVEN
			client, err := NewClient("")
			require.NoError(t, err)

			// Create a mock response with POST method (non-idempotent) to test error-specific logic
			// For idempotent methods like GET, the retry logic returns true immediately for any error
			resp := &http.Response{
				Request: &http.Request{Method: http.MethodPost},
			}

			// WHEN
			retry, err := client.retryHTTPCheck(t.Context(), resp, tt.err)

			// THEN
			assert.Equal(t, tt.expectedRetry, retry, "Expected retry=%v for error: %v", tt.expectedRetry, tt.err)
			if tt.expectedRetry {
				assert.NoError(t, err)
			}
		})
	}
}

func TestClient_DefaultRetryPolicy_ContextCancellation(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		ctx  func() context.Context
	}{
		{
			name: "context canceled",
			ctx: func() context.Context {
				ctx, cancel := context.WithCancel(t.Context())
				cancel()
				return ctx
			},
		},
		{
			name: "context deadline exceeded",
			ctx: func() context.Context {
				ctx, cancel := context.WithDeadline(t.Context(), time.Now().Add(-time.Hour))
				defer cancel()
				return ctx
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// GIVEN
			client, err := NewClient("")
			require.NoError(t, err)

			ctx := tt.ctx()

			// WHEN
			retry, err := client.retryHTTPCheck(ctx, nil, errors.New("some error"))

			// THEN
			assert.False(t, retry)
			assert.Equal(t, ctx.Err(), err)
		})
	}
}

func TestClient_DefaultRetryPolicy_RetriesDisabled(t *testing.T) {
	t.Parallel()

	// GIVEN
	client, err := NewClient("", WithCustomRetryMax(0))
	require.NoError(t, err)

	// Manually disable retries to test this specific path
	client.disableRetries = true

	// WHEN
	retry, err := client.retryHTTPCheck(t.Context(), nil, errors.New("some error"))

	// THEN
	assert.False(t, retry)
	assert.NoError(t, err)
}

// mockTemporaryError implements a temporary error for testing
type mockTemporaryError struct {
	temporary bool
}

func (e *mockTemporaryError) Error() string {
	return "mock temporary error"
}

func (e *mockTemporaryError) Temporary() bool {
	return e.temporary
}

// mockTLSHandshakeError implements an error that looks like a TLS handshake error
type mockTLSHandshakeError struct {
	msg string
}

func (e *mockTLSHandshakeError) Error() string {
	return e.msg
}

func (e *mockTLSHandshakeError) Timeout() bool {
	return strings.Contains(e.msg, "timeout")
}

func (e *mockTLSHandshakeError) Temporary() bool {
	return strings.Contains(e.msg, "timeout")
}

func TestParseID(t *testing.T) {
	t.Parallel()

	// GIVEN a set of inputs
	tests := []struct {
		name     string
		input    any
		expected string
		wantErr  bool
	}{
		{
			name:     "int type",
			input:    42,
			expected: "42",
			wantErr:  false,
		},
		{
			name:     "int64 type",
			input:    int64(15),
			expected: "15",
			wantErr:  false,
		},
		{
			name:     "string type",
			input:    "test-id",
			expected: "test-id",
			wantErr:  false,
		},
		{
			name:     "invalid type",
			input:    3.14,
			expected: "",
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// WHEN parseID is called with the input
			result, err := parseID(tt.input)

			// THEN it should return the expected result
			if tt.wantErr {
				assert.Error(t, err)
				assert.Empty(t, result)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expected, result)
			}
		})
	}
}

func TestSetBaseURL(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		input       string
		wantBaseURL string
	}{
		{
			name:        "valid HTTPS URL",
			input:       "https://gitlab.com",
			wantBaseURL: "https://gitlab.com/api/v4/",
		},
		{
			name:        "valid URL with custom path and port",
			input:       "https://git.company.com:8443/gitlab",
			wantBaseURL: "https://git.company.com:8443/gitlab/api/v4/",
		},
		{
			name:        "URL with trailing slash",
			input:       "https://gitlab.com/",
			wantBaseURL: "https://gitlab.com/api/v4/",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			c := &Client{}
			err := c.setBaseURL(tt.input)

			require.NoError(t, err)
			require.NotNil(t, c.baseURL)
			assert.Equal(t, tt.wantBaseURL, c.baseURL.String())
		})
	}
}

func TestSetBaseURL_ValidationWarnings(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		input       string
		expectError bool
	}{
		{
			name:        "empty URL logs warning but continues",
			input:       "",
			expectError: false,
		},
		{
			name:        "missing scheme logs warning but continues",
			input:       "gitlab.com",
			expectError: false,
		},
		{
			name:        "wrong scheme logs warning but continues",
			input:       "git://gitlab.com",
			expectError: false,
		},
		{
			name:        "unparseable URL returns error",
			input:       "://invalid",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			c := &Client{
				urlWarningLogger: slog.New(slog.DiscardHandler),
			}

			err := c.setBaseURL(tt.input)

			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestClientDo_bodyReader(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN: An endpoint that returns test content
	expectedContent := []byte("test response body content")
	mux.HandleFunc("/api/v4/test", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		w.Write(expectedContent)
	})

	// WHEN: We make a request using bodyReader
	req, err := client.NewRequest(http.MethodGet, "test", nil, nil)
	require.NoError(t, err)

	reader := &bodyReader{}
	resp, err := client.Do(req, reader)

	// THEN: The request should succeed
	require.NoError(t, err)
	require.NotNil(t, resp)
	require.NotNil(t, reader.ReadCloser)

	// AND: We should be able to read the content from the reader
	gotContent, err := io.ReadAll(reader)
	require.NoError(t, err)
	assert.Equal(t, expectedContent, gotContent)

	// AND: We are responsible for closing the reader
	err = reader.Close()
	assert.NoError(t, err)
}

func TestClientDo_bodyReaderWithError(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN: An endpoint that returns an error
	mux.HandleFunc("/api/v4/test", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		w.WriteHeader(http.StatusNotFound)
		mustWriteErrorResponse(t, w, errors.New("not found"))
	})

	// WHEN: We make a request using bodyReader that results in an error
	req, err := client.NewRequest(http.MethodGet, "test", nil, nil)
	require.NoError(t, err)

	reader := &bodyReader{}
	resp, err := client.Do(req, reader)

	// THEN: We should get an error
	require.Error(t, err)
	require.NotNil(t, resp)

	// AND: The body should have been closed by Client.Do (error path)
	// We verify this by checking that the ReadCloser was not set
	assert.Nil(t, reader.ReadCloser)
}
