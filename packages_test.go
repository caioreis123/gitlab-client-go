package gitlab

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestPackagesService_ListProjectPackages(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/3/packages", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprintf(w, `
			[
			  {
				"id": 3,
				"name": "Hello/0.1@mycompany/stable",
				"conan_package_name": "Hello",
				"version": "0.1",
				"package_type": "conan",
				"last_downloaded_at": "2023-01-04T20:00:00.000Z",
				"creator_id": 57,
				"_links": {
				  "web_path": "/foo/bar/-/packages/3",
				  "delete_api_path": "https://gitlab.example.com/api/v4/projects/1/packages/3"
				},
				"pipeline": {
				  "id": 123,
				  "status": "pending",
				  "ref": "new-pipeline",
				  "sha": "a91957a858320c0e17f3a0eca7cfacbff50ea29a",
				  "web_url": "https://example.com/foo/bar/pipelines/123",
				  "created_at": "2023-01-04T20:00:00.000Z",
				  "updated_at": "2023-01-04T20:00:00.000Z",
				  "user": {
				    "name": "Administrator",
				    "avatar_url": "https://www.gravatar.com/avatar/admin"
				  }
				},
				"pipelines": [{
				  "id": 456,
				  "status": "completed",
				  "ref": "other-pipeline",
				  "sha": "asdf",
				  "web_url": "https://example.com/foo/bar/pipelines/456",
				  "created_at": "2024-01-04T20:00:00.000Z",
				  "updated_at": "2024-01-04T20:00:00.000Z",
				  "user": {
				    "name": "Maintainer",
				    "avatar_url": "https://www.gravatar.com/avatar/maintainer"
				  }
				}],
				"tags": [
					{
						"id": 1,
						"package_id": 37,
						"name": "Some Label",
						"created_at": "2023-01-04T20:00:00.000Z",
						"updated_at": "2023-01-04T20:00:00.000Z"
					}
				]
			  }
			]
		`)
	})

	timestamp := time.Date(2023, time.January, 4, 20, 0, 0, 0, time.UTC)
	pipelinesTimestamp := time.Date(2024, time.January, 4, 20, 0, 0, 0, time.UTC)
	want := []*Package{{
		ID:               3,
		Name:             "Hello/0.1@mycompany/stable",
		ConanPackageName: "Hello",
		Version:          "0.1",
		PackageType:      "conan",
		LastDownloadedAt: &timestamp,
		CreatorID:        57,
		Links: &PackageLinks{
			WebPath:       "/foo/bar/-/packages/3",
			DeleteAPIPath: "https://gitlab.example.com/api/v4/projects/1/packages/3",
		},
		Pipeline: &PackagePipeline{
			ID:        123,
			Status:    "pending",
			Ref:       "new-pipeline",
			SHA:       "a91957a858320c0e17f3a0eca7cfacbff50ea29a",
			WebURL:    "https://example.com/foo/bar/pipelines/123",
			CreatedAt: &timestamp,
			UpdatedAt: &timestamp,
			User: &BasicUser{
				Name:      "Administrator",
				AvatarURL: "https://www.gravatar.com/avatar/admin",
			},
		},
		Pipelines: []*PackagePipeline{{
			ID:        456,
			Status:    "completed",
			Ref:       "other-pipeline",
			SHA:       "asdf",
			WebURL:    "https://example.com/foo/bar/pipelines/456",
			CreatedAt: &pipelinesTimestamp,
			UpdatedAt: &pipelinesTimestamp,
			User: &BasicUser{
				Name:      "Maintainer",
				AvatarURL: "https://www.gravatar.com/avatar/maintainer",
			},
		}},
		Tags: []PackageTag{
			{
				ID:        1,
				PackageID: 37,
				Name:      "Some Label",
				CreatedAt: &timestamp,
				UpdatedAt: &timestamp,
			},
		},
	}}

	ps, resp, err := client.Packages.ListProjectPackages(3, nil)
	require.NoError(t, err)
	require.NotNil(t, resp)
	require.Equal(t, want, ps)

	ps, resp, err = client.Packages.ListProjectPackages(3.01, nil)
	require.ErrorIs(t, err, ErrInvalidIDType)
	require.Nil(t, resp)
	require.Nil(t, ps)

	ps, resp, err = client.Packages.ListProjectPackages(3, nil, errorOption)
	require.ErrorIs(t, err, errRequestOptionFunc)
	require.Nil(t, resp)
	require.Nil(t, ps)

	ps, resp, err = client.Packages.ListProjectPackages(5, nil)
	require.Error(t, err)
	require.Nil(t, ps)
	require.Equal(t, http.StatusNotFound, resp.StatusCode)
}

func TestPackagesService_GetProjectPackage(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/3/packages/1", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprintf(w, `
			{
			  "id": 1,
			  "name": "com/mycompany/my-app",
			  "version": "1.0-SNAPSHOT",
			  "package_type": "maven",
			  "status": "default",
			  "created_at": "2023-01-04T20:00:00.000Z",
			  "creator_id": 57,
			  "versions": [
				{
				  "id": 2,
				  "version": "2.0-SNAPSHOT",
				  "created_at": "2023-01-04T20:00:00.000Z",
				  "tags": [
					{
					  "id": 1,
					  "package_id": 2,
					  "name": "Some Label",
					  "created_at": "2023-01-04T20:00:00.000Z",
					  "updated_at": "2023-01-04T20:00:00.000Z"
					}
				  ],
				  "pipeline": {
					"id": 234,
					"status": "pending",
					"ref": "new-pipeline",
					"sha": "a91957a858320c0e17f3a0eca7cfacbff50ea29a",
					"web_url": "https://example.com/foo/bar/pipelines/58",
					"created_at": "2023-01-04T20:00:00.000Z",
					"updated_at": "2023-01-04T20:00:00.000Z",
					"user": {
					  "name": "Administrator",
					  "avatar_url": "https://www.gravatar.com/avatar/admin"
					}
				  }
				}
			  ]
			}
		`)
	})

	timestamp := time.Date(2023, time.January, 4, 20, 0, 0, 0, time.UTC)
	want := &Package{
		ID:          1,
		Name:        "com/mycompany/my-app",
		Version:     "1.0-SNAPSHOT",
		PackageType: "maven",
		Status:      "default",
		CreatedAt:   &timestamp,
		CreatorID:   57,
		Versions: []*PackageVersion{{
			ID:        2,
			Version:   "2.0-SNAPSHOT",
			CreatedAt: &timestamp,
			Tags: []PackageTag{{
				ID:        1,
				PackageID: 2,
				Name:      "Some Label",
				CreatedAt: &timestamp,
				UpdatedAt: &timestamp,
			}},
			Pipeline: &PackagePipeline{
				ID:        234,
				Status:    "pending",
				Ref:       "new-pipeline",
				SHA:       "a91957a858320c0e17f3a0eca7cfacbff50ea29a",
				WebURL:    "https://example.com/foo/bar/pipelines/58",
				CreatedAt: &timestamp,
				UpdatedAt: &timestamp,
				User: &BasicUser{
					Name:      "Administrator",
					AvatarURL: "https://www.gravatar.com/avatar/admin",
				},
			},
		}},
	}

	p, resp, err := client.Packages.GetProjectPackage(3, 1)
	require.NoError(t, err)
	require.NotNil(t, resp)
	require.Equal(t, want, p)

	p, resp, err = client.Packages.GetProjectPackage(3.01, 1)
	require.ErrorIs(t, err, ErrInvalidIDType)
	require.Nil(t, resp)
	require.Nil(t, p)

	p, resp, err = client.Packages.GetProjectPackage(3, 1, errorOption)
	require.ErrorIs(t, err, errRequestOptionFunc)
	require.Nil(t, resp)
	require.Nil(t, p)
}

func TestPackagesService_ListPackageFiles(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/3/packages/4/package_files", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprintf(w, `
			[
			  {
				"id": 25,
				"package_id": 4,
				"file_name": "my-app-1.5-20181107.152550-1.jar",
				"size": 2421,
				"file_md5": "58e6a45a629910c6ff99145a688971ac",
				"file_sha1": "ebd193463d3915d7e22219f52740056dfd26cbfe",
				"file_sha256": "a903393463d3915d7e22219f52740056dfd26cbfeff321b"
			  }
			]
		`)
	})

	want := []*PackageFile{{
		ID:         25,
		PackageID:  4,
		FileName:   "my-app-1.5-20181107.152550-1.jar",
		Size:       2421,
		FileMD5:    "58e6a45a629910c6ff99145a688971ac",
		FileSHA1:   "ebd193463d3915d7e22219f52740056dfd26cbfe",
		FileSHA256: "a903393463d3915d7e22219f52740056dfd26cbfeff321b",
	}}

	ps, resp, err := client.Packages.ListPackageFiles(3, 4, nil)
	require.NoError(t, err)
	require.NotNil(t, resp)
	require.Equal(t, want, ps)

	ps, resp, err = client.Packages.ListPackageFiles(3.01, 4, nil)
	require.ErrorIs(t, err, ErrInvalidIDType)
	require.Nil(t, resp)
	require.Nil(t, ps)

	ps, resp, err = client.Packages.ListPackageFiles(3, 4, nil, errorOption)
	require.ErrorIs(t, err, errRequestOptionFunc)
	require.Nil(t, resp)
	require.Nil(t, ps)

	ps, resp, err = client.Packages.ListPackageFiles(5, 4, nil)
	require.Error(t, err)
	require.Nil(t, ps)
	require.Equal(t, http.StatusNotFound, resp.StatusCode)
}

func TestPackagesService_DeleteProjectPackage(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/3/packages/4", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodDelete)
	})

	resp, err := client.Packages.DeleteProjectPackage(3, 4, nil)
	require.NoError(t, err)
	require.NotNil(t, resp)

	resp, err = client.Packages.DeleteProjectPackage(3.01, 4, nil)
	require.ErrorIs(t, err, ErrInvalidIDType)
	require.Nil(t, resp)

	resp, err = client.Packages.DeleteProjectPackage(3, 4, nil, errorOption)
	require.ErrorIs(t, err, errRequestOptionFunc)
	require.Nil(t, resp)

	resp, err = client.Packages.DeleteProjectPackage(5, 4, nil)
	require.Error(t, err)
	require.Equal(t, http.StatusNotFound, resp.StatusCode)
}

func TestPackagesService_ListGroupPackages(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups/3/packages", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprintf(w, `
            [
              {
                "id": 3,
                "name": "Hello/0.1@mycompany/stable",
                "project_id": 42,
                "project_path": "mycompany/project",
                "version": "0.1",
                "package_type": "conan"
              }
            ]
        `)
	})

	want := []*GroupPackage{{
		Package: Package{
			ID:          3,
			Name:        "Hello/0.1@mycompany/stable",
			Version:     "0.1",
			PackageType: "conan",
		},
		ProjectID:   42,
		ProjectPath: "mycompany/project",
	}}

	ps, resp, err := client.Packages.ListGroupPackages(3, nil)
	require.NoError(t, err)
	require.NotNil(t, resp)
	require.Equal(t, want, ps)
}

func TestPackagesService_DeletePackageFile(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/3/packages/4/package_files/5", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodDelete)
	})

	resp, err := client.Packages.DeletePackageFile(3, 4, 5, nil)
	require.NoError(t, err)
	require.NotNil(t, resp)
}

func TestPackagesService_ListGroupPackages_packageVersion(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/groups/3/packages", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testParam(t, r, "package_version", "0.1")
		testParam(t, r, "include_versionless", "false")
		mustWriteJSONResponse(t, w, []map[string]any{{"id": 3, "version": "0.1"}})
	})

	// GIVEN a version filter
	opt := &ListGroupPackagesOptions{
		PackageVersion:     new("0.1"),
		IncludeVersionless: new(false),
	}

	// WHEN listing group packages
	ps, resp, err := client.Packages.ListGroupPackages(3, opt)

	// THEN package_version is sent
	require.NoError(t, err)
	require.NotNil(t, resp)
	require.Len(t, ps, 1)
	require.Equal(t, "0.1", ps[0].Version)
}
