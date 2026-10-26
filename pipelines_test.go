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
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestListProjectPipelines(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/pipelines", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		mustWriteJSONResponse(t, w, []map[string]any{
			{"id": 1, "name": "test"},
			{"id": 2},
			{"id": 3, "status": "success", "ref": "master", "created_at": "2023-05-02T12:00:00Z"},
		})
	})

	opt := &ListProjectPipelinesOptions{Ref: new("master"), CreatedAfter: mustParseTime("2023-05-01T15:00:00Z")}
	pipelines, _, err := client.Pipelines.ListProjectPipelines(1, opt)
	require.NoError(t, err)

	want := []*PipelineInfo{{ID: 1, Name: "test"}, {ID: 2}, {ID: 3, Status: "success", Ref: "master", CreatedAt: mustParseTime("2023-05-02T12:00:00Z")}}
	assert.Equal(t, want, pipelines)
}

func TestGetPipeline(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/pipelines/5949167", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		mustWriteJSONResponse(t, w, map[string]any{"id": 1, "status": "success", "source": "api"})
	})

	pipeline, _, err := client.Pipelines.GetPipeline(1, 5949167)
	require.NoError(t, err)

	want := &Pipeline{ID: 1, Status: "success", Source: "api"}
	assert.Equal(t, want, pipeline)
}

func TestGetPipeline_Archived(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a server that returns an archived pipeline
	mux.HandleFunc("/api/v4/projects/1/pipelines/5949167", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		mustWriteJSONResponse(t, w, map[string]any{"id": 1, "archived": true})
	})

	// WHEN getting the pipeline
	pipeline, _, err := client.Pipelines.GetPipeline(1, 5949167)

	// THEN the archived flag is decoded
	require.NoError(t, err)
	assert.Equal(t, &Pipeline{ID: 1, Archived: true}, pipeline)
}

func TestGetPipelineVariables(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/pipelines/5949167/variables", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		mustWriteJSONResponse(t, w, []*PipelineVariable{
			{Key: "RUN_NIGHTLY_BUILD", Value: "true", VariableType: "env_var"},
			{Key: "foo", Value: "bar"},
		})
	})

	variables, _, err := client.Pipelines.GetPipelineVariables(1, 5949167)
	require.NoError(t, err)

	want := []*PipelineVariable{{Key: "RUN_NIGHTLY_BUILD", Value: "true", VariableType: "env_var"}, {Key: "foo", Value: "bar"}}
	assert.Equal(t, want, variables)
}

func TestGetPipelineTestReport(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/pipelines/123456/test_report", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		mustWriteHTTPResponse(t, w, "testdata/get_pipeline_testreport.json")
	})

	testreport, _, err := client.Pipelines.GetPipelineTestReport(1, 123456)
	require.NoError(t, err)

	want := &PipelineTestReport{
		TotalTime:    61.502,
		TotalCount:   9,
		SuccessCount: 5,
		ErrorCount:   4,
		TestSuites: []*PipelineTestSuites{
			{
				Name:         "Failing",
				TotalTime:    60.494,
				TotalCount:   8,
				SuccessCount: 4,
				ErrorCount:   4,
				TestCases: []*PipelineTestCases{
					{
						Status:        "error",
						Name:          "Error testcase 1",
						Classname:     "MyClassOne",
						File:          "/path/file.ext",
						ExecutionTime: 19.987,
						SystemOutput:  "Failed test",
						StackTrace:    "java.lang.Exception: Stack trace\nat java.base/java.lang.Thread.dumpStack(Thread.java:1383)",
						AttachmentURL: "http://foo.bar",
						RecentFailures: &RecentFailures{
							Count:      10,
							BaseBranch: "master",
						},
					},
					{
						Status:        "error",
						Name:          "Error testcase 2",
						Classname:     "MyClass",
						ExecutionTime: 19.984,
						SystemOutput: map[string]any{
							"message": "Failed test",
							"type":    "MultipleExceptionError",
						},
					},
					{
						Status:    "error",
						Name:      "Error testcase 3",
						Classname: "MyClass",
						SystemOutput: []any{
							"Failed test a",
							"Failed test b",
						},
					},
					{
						Status:        "success",
						Name:          "Success full testcase",
						Classname:     "MyClass",
						ExecutionTime: 19.7799999999999985,
					},
				},
			},
			{
				Name:         "Success suite",
				TotalTime:    1.008,
				TotalCount:   1,
				SuccessCount: 1,
				TestCases: []*PipelineTestCases{{
					Status:        "success",
					Name:          "Successful testcase",
					Classname:     "MyClass",
					ExecutionTime: 1.008,
				}},
			},
		},
	}
	assert.Equal(t, want, testreport)
}

