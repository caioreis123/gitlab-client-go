//
// Copyright 2021, Sune Keller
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
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPublishPackageFile(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1234/packages/generic/foo/0.1.2/bar-baz.txt", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		fmt.Fprint(w, `
       {
          "message": "201 Created"
       }
    `)
	})

	_, _, err := client.GenericPackages.PublishPackageFile(1234, "foo", "0.1.2", "bar-baz.txt", strings.NewReader("bar = baz"), &PublishPackageFileOptions{})
	require.NoError(t, err)
}

func TestPublishPackageFile_DirectoryStructure(t *testing.T) {
	t.Parallel()
	// GIVEN a package file endpoint for a file name containing a directory structure
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1234/packages/generic/foo/0.1.2/dir/sub.dir/bar-baz.txt", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		fmt.Fprint(w, `
       {
          "message": "201 Created"
       }
    `)
	})

	// WHEN publishing a file with "/" characters in its file name
	_, _, err := client.GenericPackages.PublishPackageFile(1234, "foo", "0.1.2", "dir/sub.dir/bar-baz.txt", strings.NewReader("bar = baz"), &PublishPackageFileOptions{})

	// THEN the "/" characters are kept as path separators and the request succeeds
	require.NoError(t, err)
}

func TestDownloadPackageFile(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1234/packages/generic/foo/0.1.2/bar-baz.txt", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, strings.TrimSpace(`
       bar = baz
    `))
	})

	packageBytes, _, err := client.GenericPackages.DownloadPackageFile(1234, "foo", "0.1.2", "bar-baz.txt")
	require.NoError(t, err)

	want := []byte("bar = baz")
	assert.Equal(t, want, packageBytes)
}

func TestDownloadPackageFile_DirectoryStructure(t *testing.T) {
	t.Parallel()
	// GIVEN a package file endpoint for a file name containing a directory structure
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1234/packages/generic/foo/0.1.2/dir/sub.dir/bar-baz.txt", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, strings.TrimSpace(`
       bar = baz
    `))
	})

	// WHEN downloading a file with "/" characters in its file name
	packageBytes, _, err := client.GenericPackages.DownloadPackageFile(1234, "foo", "0.1.2", "dir/sub.dir/bar-baz.txt")

	// THEN the "/" characters are kept as path separators and the file is returned
	require.NoError(t, err)
	assert.Equal(t, []byte("bar = baz"), packageBytes)
}

func TestFormatPackageURL(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		pid      any
		fileName string
		want     string
		wantErr  bool
	}{
		"plain file name with a project ID": {
			pid:      1234,
			fileName: "bar-baz.txt",
			want:     "projects/1234/packages/generic/foo/0%2E1%2E2/bar-baz%2Etxt",
		},
		"plain file name with a namespaced project path": {
			pid:      "group/sub.group/my-project",
			fileName: "bar-baz.txt",
			want:     "projects/group%2Fsub%2Egroup%2Fmy-project/packages/generic/foo/0%2E1%2E2/bar-baz%2Etxt",
		},
		"file name maintaining a directory structure": {
			pid:      1234,
			fileName: "dir/sub dir/bar-baz.txt",
			want:     "projects/1234/packages/generic/foo/0%2E1%2E2/dir/sub%20dir/bar-baz%2Etxt",
		},
		"file name with a parent directory segment": {
			pid:      1234,
			fileName: "dir/../bar-baz.txt",
			wantErr:  true,
		},
		"file name with a leading separator": {
			pid:      1234,
			fileName: "/bar-baz.txt",
			wantErr:  true,
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			// GIVEN a client
			_, client := setup(t)

			// WHEN formatting the package URL
			url, err := client.GenericPackages.FormatPackageURL(tc.pid, "foo", "0.1.2", tc.fileName)

			// THEN invalid file names are rejected and for valid ones only the
			// file name segments are escaped
			if tc.wantErr {
				require.ErrorIs(t, err, ErrInvalidFileName)
				assert.Empty(t, url)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.want, url)
		})
	}
}

func TestPublishPackageFile_InvalidFileName(t *testing.T) {
	t.Parallel()
	// GIVEN a client
	mux, client := setup(t)
	mux.HandleFunc("/", func(_ http.ResponseWriter, _ *http.Request) {
		assert.Fail(t, "no request should be sent for an invalid file name")
	})

	// WHEN publishing a file whose name contains a parent directory segment
	_, _, err := client.GenericPackages.PublishPackageFile(1234, "foo", "0.1.2", "dir/../bar-baz.txt", strings.NewReader("bar = baz"), &PublishPackageFileOptions{})

	// THEN the file name is rejected before a request is made
	require.ErrorIs(t, err, ErrInvalidFileName)
}

func TestPublishPackageFile_ContentReadError(t *testing.T) {
	t.Parallel()
	// GIVEN a client
	mux, client := setup(t)
	mux.HandleFunc("/", func(_ http.ResponseWriter, _ *http.Request) {
		assert.Fail(t, "no request should be sent when the content cannot be read")
	})
	errRead := errors.New("read failed")

	// WHEN publishing a file whose content reader fails
	_, _, err := client.GenericPackages.PublishPackageFile(1234, "foo", "0.1.2", "bar-baz.txt", iotest.ErrReader(errRead), &PublishPackageFileOptions{})

	// THEN the read error is returned before a request is made
	require.ErrorIs(t, err, errRead)
}

func TestDownloadPackageFile_InvalidFileName(t *testing.T) {
	t.Parallel()
	// GIVEN a client
	mux, client := setup(t)
	mux.HandleFunc("/", func(_ http.ResponseWriter, _ *http.Request) {
		assert.Fail(t, "no request should be sent for an invalid file name")
	})

	// WHEN downloading a file whose name contains a parent directory segment
	_, _, err := client.GenericPackages.DownloadPackageFile(1234, "foo", "0.1.2", "dir/../bar-baz.txt")

	// THEN the file name is rejected before a request is made
	require.ErrorIs(t, err, ErrInvalidFileName)
}
