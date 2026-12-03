package gitlab

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"os"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRepositorySubmodulesService_UpdateSubmodule(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/13083/repository/submodules/app%2Fproject", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		fmt.Fprintf(w, `
			{
			  "id": "6104942438c14ec7bd21c6cd5bd995272b3faff6",
			  "short_id": "6104942438c",
			  "title": "Update my submodule",
			  "author_name": "popdabubbles",
			  "author_email": "noty@gmail.com",
			  "committer_name": "Will",
			  "committer_email": "noty@gmail.com",
			  "message": "Update my submodule",
			  "parent_ids": [
			    "ae1d9fb46aa2b07ee9836d49862ec4e2c46fbbba"
			  ],
			  "trailers": {
			    "Signed-off-by": "Jane Doe <jane@example.com>"
			  },
			  "extended_trailers": {
			    "Signed-off-by": [
			      "John Doe <john@example.com>",
			      "Jane Doe <jane@example.com>"
			    ]
			  },
			  "web_url": "https://gitlab.example.com/group/project/-/commit/6104942438c14ec7bd21c6cd5bd995272b3faff6",
			  "status": "running",
			  "project_id": 13083,
			  "last_pipeline": {
			    "id": 8,
			    "iid": 3,
			    "project_id": 13083,
			    "status": "running",
			    "source": "push",
			    "ref": "main",
			    "sha": "6104942438c14ec7bd21c6cd5bd995272b3faff6",
			    "web_url": "https://gitlab.example.com/group/project/-/pipelines/8"
			  }
			}
		`)
	})

	want := &SubmoduleCommit{
		ID:             "6104942438c14ec7bd21c6cd5bd995272b3faff6",
		ShortID:        "6104942438c",
		Title:          "Update my submodule",
		AuthorName:     "popdabubbles",
		AuthorEmail:    "noty@gmail.com",
		CommitterName:  "Will",
		CommitterEmail: "noty@gmail.com",
		Message:        "Update my submodule",
		ParentIDs:      []string{"ae1d9fb46aa2b07ee9836d49862ec4e2c46fbbba"},
		Trailers:       map[string]string{"Signed-off-by": "Jane Doe <jane@example.com>"},
		ExtendedTrailers: map[string][]string{
			"Signed-off-by": {"John Doe <john@example.com>", "Jane Doe <jane@example.com>"},
		},
		ExtendedTrailerValues: map[string][]string{
			"Signed-off-by": {"John Doe <john@example.com>", "Jane Doe <jane@example.com>"},
		},
		WebURL:    "https://gitlab.example.com/group/project/-/commit/6104942438c14ec7bd21c6cd5bd995272b3faff6",
		Status:    new(Running),
		ProjectID: 13083,
		LastPipeline: &PipelineInfo{
			ID:        8,
			IID:       3,
			ProjectID: 13083,
			Status:    "running",
			Source:    "push",
			Ref:       "main",
			SHA:       "6104942438c14ec7bd21c6cd5bd995272b3faff6",
			WebURL:    "https://gitlab.example.com/group/project/-/pipelines/8",
		},
	}

	sc, resp, err := client.RepositorySubmodules.UpdateSubmodule(13083, "app/project", nil)
	require.NoError(t, err)
	require.NotNil(t, resp)
	require.Equal(t, want, sc)
}

func TestRepositorySubmodulesService_UpdateSubmodule_GitLabAnswer(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN the answer GitLab EE 19.5.3 sent to an update whose commit
	// message carries trailers: the endpoint reads the commit without them,
	// so it sends extended_trailers as an empty object
	mux.HandleFunc("/api/v4/projects/2/repository/submodules/lib", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		mustWriteHTTPResponse(t, w, "testdata/update_submodule.json")
	})

	// WHEN the submodule is updated
	sc, resp, err := client.RepositorySubmodules.UpdateSubmodule(2, "lib", &UpdateSubmoduleOptions{
		Branch:    new("main"),
		CommitSHA: new("0ff1005e3bc0c73c0802bb66332796232ea8d87d"),
	})

	// THEN extended_trailers decodes into both fields
	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.Equal(t, "1e4a447b55902b2a3912e2266f33ec933fb5aa1a", sc.ID)
	assert.Equal(t, map[string][]string{}, sc.ExtendedTrailers)
	assert.Equal(t, map[string][]string{}, sc.ExtendedTrailerValues)
}

func TestSubmoduleCommit_JSONRoundTrip_GitLabAnswer(t *testing.T) {
	t.Parallel()

	// GIVEN the answer GitLab EE 19.5.3 sent to a submodule update, whose
	// extended_trailers is an empty object
	answer, err := os.ReadFile("testdata/update_submodule.json")
	require.NoError(t, err)

	// WHEN it is decoded
	var decoded SubmoduleCommit
	require.NoError(t, json.Unmarshal(answer, &decoded))

	// THEN both fields hold the empty object
	assert.Equal(t, map[string][]string{}, decoded.ExtendedTrailers)
	assert.Equal(t, map[string][]string{}, decoded.ExtendedTrailerValues)

	// WHEN it is encoded
	encoded, err := json.Marshal(decoded)
	require.NoError(t, err)

	// THEN it has the keys it had before ExtendedTrailers existed, with
	// extended_trailers once
	var keys map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(encoded, &keys))
	assert.ElementsMatch(t, []string{
		"id", "short_id", "title", "author_name", "author_email",
		"committer_name", "committer_email", "created_at", "message",
		"parent_ids", "committed_date", "authored_date", "trailers",
		"extended_trailers", "web_url", "status", "project_id",
		"last_pipeline",
	}, slices.Collect(maps.Keys(keys)))

	// WHEN the encoded commit is decoded and encoded again
	var again SubmoduleCommit
	require.NoError(t, json.Unmarshal(encoded, &again))
	reencoded, err := json.Marshal(again)
	require.NoError(t, err)

	// THEN both fields and the bytes are the same as the first time
	assert.Equal(t, decoded.ExtendedTrailers, again.ExtendedTrailers)
	assert.Equal(t, decoded.ExtendedTrailerValues, again.ExtendedTrailerValues)
	assert.Equal(t, string(encoded), string(reencoded))
}

func TestSubmoduleCommit_JSONRoundTrip_TrailerWithTwoValues(t *testing.T) {
	t.Parallel()

	// GIVEN a commit whose extended_trailers has a trailer with two values
	data := []byte(`{"id": "6104942438c14ec7bd21c6cd5bd995272b3faff6", "extended_trailers": {"Signed-off-by": ["John Doe <john@example.com>", "Jane Doe <jane@example.com>"]}}`)

	// WHEN it is decoded
	var decoded SubmoduleCommit
	require.NoError(t, json.Unmarshal(data, &decoded))

	// THEN both fields hold both values
	want := map[string][]string{
		"Signed-off-by": {"John Doe <john@example.com>", "Jane Doe <jane@example.com>"},
	}
	assert.Equal(t, want, decoded.ExtendedTrailers)
	assert.Equal(t, want, decoded.ExtendedTrailerValues)

	// WHEN it is encoded
	encoded, err := json.Marshal(decoded)
	require.NoError(t, err)

	// THEN it has the keys it had before ExtendedTrailers existed, with
	// extended_trailers once
	var keys map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(encoded, &keys))
	assert.ElementsMatch(t, []string{
		"id", "short_id", "title", "author_name", "author_email",
		"committer_name", "committer_email", "created_at", "message",
		"parent_ids", "committed_date", "authored_date", "trailers",
		"extended_trailers", "web_url", "status", "project_id",
		"last_pipeline",
	}, slices.Collect(maps.Keys(keys)))

	// WHEN the encoded commit is decoded and encoded again
	var again SubmoduleCommit
	require.NoError(t, json.Unmarshal(encoded, &again))
	reencoded, err := json.Marshal(again)
	require.NoError(t, err)

	// THEN both fields and the bytes are the same as the first time
	assert.Equal(t, decoded.ExtendedTrailers, again.ExtendedTrailers)
	assert.Equal(t, decoded.ExtendedTrailerValues, again.ExtendedTrailerValues)
	assert.Equal(t, string(encoded), string(reencoded))
}

func TestSubmoduleCommit_JSONRoundTrip_NullExtendedTrailers(t *testing.T) {
	t.Parallel()

	// GIVEN a commit whose extended_trailers is null
	data := []byte(`{"id": "6104942438c14ec7bd21c6cd5bd995272b3faff6", "extended_trailers": null}`)

	// WHEN it is decoded
	var decoded SubmoduleCommit
	require.NoError(t, json.Unmarshal(data, &decoded))

	// THEN both fields are nil
	assert.Nil(t, decoded.ExtendedTrailers)
	assert.Nil(t, decoded.ExtendedTrailerValues)

	// WHEN it is encoded
	encoded, err := json.Marshal(decoded)
	require.NoError(t, err)

	// THEN it has the keys it had before ExtendedTrailers existed, with
	// extended_trailers once
	var keys map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(encoded, &keys))
	assert.ElementsMatch(t, []string{
		"id", "short_id", "title", "author_name", "author_email",
		"committer_name", "committer_email", "created_at", "message",
		"parent_ids", "committed_date", "authored_date", "trailers",
		"extended_trailers", "web_url", "status", "project_id",
		"last_pipeline",
	}, slices.Collect(maps.Keys(keys)))

	// WHEN the encoded commit is decoded and encoded again
	var again SubmoduleCommit
	require.NoError(t, json.Unmarshal(encoded, &again))
	reencoded, err := json.Marshal(again)
	require.NoError(t, err)

	// THEN both fields and the bytes are the same as the first time
	assert.Equal(t, decoded.ExtendedTrailers, again.ExtendedTrailers)
	assert.Equal(t, decoded.ExtendedTrailerValues, again.ExtendedTrailerValues)
	assert.Equal(t, string(encoded), string(reencoded))
}

func TestSubmoduleCommit_JSONRoundTrip_NoExtendedTrailers(t *testing.T) {
	t.Parallel()

	// GIVEN a commit without extended_trailers
	data := []byte(`{"id": "6104942438c14ec7bd21c6cd5bd995272b3faff6"}`)

	// WHEN it is decoded
	var decoded SubmoduleCommit
	require.NoError(t, json.Unmarshal(data, &decoded))

	// THEN both fields are nil
	assert.Nil(t, decoded.ExtendedTrailers)
	assert.Nil(t, decoded.ExtendedTrailerValues)

	// WHEN it is encoded
	encoded, err := json.Marshal(decoded)
	require.NoError(t, err)

	// THEN it has the keys it had before ExtendedTrailers existed, with
	// extended_trailers once
	var keys map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(encoded, &keys))
	assert.ElementsMatch(t, []string{
		"id", "short_id", "title", "author_name", "author_email",
		"committer_name", "committer_email", "created_at", "message",
		"parent_ids", "committed_date", "authored_date", "trailers",
		"extended_trailers", "web_url", "status", "project_id",
		"last_pipeline",
	}, slices.Collect(maps.Keys(keys)))

	// WHEN the encoded commit is decoded and encoded again
	var again SubmoduleCommit
	require.NoError(t, json.Unmarshal(encoded, &again))
	reencoded, err := json.Marshal(again)
	require.NoError(t, err)

	// THEN both fields and the bytes are the same as the first time
	assert.Equal(t, decoded.ExtendedTrailers, again.ExtendedTrailers)
	assert.Equal(t, decoded.ExtendedTrailerValues, again.ExtendedTrailerValues)
	assert.Equal(t, string(encoded), string(reencoded))
}

func TestSubmoduleCommit_UnmarshalJSON_WrongTypeInExtendedTrailers(t *testing.T) {
	t.Parallel()

	// GIVEN a trailer value that is a string instead of a list
	data := []byte(`{"extended_trailers": {"Signed-off-by": "Jane Doe <jane@example.com>"}}`)

	// WHEN it is decoded
	var sc SubmoduleCommit
	err := json.Unmarshal(data, &sc)

	// THEN it fails, and as encoding/json decodes what it can before the
	// first error, both fields hold the trailer without its value, as
	// ExtendedTrailerValues alone did before
	require.Error(t, err)
	want := map[string][]string{"Signed-off-by": nil}
	assert.Equal(t, want, sc.ExtendedTrailerValues)
	assert.Equal(t, want, sc.ExtendedTrailers)
}

func TestSubmoduleCommit_UnmarshalJSON_WrongTypeInAnotherField(t *testing.T) {
	t.Parallel()

	// GIVEN a project_id that is a string instead of a number, beside a
	// valid extended_trailers
	data := []byte(`{"project_id": "13083", "extended_trailers": {"Signed-off-by": ["Jane Doe <jane@example.com>"]}}`)

	// WHEN it is decoded
	var sc SubmoduleCommit
	err := json.Unmarshal(data, &sc)

	// THEN it fails, and as encoding/json decodes what it can before the
	// first error, both fields still hold the trailer and its value, as
	// ExtendedTrailerValues alone did before
	require.Error(t, err)
	want := map[string][]string{"Signed-off-by": {"Jane Doe <jane@example.com>"}}
	assert.Equal(t, want, sc.ExtendedTrailerValues)
	assert.Equal(t, want, sc.ExtendedTrailers)
}
