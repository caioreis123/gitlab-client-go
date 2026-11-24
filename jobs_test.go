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
	"fmt"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestListPipelineJobs(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/pipelines/1/jobs", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `[{"id":1},{"id":2}]`)
	})

	jobs, resp, err := client.Jobs.ListPipelineJobs(1, 1, nil)
	assert.NoError(t, err)
	assert.NotNil(t, resp)

	want := []*Job{{ID: 1}, {ID: 2}}
	assert.Equal(t, want, jobs)
}

const pipelineTriggerJobsResponse = `[
  {
    "id": 7,
    "name": "trigger-downstream",
    "stage": "test",
    "status": "running",
    "ref": "main",
    "pipeline": {"id": 6, "project_id": 1, "ref": "main", "status": "running"},
    "downstream_pipeline": {"id": 8, "project_id": 2, "ref": "main", "status": "pending"}
  }
]`

func TestJobsService_ListPipelineTriggerJobs(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a server returning trigger jobs for pipeline 6
	mux.HandleFunc("/api/v4/projects/1/pipelines/6/trigger_jobs", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		assert.Equal(t, []string{"pending", "running"}, r.URL.Query()["scope[]"])
		fmt.Fprint(w, pipelineTriggerJobsResponse)
	})

	// AND a scope filter
	opts := &ListPipelineTriggerJobsOptions{Scope: &[]BuildStateValue{Pending, Running}}

	// WHEN listing the pipeline's trigger jobs
	jobs, resp, err := client.Jobs.ListPipelineTriggerJobs(1, 6, opts)

	// THEN the trigger job and its downstream pipeline are decoded
	require.NoError(t, err)
	require.NotNil(t, resp)
	require.Len(t, jobs, 1)
	assert.Equal(t, int64(7), jobs[0].ID)
	assert.Equal(t, "trigger-downstream", jobs[0].Name)
	assert.Equal(t, int64(6), jobs[0].Pipeline.ID)
	require.NotNil(t, jobs[0].DownstreamPipeline)
	assert.Equal(t, int64(8), jobs[0].DownstreamPipeline.ID)
}

func TestJobsService_ListPipelineTriggerJobs_InvalidProjectID(t *testing.T) {
	t.Parallel()
	_, client := setup(t)

	// GIVEN an invalid project ID type
	// WHEN listing the pipeline's trigger jobs
	jobs, resp, err := client.Jobs.ListPipelineTriggerJobs(false, 6, nil)

	// THEN an invalid ID error is returned
	require.ErrorIs(t, err, ErrInvalidIDType)
	assert.Nil(t, resp)
	assert.Nil(t, jobs)
}

func TestJobsService_ListPipelineTriggerJobs_RequestOptionError(t *testing.T) {
	t.Parallel()
	_, client := setup(t)

	// GIVEN a request option that fails
	// WHEN listing the pipeline's trigger jobs
	jobs, resp, err := client.Jobs.ListPipelineTriggerJobs(1, 6, nil, errorOption)

	// THEN the error is returned
	require.ErrorIs(t, err, errRequestOptionFunc)
	assert.Nil(t, resp)
	assert.Nil(t, jobs)
}

func TestJobsService_ListPipelineTriggerJobs_NotFound(t *testing.T) {
	t.Parallel()
	_, client := setup(t)

	// GIVEN a pipeline that does not exist
	// WHEN listing the pipeline's trigger jobs
	jobs, resp, err := client.Jobs.ListPipelineTriggerJobs(1, 404, nil)

	// THEN a 404 error is returned
	require.Error(t, err)
	require.NotNil(t, resp)
	assert.Nil(t, jobs)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
}

func TestJobsService_ListPipelineBridges(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a server returning bridges for pipeline 6
	mux.HandleFunc("/api/v4/projects/1/pipelines/6/bridges", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		assert.Equal(t, []string{"pending", "running"}, r.URL.Query()["scope[]"])
		fmt.Fprint(w, pipelineTriggerJobsResponse)
	})

	// AND a scope filter
	opts := &ListJobsOptions{Scope: &[]BuildStateValue{Pending, Running}}

	// WHEN listing the pipeline's bridges
	bridges, resp, err := client.Jobs.ListPipelineBridges(1, 6, opts)

	// THEN the bridge and its downstream pipeline are decoded
	require.NoError(t, err)
	require.NotNil(t, resp)
	require.Len(t, bridges, 1)
	assert.Equal(t, int64(7), bridges[0].ID)
	assert.Equal(t, "trigger-downstream", bridges[0].Name)
	assert.Equal(t, int64(6), bridges[0].Pipeline.ID)
	require.NotNil(t, bridges[0].DownstreamPipeline)
	assert.Equal(t, int64(8), bridges[0].DownstreamPipeline.ID)
}