func TestGetPipelineTestReportSummary(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/pipelines/123456/test_report_summary", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		mustWriteHTTPResponse(t, w, "testdata/get_pipeline_testreport_summary.json")
	})

	testreport, _, err := client.Pipelines.GetPipelineTestReportSummary(1, 123456)
	require.NoError(t, err)

	want := &PipelineTestReportSummary{
		Total: PipelineTotalSummary{
			Time:       1904,
			Count:      3363,
			Success:    3351,
			Failed:     0,
			Skipped:    12,
			Error:      0,
			SuiteError: new("JUnit XML parsing failed: 1:1: FATAL: Document is empty"),
		},
		TestSuites: []PipelineTestSuiteSummary{
			{
				Name:         "test",
				TotalTime:    1904,
				TotalCount:   3363,
				SuccessCount: 3351,
				FailedCount:  0,
				SkippedCount: 12,
				ErrorCount:   0,
				BuildIDs:     []int64{66004},
				SuiteError:   new("JUnit XML parsing failed: 1:1: FATAL: Document is empty"),
			},
		},
	}

	assert.Equal(t, want, testreport)
}

func TestGetLatestPipeline(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/pipelines/latest", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		assert.Empty(t, r.URL.RawQuery)
		mustWriteJSONResponse(t, w, map[string]any{"id": 1, "status": "success"})
	})

	pipeline, _, err := client.Pipelines.GetLatestPipeline(1, nil)

	assert.NoError(t, err)
	assert.Equal(t, &Pipeline{ID: 1, Status: "success"}, pipeline)
}

func TestGetLatestPipeline_WithRef(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/pipelines/latest", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testParam(t, r, "ref", "abc")
		mustWriteJSONResponse(t, w, map[string]any{"id": 1, "status": "success"})
	})

	pipeline, _, err := client.Pipelines.GetLatestPipeline(1, &GetLatestPipelineOptions{
		Ref: new("abc"),
	})

	assert.NoError(t, err)
	assert.Equal(t, &Pipeline{ID: 1, Status: "success"}, pipeline)
}

// Assert that PipelineInputValue[T] implements the PipelineInputValueInterface.
var _ PipelineInputValueInterface = PipelineInputValue[string]{}

