package gitlab

import (
	"io"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	placeholderReassignmentsFilename = "placeholder_reassignments_for_group_2_1741253695.csv"
	placeholderReassignmentsCSV      = "Source host,Import type\nhttp://gitlab.example,gitlab_migration\n"
)

func TestGroupPlaceholderReassignments_DownloadPendingReassignments(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	want, err := os.ReadFile("testdata/placeholder_reassignments.csv")
	require.NoError(t, err)

	// GIVEN a server returning the pending reassignments CSV
	mux.HandleFunc("/api/v4/groups/2/placeholder_reassignments", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		mustWriteHTTPResponse(t, w, "testdata/placeholder_reassignments.csv")
	})

	// WHEN downloading the pending reassignments
	body, resp, err := client.GroupPlaceholderReassignments.DownloadPendingReassignments(2)

	// THEN the raw CSV is returned
	require.NoError(t, err)
	defer body.Close()
	require.NotNil(t, resp)
	got, err := io.ReadAll(body)
	require.NoError(t, err)
	assert.Equal(t, string(want), string(got))
}

func TestGroupPlaceholderReassignments_DownloadPendingReassignments_PathEncodedGroup(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a server expecting the URL-encoded group path
	mux.HandleFunc("/api/v4/groups/my-group%2Fsub/placeholder_reassignments", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		mustWriteHTTPResponse(t, w, "testdata/placeholder_reassignments.csv")
	})

	// WHEN downloading the pending reassignments by group path
	body, _, err := client.GroupPlaceholderReassignments.DownloadPendingReassignments("my-group/sub")

	// THEN the request succeeds
	require.NoError(t, err)
	require.NoError(t, body.Close())
}

func TestGroupPlaceholderReassignments_DownloadPendingReassignments_InvalidGroupID(t *testing.T) {
	t.Parallel()
	_, client := setup(t)

	// GIVEN an invalid group ID type
	// WHEN downloading the pending reassignments
	body, resp, err := client.GroupPlaceholderReassignments.DownloadPendingReassignments(false)

	// THEN an invalid ID error is returned
	require.ErrorIs(t, err, ErrInvalidIDType)
	assert.Nil(t, resp)
	assert.Nil(t, body)
}

func TestGroupPlaceholderReassignments_DownloadPendingReassignments_RequestOptionError(t *testing.T) {
	t.Parallel()
	_, client := setup(t)

	// GIVEN a request option that fails
	// WHEN downloading the pending reassignments
	body, resp, err := client.GroupPlaceholderReassignments.DownloadPendingReassignments(2, errorOption)

	// THEN the error is returned
	require.ErrorIs(t, err, errRequestOptionFunc)
	assert.Nil(t, resp)
	assert.Nil(t, body)
}

func TestGroupPlaceholderReassignments_DownloadPendingReassignments_NotFound(t *testing.T) {
	t.Parallel()
	_, client := setup(t)

	// GIVEN a group that does not exist
	// WHEN downloading the pending reassignments
	body, resp, err := client.GroupPlaceholderReassignments.DownloadPendingReassignments(404)

	// THEN a 404 error is returned
	require.Error(t, err)
	require.NotNil(t, resp)
	assert.Nil(t, body)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
}

func TestGroupPlaceholderReassignments_ReassignPlaceholders(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a server that accepts a multipart CSV upload
	mux.HandleFunc("/api/v4/groups/2/placeholder_reassignments", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		assert.Contains(t, r.Header.Get("Content-Type"), "multipart/form-data")

		file, header, err := r.FormFile("file")
		if !assert.NoError(t, err) {
			return
		}
		defer file.Close()
		assert.Equal(t, placeholderReassignmentsFilename, header.Filename)
		got, err := io.ReadAll(file)
		assert.NoError(t, err)
		assert.Equal(t, placeholderReassignmentsCSV, string(got))

		mustWriteJSONResponse(t, w, map[string]string{
			"message": "The file is being processed and you will receive an email when completed.",
		})
	})

	// WHEN uploading the reassignments CSV
	got, resp, err := client.GroupPlaceholderReassignments.ReassignPlaceholders(2, strings.NewReader(placeholderReassignmentsCSV), placeholderReassignmentsFilename)

	// THEN the processing message is returned
	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.Equal(t, &PlaceholderReassignmentsResult{
		Message: "The file is being processed and you will receive an email when completed.",
	}, got)
}

func TestGroupPlaceholderReassignments_ReassignPlaceholders_InvalidGroupID(t *testing.T) {
	t.Parallel()
	_, client := setup(t)

	// GIVEN an invalid group ID type
	// WHEN uploading the reassignments CSV
	got, resp, err := client.GroupPlaceholderReassignments.ReassignPlaceholders(false, strings.NewReader(placeholderReassignmentsCSV), placeholderReassignmentsFilename)

	// THEN an invalid ID error is returned
	require.ErrorIs(t, err, ErrInvalidIDType)
	assert.Nil(t, resp)
	assert.Nil(t, got)
}

func TestGroupPlaceholderReassignments_ReassignPlaceholders_RequestOptionError(t *testing.T) {
	t.Parallel()
	_, client := setup(t)

	// GIVEN a request option that fails
	// WHEN uploading the reassignments CSV
	got, resp, err := client.GroupPlaceholderReassignments.ReassignPlaceholders(2, strings.NewReader(placeholderReassignmentsCSV), placeholderReassignmentsFilename, errorOption)

	// THEN the error is returned
	require.ErrorIs(t, err, errRequestOptionFunc)
	assert.Nil(t, resp)
	assert.Nil(t, got)
}

func TestGroupPlaceholderReassignments_ReassignPlaceholders_Unprocessable(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a server that rejects the uploaded file
	mux.HandleFunc("/api/v4/groups/2/placeholder_reassignments", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.WriteHeader(http.StatusUnprocessableEntity)
	})

	// WHEN uploading the reassignments CSV
	got, resp, err := client.GroupPlaceholderReassignments.ReassignPlaceholders(2, strings.NewReader(placeholderReassignmentsCSV), placeholderReassignmentsFilename)

	// THEN a 422 error is returned
	require.Error(t, err)
	require.NotNil(t, resp)
	assert.Nil(t, got)
	assert.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)
}