func TestJobsService_ListPipelineBridges_InvalidProjectID(t *testing.T) {
	t.Parallel()
	_, client := setup(t)

	// GIVEN an invalid project ID type
	// WHEN listing the pipeline's bridges
	bridges, resp, err := client.Jobs.ListPipelineBridges(false, 6, nil)

	// THEN an invalid ID error is returned
	require.ErrorIs(t, err, ErrInvalidIDType)
	assert.Nil(t, resp)
	assert.Nil(t, bridges)
}

func TestJobsService_ListPipelineBridges_RequestOptionError(t *testing.T) {
	t.Parallel()
	_, client := setup(t)

	// GIVEN a request option that fails
	// WHEN listing the pipeline's bridges
	bridges, resp, err := client.Jobs.ListPipelineBridges(1, 6, nil, errorOption)

	// THEN the error is returned
	require.ErrorIs(t, err, errRequestOptionFunc)
	assert.Nil(t, resp)
	assert.Nil(t, bridges)
}

func TestJobsService_ListPipelineBridges_NotFound(t *testing.T) {
	t.Parallel()
	_, client := setup(t)

	// GIVEN a pipeline that does not exist
	// WHEN listing the pipeline's bridges
	bridges, resp, err := client.Jobs.ListPipelineBridges(1, 404, nil)

	// THEN a 404 error is returned
	require.Error(t, err)
	require.NotNil(t, resp)
	assert.Nil(t, bridges)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
}