func TestCreatePipeline(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		opt  *CreatePipelineOptions
		want map[string]any
	}{
		{
			name: "base",
			opt:  &CreatePipelineOptions{Ref: new("main")},
			want: map[string]any{
				"ref": "main",
			},
		},
		{
			name: "with variables",
			opt: &CreatePipelineOptions{
				Ref: new("main"),
				Variables: new([]*PipelineVariableOptions{
					{
						Key:          new("UPLOAD_TO_S3"),
						Value:        new("true"),
						VariableType: new(FileVariableType),
					},
					{
						Key:          new("TEST"),
						Value:        new("test variable"),
						VariableType: new(EnvVariableType),
					},
				}),
			},
			want: map[string]any{
				"ref": "main",
				"variables": []any{
					map[string]any{
						"key":           "UPLOAD_TO_S3",
						"value":         "true",
						"variable_type": "file",
					},
					map[string]any{
						"key":           "TEST",
						"value":         "test variable",
						"variable_type": "env_var",
					},
				},
			},
		},
		{
			name: "with inputs",
			opt: &CreatePipelineOptions{
				Ref: new("main"),
				Inputs: map[string]PipelineInputValueInterface{
					"string_option":  NewPipelineInputValue("foo"),
					"integer_option": NewPipelineInputValue(42),
					"boolean_option": NewPipelineInputValue(true),
					"array_option":   NewPipelineInputValue([]string{"bar", "qux"}),
				},
			},
			want: map[string]any{
				"ref": "main",
				"inputs": map[string]any{
					"string_option":  "foo",
					"integer_option": float64(42),
					"boolean_option": true,
					"array_option":   []any{"bar", "qux"},
				},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			mux, client := setup(t)

			mux.HandleFunc("/api/v4/projects/1/pipeline", func(w http.ResponseWriter, r *http.Request) {
				testMethod(t, r, http.MethodPost)
				testBodyJSON(t, r, tc.want)
				mustWriteJSONResponse(t, w, map[string]any{"id": 1, "status": "pending"})
			})

			pipeline, _, err := client.Pipelines.CreatePipeline(1, tc.opt)
			require.NoError(t, err)

			want := &Pipeline{ID: 1, Status: "pending"}
			assert.Equal(t, want, pipeline)
		})
	}
}

func TestRetryPipelineBuild(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/pipelines/5949167/retry", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		mustWriteJSONResponse(t, w, map[string]any{"id": 1, "status": "pending"})
	})

	pipeline, _, err := client.Pipelines.RetryPipelineBuild(1, 5949167)
	require.NoError(t, err)

	want := &Pipeline{ID: 1, Status: "pending"}
	assert.Equal(t, want, pipeline)
}

func TestCancelPipelineBuild(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/pipelines/5949167/cancel", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		mustWriteJSONResponse(t, w, map[string]any{"id": 1, "status": "canceled"})
	})

	pipeline, _, err := client.Pipelines.CancelPipelineBuild(1, 5949167)
	require.NoError(t, err)

	want := &Pipeline{ID: 1, Status: "canceled"}
	assert.Equal(t, want, pipeline)
}

func TestDeletePipeline(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/pipelines/5949167", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodDelete)
	})

	_, err := client.Pipelines.DeletePipeline("1", 5949167)
	require.NoError(t, err)
}

func TestUpdateMetadata(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/pipelines/234/metadata", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		mustWriteJSONResponse(t, w, map[string]any{"id": 1, "status": "running"})
	})

	opt := &UpdatePipelineMetadataOptions{Name: new("new pipeline title")}
	pipeline, _, err := client.Pipelines.UpdatePipelineMetadata("1", 234, opt)
	require.NoError(t, err)

	want := &Pipeline{ID: 1, Status: "running"}
	assert.Equal(t, want, pipeline)
}

func TestListProjectPipelines_queryParams(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/pipelines", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testParam(t, r, "scope", "finished")
		testParam(t, r, "status", "success")
		testParam(t, r, "source", "push")
		testParam(t, r, "ref", "master")
		testParam(t, r, "sha", "a91957a858320c0e17f3a0eca7cfacbff50ea29a")
		testParam(t, r, "yaml_errors", "true")
		testParam(t, r, "name", "Build pipeline")
		testParam(t, r, "username", "root")
		testParam(t, r, "updated_after", "2023-05-02T00:00:00Z")
		testParam(t, r, "updated_before", "2023-05-03T00:00:00Z")
		testParam(t, r, "created_after", "2023-05-01T15:00:00Z")
		testParam(t, r, "created_before", "2023-05-04T15:00:00Z")
		testParam(t, r, "order_by", "id")
		testParam(t, r, "sort", "asc")
		testParam(t, r, "page", "2")
		testParam(t, r, "per_page", "20")
		mustWriteJSONResponse(t, w, []map[string]any{{"id": 1}})
	})

	// GIVEN options with every filter set
	opt := &ListProjectPipelinesOptions{
		ListOptions:   ListOptions{Page: 2, PerPage: 20},
		Scope:         new("finished"),
		Status:        new(Success),
		Source:        new("push"),
		Ref:           new("master"),
		SHA:           new("a91957a858320c0e17f3a0eca7cfacbff50ea29a"),
		YamlErrors:    new(true),
		Name:          new("Build pipeline"),
		Username:      new("root"),
		UpdatedAfter:  mustParseTime("2023-05-02T00:00:00Z"),
		UpdatedBefore: mustParseTime("2023-05-03T00:00:00Z"),
		OrderBy:       new("id"),
		Sort:          new("asc"),
		CreatedAfter:  mustParseTime("2023-05-01T15:00:00Z"),
		CreatedBefore: mustParseTime("2023-05-04T15:00:00Z"),
	}

	// WHEN listing the project pipelines
	pipelines, _, err := client.Pipelines.ListProjectPipelines(1, opt)

	// THEN each option is sent exactly once with the documented encoding
	require.NoError(t, err)
	assert.Equal(t, []*PipelineInfo{{ID: 1}}, pipelines)
}

