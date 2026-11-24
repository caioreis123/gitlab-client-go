package gitlab

import (
	"fmt"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDownloadMachineLearningModelPackage(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// Mock out the API request and response
	mux.HandleFunc("/api/v4/projects/1/packages/ml_models/2/files/path/filename", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		// Creating test data JSON files is optional, you can also include the JSON inline.
		fmt.Fprint(w, `fake content`)
	})

	// Call the function being tested
	registry, resp, err := client.ModelRegistry.DownloadMachineLearningModelPackage(1, 2, "path", "filename")

	require.NoError(t, err)
	assert.NotNil(t, resp)

	data, err := io.ReadAll(registry)
	require.NoError(t, err)

	want := []byte("fake content")

	assert.Equal(t, want, data)
}

func TestDownloadMachineLearningModelPackage_Path(t *testing.T) {
	t.Parallel()

	prefix := "/api/v4/projects/group%2Fproj/packages/ml_models/candidate:5/files/"
	tests := []struct {
		name    string
		value   string
		wantURI string
		wantErr error
	}{
		{name: "plain path", value: "path", wantURI: prefix + "path/model.bin"},
		{name: "slash is encoded", value: "dir/sub", wantURI: prefix + "dir%2Fsub/model.bin"},
		{name: "dots inside a name", value: "v1..2", wantURI: prefix + "v1..2/model.bin"},
		{name: "double-dot", value: "..", wantErr: ErrInvalidPathSegment},
		{name: "dot", value: ".", wantErr: ErrInvalidPathSegment},
		{name: "double-dot segments", value: "a/../../b", wantErr: ErrInvalidPathSegment},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// GIVEN a server that records the URI of every request
			client, requestURIs := setupURIRecorder(t, "content")

			// WHEN the value is the path
			_, _, err := client.ModelRegistry.DownloadMachineLearningModelPackage("group/proj", "candidate:5", tt.value, "model.bin")

			// THEN it is sent as wanted, or rejected without a request
			require.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, tt.wantURI, requestURIs())
		})
	}
}

func TestDownloadMachineLearningModelPackage_Filename(t *testing.T) {
	t.Parallel()

	prefix := "/api/v4/projects/group%2Fproj/packages/ml_models/2/files/path/"
	tests := []struct {
		name    string
		value   string
		wantURI string
		wantErr error
	}{
		{name: "file with a dot", value: "model.bin", wantURI: prefix + "model.bin"},
		{name: "space is encoded", value: "my model.bin", wantURI: prefix + "my%20model.bin"},
		{name: "double-dot", value: "..", wantErr: ErrInvalidPathSegment},
		{name: "dot", value: ".", wantErr: ErrInvalidPathSegment},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// GIVEN a server that records the URI of every request
			client, requestURIs := setupURIRecorder(t, "content")

			// WHEN the value is the file name
			_, _, err := client.ModelRegistry.DownloadMachineLearningModelPackage("group/proj", 2, "path", tt.value)

			// THEN it is sent as wanted, or rejected without a request
			require.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, tt.wantURI, requestURIs())
		})
	}
}