func TestJobsService_ListProjectJobs(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/jobs", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `[
  {
    "commit": {
      "author_email": "admin@example.com",
      "author_name": "Administrator",
      "id": "0ff3ae198f8601a285adcf5c0fff204ee6fba5fd",
      "short_id": "0ff3ae19",
      "title": "Test the CI integration."
    },
    "allow_failure": false,
    "tag_list": [
      "docker runner",
      "ubuntu18"
    ],
    "id": 7,
    "name": "teaspoon",
    "pipeline": {
      "id": 6,
      "project_id": 1,
      "ref": "master",
      "sha": "0ff3ae198f8601a285adcf5c0fff204ee6fba5fd",
      "status": "pending"
    },
    "ref": "master",
    "stage": "test",
    "status": "failed",
	  "failure_reason": "script_failure",
    "tag": false,
    "web_url": "https://example.com/foo/bar/-/jobs/7"
  },
  {
    "commit": {
      "author_email": "admin@example.com",
      "author_name": "Administrator",
      "id": "0ff3ae198f8601a285adcf5c0fff204ee6fba5fd",
      "message": "Test the CI integration.",
      "short_id": "0ff3ae19",
      "title": "Test the CI integration."
    },
    "allow_failure": false,
    "duration": 0.192,
    "tag_list": [
      "docker runner",
      "win10-2004"
    ],
    "id": 6,
    "name": "rspec:other",
    "pipeline": {
      "id": 6,
      "project_id": 1,
      "ref": "master",
      "sha": "0ff3ae198f8601a285adcf5c0fff204ee6fba5fd",
      "status": "pending"
    },
    "ref": "master",
    "runner": null,
    "stage": "test",
    "status": "failed",
    "tag": false,
    "web_url": "https://example.com/foo/bar/-/jobs/6"
  }
]`)
	})

	jobs, resp, err := client.Jobs.ListProjectJobs(1, nil, nil)
	assert.NoError(t, err)
	assert.NotNil(t, resp)

	want := []*Job{
		{
			Commit: &Commit{
				ID:          "0ff3ae198f8601a285adcf5c0fff204ee6fba5fd",
				ShortID:     "0ff3ae19",
				Title:       "Test the CI integration.",
				AuthorName:  "Administrator",
				AuthorEmail: "admin@example.com",
			},
			AllowFailure: false,
			ID:           7,
			Name:         "teaspoon",
			TagList:      []string{"docker runner", "ubuntu18"},
			Pipeline: JobPipeline{
				ID:        6,
				ProjectID: 1,
				Ref:       "master",
				Sha:       "0ff3ae198f8601a285adcf5c0fff204ee6fba5fd",
				Status:    "pending",
			},
			Ref:           "master",
			Stage:         "test",
			Status:        "failed",
			FailureReason: "script_failure",
			Tag:           false,
			WebURL:        "https://example.com/foo/bar/-/jobs/7",
		},
		{
			Commit: &Commit{
				ID:          "0ff3ae198f8601a285adcf5c0fff204ee6fba5fd",
				ShortID:     "0ff3ae19",
				Title:       "Test the CI integration.",
				AuthorName:  "Administrator",
				AuthorEmail: "admin@example.com",
				Message:     "Test the CI integration.",
			},
			AllowFailure: false,
			Duration:     0.192,
			ID:           6,
			Name:         "rspec:other",
			TagList:      []string{"docker runner", "win10-2004"},
			Pipeline: JobPipeline{
				ID:        6,
				ProjectID: 1,
				Ref:       "master",
				Sha:       "0ff3ae198f8601a285adcf5c0fff204ee6fba5fd",
				Status:    "pending",
			},
			Ref:    "master",
			Stage:  "test",
			Status: "failed",
			Tag:    false,
			WebURL: "https://example.com/foo/bar/-/jobs/6",
		},
	}
	assert.Equal(t, want, jobs)
}

func TestGetJobArtifacts(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	wantContent := []byte("This is the artifacts archive")

	// GIVEN a job artifacts endpoint
	mux.HandleFunc("/api/v4/projects/1/jobs/2/artifacts", func(w http.ResponseWriter, r *http.Request) {
		// WHEN the artifacts are requested without options
		testMethod(t, r, http.MethodGet)
		// THEN no file_type parameter is sent, so the server default applies
		assert.False(t, r.URL.Query().Has("file_type"))
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `This is the artifacts archive`)
	})

	reader, resp, err := client.Jobs.GetJobArtifacts(1, 2)
	assert.NoError(t, err)

	// THEN the archive content is returned
	content, err := io.ReadAll(reader)
	assert.NoError(t, err)
	assert.Equal(t, wantContent, content)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestGetJobArtifactsWithOptions(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	wantContent := []byte(`<testsuites/>`)

	// GIVEN a job artifacts endpoint serving a single report file
	mux.HandleFunc("/api/v4/projects/1/jobs/2/artifacts", func(w http.ResponseWriter, r *http.Request) {
		// WHEN the artifacts are requested with a file type
		testMethod(t, r, http.MethodGet)
		// THEN the file_type parameter is sent
		testParam(t, r, "file_type", "junit")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `<testsuites/>`)
	})

	opt := &GetJobArtifactsOptions{FileType: new(ArtifactFileTypeJUnit)}
	reader, resp, err := client.Jobs.GetJobArtifactsWithOptions(1, 2, opt)
	assert.NoError(t, err)

	// THEN the report content is returned
	content, err := io.ReadAll(reader)
	assert.NoError(t, err)
	assert.Equal(t, wantContent, content)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestGetJobArtifactsWithOptions_NilOptions(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	wantContent := []byte("This is the artifacts archive")

	// GIVEN a job artifacts endpoint
	mux.HandleFunc("/api/v4/projects/1/jobs/2/artifacts", func(w http.ResponseWriter, r *http.Request) {
		// WHEN the artifacts are requested with nil options
		testMethod(t, r, http.MethodGet)
		// THEN no file_type parameter is sent
		assert.False(t, r.URL.Query().Has("file_type"))
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `This is the artifacts archive`)
	})

	reader, resp, err := client.Jobs.GetJobArtifactsWithOptions(1, 2, nil)
	assert.NoError(t, err)

	// THEN the archive content is returned
	content, err := io.ReadAll(reader)
	assert.NoError(t, err)
	assert.Equal(t, wantContent, content)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestDownloadArtifactsFile(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	wantContent := []byte("This is the archive content")
	mux.HandleFunc("/api/v4/projects/9/jobs/artifacts/abranch/download", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testParam(t, r, "job", "publish")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `This is the archive content`)
	})

	opt := &DownloadArtifactsFileOptions{Job: new("publish")}
	reader, resp, err := client.Jobs.DownloadArtifactsFile(9, "abranch", opt)
	assert.NoError(t, err)

	content, err := io.ReadAll(reader)
	assert.NoError(t, err)
	assert.Equal(t, wantContent, content)
	assert.Equal(t, 200, resp.StatusCode)
}

func TestDownloadSingleArtifactsFileByTagOrBranch(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	wantContent := []byte("This is the file content")
	mux.HandleFunc("/api/v4/projects/9/jobs/artifacts/abranch/raw/foo/bar.pdf", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `This is the file content`)
	})

	opt := &DownloadArtifactsFileOptions{Job: new("publish")}
	reader, resp, err := client.Jobs.DownloadSingleArtifactsFileByTagOrBranch(9, "abranch", "foo/bar.pdf", opt)
	assert.NoError(t, err)

	content, err := io.ReadAll(reader)
	assert.NoError(t, err)
	assert.Equal(t, wantContent, content)
	assert.Equal(t, 200, resp.StatusCode)
}

func TestDownloadArtifactsFile_RefName(t *testing.T) {
	t.Parallel()

	prefix := "/api/v4/projects/group%2Fproj/jobs/artifacts/"
	tests := []struct {
		name    string
		value   string
		wantURI string
		wantErr error
	}{
		{name: "branch with slashes", value: "feature/x", wantURI: prefix + "feature/x/download?job=publish"},
		{name: "dot at the end of a segment", value: "v1./x", wantURI: prefix + "v1./x/download?job=publish"},
		{name: "space keeps the project path encoded", value: "feature/x y", wantURI: prefix + "feature/x%20y/download?job=publish"},
		{name: "double-dot segment", value: "../x", wantErr: ErrInvalidPathSegment},
		{name: "dot segment", value: "a/./b", wantErr: ErrInvalidPathSegment},
		{name: "encoded double-dot segment", value: "%2e%2e/x", wantErr: ErrInvalidPathSegment},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// GIVEN a server that records the URI of every request
			client, requestURIs := setupURIRecorder(t, "content")

			// WHEN the value is the ref name
			_, _, err := client.Jobs.DownloadArtifactsFile("group/proj", tt.value, &DownloadArtifactsFileOptions{Job: new("publish")})

			// THEN it is sent as wanted, or rejected without a request
			require.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, tt.wantURI, requestURIs())
		})
	}
}

func TestDownloadSingleArtifactsFile_ArtifactPath(t *testing.T) {
	t.Parallel()

	prefix := "/api/v4/projects/group%2Fproj/jobs/7/artifacts/"
	tests := []struct {
		name    string
		value   string
		wantURI string
		wantErr error
	}{
		{name: "nested file", value: "dir/file.txt", wantURI: prefix + "dir/file.txt"},
		{name: "two dots inside a name", value: "notes..txt", wantURI: prefix + "notes..txt"},
		{name: "space keeps the project path encoded", value: "dir/my file.txt", wantURI: prefix + "dir/my%20file.txt"},
		{name: "encoded value is kept", value: "dir/my%20file.txt", wantURI: prefix + "dir/my%20file.txt"},
		{name: "double-dot segments", value: "a/../../../../users", wantErr: ErrInvalidPathSegment},
		{name: "encoded double-dot segments with a space", value: "a/%2e%2e/%2e%2e/x y", wantErr: ErrInvalidPathSegment},
		{name: "upper case encoded double-dot", value: "%2E%2E/users", wantErr: ErrInvalidPathSegment},
		{name: "encoded slashes around double-dot", value: "a%2F..%2Fusers", wantErr: ErrInvalidPathSegment},
		{name: "dot segment", value: "./x", wantErr: ErrInvalidPathSegment},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// GIVEN a server that records the URI of every request
			client, requestURIs := setupURIRecorder(t, "content")

			// WHEN the value is the artifact path
			_, _, err := client.Jobs.DownloadSingleArtifactsFile("group/proj", 7, tt.value)

			// THEN it is sent as wanted, or rejected without a request
			require.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, tt.wantURI, requestURIs())
		})
	}
}

func TestDownloadSingleArtifactsFileByTagOrBranch_ArtifactPath(t *testing.T) {
	t.Parallel()

	prefix := "/api/v4/projects/group%2Fproj/jobs/artifacts/main/raw/"
	tests := []struct {
		name    string
		value   string
		wantURI string
		wantErr error
	}{
		{name: "nested file", value: "dir/file.txt", wantURI: prefix + "dir/file.txt?job=publish"},
		{name: "two dots inside a name", value: "notes..txt", wantURI: prefix + "notes..txt?job=publish"},
		{name: "space keeps the project path encoded", value: "dir/my file.txt", wantURI: prefix + "dir/my%20file.txt?job=publish"},
		{name: "double-dot segments", value: "a/../../../../users", wantErr: ErrInvalidPathSegment},
		{name: "encoded double-dot segments with a space", value: "a/%2e%2e/%2e%2e/x y", wantErr: ErrInvalidPathSegment},
		{name: "dot segment", value: "dir/.", wantErr: ErrInvalidPathSegment},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// GIVEN a server that records the URI of every request
			client, requestURIs := setupURIRecorder(t, "content")

			// WHEN the value is the artifact path
			_, _, err := client.Jobs.DownloadSingleArtifactsFileByTagOrBranch("group/proj", "main", tt.value, &DownloadArtifactsFileOptions{Job: new("publish")})

			// THEN it is sent as wanted, or rejected without a request
			require.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, tt.wantURI, requestURIs())
		})
	}
}

func TestJobsService_CancelJob(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a job cancel endpoint
	mux.HandleFunc("/api/v4/projects/1/jobs/1/cancel", func(w http.ResponseWriter, r *http.Request) {
		// WHEN the cancel job request is made
		testMethod(t, r, http.MethodPost)
		// THEN the response should contain the job details
		fmt.Fprint(w, `{"id":1,"name":"test_job","status":"canceled"}`)
	})

	// WHEN canceling a job without force flag
	job, resp, err := client.Jobs.CancelJob(1, 1)

	// THEN the request should succeed
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, int64(1), job.ID)
	assert.Equal(t, "test_job", job.Name)
	assert.Equal(t, "canceled", job.Status)
}

func TestJobsService_CancelJob_NilOptionsOmitted(t *testing.T) {
	t.Parallel()
	mux, client := setup(t, WithNilOptionsOmitted())

	// GIVEN a job cancel endpoint, and a client built with WithNilOptionsOmitted
	mux.HandleFunc("/api/v4/projects/1/jobs/1/cancel", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		// THEN the request carries no body, although it is delegated to
		// CancelJobWithOptions with a nil options pointer
		body, err := io.ReadAll(r.Body)
		assert.NoError(t, err)
		assert.Empty(t, body)
		assert.Zero(t, r.ContentLength)
		fmt.Fprint(w, `{"id":1,"name":"test_job","status":"canceled"}`)
	})

	// WHEN canceling a job without force flag
	_, _, err := client.Jobs.CancelJob(1, 1)

	// THEN the request should succeed
	assert.NoError(t, err)
}

func TestJobsService_CancelJobWithOptions(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a job cancel endpoint
	mux.HandleFunc("/api/v4/projects/1/jobs/1/cancel", func(w http.ResponseWriter, r *http.Request) {
		// WHEN the cancel job request is made with force flag
		testMethod(t, r, http.MethodPost)
		// THEN the options are sent as the body
		testBodyJSON(t, r, map[string]any{"force": true})
		// THEN the response should contain the job details
		fmt.Fprint(w, `{"id":1,"name":"test_job","status":"canceled"}`)
	})

	// WHEN canceling a job with force flag set to true using the deprecated method
	job, resp, err := client.Jobs.CancelJobWithOptions(1, 1, &CancelJobOptions{Force: new(true)})

	// THEN the request should succeed
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, int64(1), job.ID)
	assert.Equal(t, "test_job", job.Name)
	assert.Equal(t, "canceled", job.Status)
}

func TestJobsService_PlayJobWithJobVariablesAttributes(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a job play endpoint
	mux.HandleFunc("/api/v4/projects/1/jobs/1/play", func(w http.ResponseWriter, r *http.Request) {
		// WHEN the play job request is made with job variables attributes
		testMethod(t, r, http.MethodPost)
		testBodyJSON(t, r, map[string]any{
			"job_variables_attributes": []any{
				map[string]any{
					"key":   "ENVIRONMENT",
					"value": "staging",
				},
			},
		})
		// THEN the response should contain the job details
		fmt.Fprint(w, `{"id":1,"name":"test_job","status":"pending"}`)
	})

	job, resp, err := client.Jobs.PlayJob(1, 1, &PlayJobOptions{
		JobVariablesAttributes: new([]*JobVariableOptions{
			{
				Key:   new("ENVIRONMENT"),
				Value: new("staging"),
			},
		}),
	})

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, int64(1), job.ID)
	assert.Equal(t, "test_job", job.Name)
	assert.Equal(t, "pending", job.Status)
}

func TestJobsService_PlayJobWithJobInputs(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a job play endpoint
	mux.HandleFunc("/api/v4/projects/1/jobs/1/play", func(w http.ResponseWriter, r *http.Request) {
		// WHEN the play job request is made with job inputs
		testMethod(t, r, http.MethodPost)
		testBodyJSON(t, r, map[string]any{
			"job_inputs": map[string]any{
				"environment": "staging",
				"version":     "v2.1.0",
			},
		})
		// THEN the response should contain the job details
		fmt.Fprint(w, `{"id":1,"name":"test_job","status":"pending"}`)
	})

	job, resp, err := client.Jobs.PlayJob(1, 1, &PlayJobOptions{
		JobInputs: PipelineInputsOption{
			"environment": NewPipelineInputValue("staging"),
			"version":     NewPipelineInputValue("v2.1.0"),
		},
	})

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, int64(1), job.ID)
	assert.Equal(t, "test_job", job.Name)
	assert.Equal(t, "pending", job.Status)
}