func TestGetPipeline_fullResponse(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/21/pipelines/287", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		mustWriteHTTPResponse(t, w, "testdata/get_pipeline_full.json")
	})

	// GIVEN a full pipeline response
	// WHEN getting the pipeline
	pipeline, _, err := client.Pipelines.GetPipeline(21, 287)

	// THEN user, timestamps, durations and detailed status are decoded
	require.NoError(t, err)

	want := &Pipeline{
		ID:        287,
		IID:       144,
		ProjectID: 21,
		Name:      "Build pipeline",
		SHA:       "50f0acb76a40e34a4ff304f7347dcc6587da8a14",
		Ref:       "main",
		Status:    "success",
		Source:    "push",
		BeforeSHA: "a91957a858320c0e17f3a0eca7cfacbff50ea29a",
		User: &BasicUser{
			ID:        1,
			Username:  "root",
			Name:      "Administrator",
			State:     "active",
			AvatarURL: "https://www.gravatar.com/avatar/e64c7d89f26bd1972efa854d13d7dd61?s=80&d=identicon",
			WebURL:    "http://gitlab.example.com/root",
		},
		CreatedAt:      mustParseTime("2022-09-21T01:05:07.200Z"),
		UpdatedAt:      mustParseTime("2022-09-21T01:05:50.185Z"),
		StartedAt:      mustParseTime("2022-09-21T01:05:14.197Z"),
		FinishedAt:     mustParseTime("2022-09-21T01:05:50.175Z"),
		CommittedAt:    mustParseTime("2022-09-21T01:04:45.000Z"),
		Duration:       34,
		QueuedDuration: 6,
		Coverage:       "94.12",
		WebURL:         "http://gitlab.example.com/gitlab-org/gitlab/-/pipelines/287",
		DetailedStatus: &DetailedStatus{
			Icon:         "status_success",
			Text:         "passed",
			Label:        "passed",
			Group:        "success",
			Tooltip:      "passed",
			HasDetails:   true,
			DetailsPath:  "/gitlab-org/gitlab/-/pipelines/287",
			Illustration: DetailedStatusIllustration{Image: "illustrations/empty-state/empty-pipeline-md.svg"},
			Favicon:      "/assets/ci_favicons/favicon_status_success.png",
		},
	}
	assert.Equal(t, want, pipeline)
}

func TestUpdatePipelineMetadata_body(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/projects/1/pipelines/234/metadata", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		testBodyJSON(t, r, map[string]any{"name": "new pipeline title"})
		mustWriteJSONResponse(t, w, map[string]any{"id": 234, "name": "new pipeline title"})
	})

	// GIVEN a new pipeline name
	opt := &UpdatePipelineMetadataOptions{Name: new("new pipeline title")}

	// WHEN updating the pipeline metadata
	pipeline, _, err := client.Pipelines.UpdatePipelineMetadata(1, 234, opt)

	// THEN the name is the only body field and is returned
	require.NoError(t, err)
	assert.Equal(t, &Pipeline{ID: 234, Name: "new pipeline title"}, pipeline)
}
